package p50

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p49"
	"math"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, i, j, k, I, l, n, o, J, K int32
	var L, N, O int32
	var e, p, q, P, Q, R, S, T, U, V, W, r, X, Y, Z, aa int64
	var ab, f, ac, s, t, ad, ae, af, ag, u int64
	var c, v, g, w, d, x, h, y, z, A, B, ah float64
	C = m.G0
	b = C - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+288)) < 131073 {
		goto c
	}
	Fn937(m, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4681552835546972160
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn1173(m, b+272, b+144, b+128, 1191326280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if R == 1 {
		i = b + 272
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn1035(m, b+192, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = b + 192
e:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == 1 {
		l = l3
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn1035(m, b+176, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = b + 176
h:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(o & k)
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1565(m, b+224, b+80, 99192, b+64, 1243376, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	z = float64(0)
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(A, z) != 0 {
		goto k
	}
	B = z
l:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = B
	if base.F64_ne(A, float64(0)) != 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn2649(m, b+256, b+48, 99216, 1243448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto m
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto b
	}
m:
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1565(m, b+224, b+32, 99216, b+16, 1243520, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn49(m, b+224, l1, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2336
	return
a:
	return
d:
	Fn2538(m, 42, 67144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto n
	}
	v = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto o
	}
	w = g
p:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
n:
	k = j
	goto g
o:
	w = base.F64_add(g, v)
	goto p
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto q
	}
	x = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	y = h
s:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
q:
	o = n
	goto j
r:
	y = base.F64_add(h, x)
	goto s
k:
	B = float64(1)
	goto l
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z int32
	var c, A, B, d, C, D, E, F, G, H, I, J, e, K, L, N int64
	var O, P, Q, R, S, T, U, f, V, W, X, Y, Z, aa, ab, ac int64
	var g int64
	var ad, ae, af float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn937(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn2649(m, b+192, b+176, 72624, 1209536)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn2649(m, b+208, b+160, 72624, 1209608)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1565(m, b+192, b+144, 72624, b+128, 1209680, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn2649(m, b+192, b+112, 72992, 1209752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto h
	}
	if e != 7 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn2649(m, b+192, b+96, 72992, 1209824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	if q == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1565(m, b+192, b+80, 72992, b+64, 1209896, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn2649(m, b+192, b+48, 87936, 1209968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto j
	}
	if f != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn2649(m, b+192, b+32, 87936, 1210040)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	if u == 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1565(m, b+192, b+16, 87936, b, 1210112, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn2538(m, 42, 67144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2538(m, 42, 67144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2538(m, 42, 67144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, d, e, f int32
	var c, j, k, E, F, G, H, I, l, n, J, K, L, N, O, P int64
	var o, p, Q, R, S, T, U, V, q, g, W, X, Y, Z, aa, ab int64
	var ac, ad int64
	var ae, af, ag, ah, r, ai, aj, h, i, ak float64
	s = m.G0
	b = s - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+320)) < 131073 {
		goto b
	}
	Fn937(m, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	j = 4680601757988945920
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn1124(m, b+256, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn2649(m, b+256, b+32, 85352, 1107944)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	af = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = I
	i = af
c:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0) != 0 {
		f = d
		goto g
	}
d:
	f = b
g:
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
h:
	m.G0 = b + 2368
	return
a:
	return
e:
	l = 4680602857500573696
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn1124(m, b+256, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ag, float64(0)) != 0 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn2649(m, b+288, b+64, 85368, 1108016)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1035(m, b+256, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = 1
	i = base.F64_neg(ah)
	goto c
i:
	o = 4680603957012201472
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1124(m, b+256, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = float64(0)
	ai = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ai, r) != 0 {
		h = r
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn2649(m, b+272, b+96, 85384, 1108088)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn1035(m, b+256, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = base.F64_neg(aj)
j:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	g = q
	i = h
	goto c
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto h
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, o, c, d, T, g, j, U, p, q, r, s, V int32
	var t, W, u, v, X, Y, Z, w, x, e, aa, h, k, ab, y, z int32
	var A, ac, ad, B, ae, C, D, af, ag, ah, E, f, ai, i, l, aj int32
	var F, G, H, ak, al, I, am, J, K, an, ao, ap, aq, ar int32
	var n, as, L, at, au, av, aw, ax, ay, N, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, O int64
	var aO, aP, P float64
	Q = m.G0
	b = Q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+96)) < 131073 {
		goto e
	}
	Fn937(m, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) == 0 {
		goto i
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto j
	}
	d = o
k:
	if d == 0 {
		g = o
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = T
l:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + U
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	aP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = aP
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(r) {
		goto b
	}
	V = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t == V {
		goto b
	}
	if uint32(d) < uint32(t) {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(d) >> 5)
	v = W + u&134217472 + u&224
	at = *(*int64)(unsafe.Add(a, uint32(v)))
	au = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(au^-1) == 0 {
		goto b
	}
m:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(d)>>9)))) = uint8(Y)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = N
	w = 0
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(P)
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == N {
		goto n
	}
	e = w
o:
	if e == 0 {
		h = w
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = aa
p:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(k)>>16) != h {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + ab
	z = k & 65535
	A = z << 3
	*(*int64)(unsafe.Add(a, uint32(y+A+k&65528)+8)) = 0
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))) = uint8(ac)
	ad = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B == ad {
		goto c
	}
	if uint32(e) < uint32(B) {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	C = int32(uint32(e) >> 5)
	D = ae + C&134217472 + C&224
	aA = *(*int64)(unsafe.Add(a, uint32(D)))
	aB = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aB^-1) == 0 {
		goto c
	}
q:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(e)>>9)))) = uint8(ag)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = P
	E = 0
	if n == 7 {
		goto r
	}
	f = E
s:
	if f == 0 {
		i = E
		goto t
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	i = ai
t:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[7])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aj
	G = l & 65535
	H = G << 3
	*(*int64)(unsafe.Add(a, uint32(F+H+l&65528)+8)) = 0
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))) = uint8(ak)
	al = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if I == al {
		goto d
	}
	if uint32(f) < uint32(I) {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	J = int32(uint32(f) >> 5)
	K = am + J&134217472 + J&224
	aG = *(*int64)(unsafe.Add(a, uint32(K)))
	aH = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(aH^-1) == 0 {
		goto d
	}
u:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(f)>>9)))) = uint8(ao)
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto v
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
w:
	m.G0 = b + 2192
	return
a:
	return
i:
	Fn2538(m, 42, 67144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = base.I32_trunc_sat_f64_u(aO)
	goto k
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1565(m, b+2176, b+80, 98344, b+64, 1234808, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	e = x
	goto o
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn1565(m, b+2176, b+48, 91584, b+32, 1234880, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
r:
	f = x
	goto s
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1565(m, b+2176, b+16, 91728, b, 1234952, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
v:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto w
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, d, c, v, e, w, x, y, z, A, B, C int32
	var D, E, F, G int32
	var f, H, I, g, J, K, L, h, N, O, P, i, j, Q, R, S int64
	var T, U, V, k, W, l, n, X, Y, Z, aa, ab, ac, ad, ae, o int64
	var af, p, q, ag, ah float64
	r = m.G0
	b = r - 4384
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+224)) < 131073 {
		goto c
	}
	Fn937(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	u = Fn2630(m, b+176, 90024, 15)
	a = m.M
	if u != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + v
	af = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = af
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn1720(m, b+192, b+160, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ah
	if 33030144 <= uint32(b+2336) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2336)) < 131073 {
		goto e
	}
	Fn937(m, b+2336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = l
	n = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn291(m, b+2304, C, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
j:
	m.G0 = b + 4384
	return
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ag
	if 33030144 <= uint32(b+2336) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+2336)) < 131073 {
		goto f
	}
	Fn937(m, b+2336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn291(m, b+2304, y, b+112, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	goto d
h:
	if h == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	x = Fn2524(m, b+128)
	a = m.M
	if x != 0 {
		goto d
	}
	goto b
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto j
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, p, c, d, F, e, j, G, q, r, s, H int32
	var t, f, I, g, k, J, u, v, w, K, L, N, l, n, o int32
	var h, x, y, O, P, Q, R, S, T, U, V, W, X, z, A, i int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao float64
	B = m.G0
	b = B - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+256)) < 131073 {
		goto b
	}
	Fn937(m, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	x = 4681812320291127296
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	Fn1544(m, b+240, b+128, -1907177079)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto f
	}
	d = p
g:
	if d == 0 {
		e = p
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + G
	r = j & 65535
	s = r << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	al = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	t = 0
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto j
	}
	f = t
k:
	if f == 0 {
		g = t
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[11])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + J
	v = k & 65535
	w = v << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	an = *(*float64)(unsafe.Add(a, uint32(u+w+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = an
m:
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn1723(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto e
	}
	if n&2147483519 == 67 {
		goto e
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 0 {
		o = l
		goto o
	}
e:
	o = b
o:
	ag = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
p:
	m.G0 = b + 2304
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ak)
	goto g
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn1559(m, b+160, b+112, 98936, 1283624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(am)
	goto k
d:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn1559(m, b+160, b+96, 98952, 1283696)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto p
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, r, i, Z, aa, c, w, s, ab, ac, ad, x, ae int32
	var af, p, t, ag, ah, ai, aj, y, j, ak, al, d, z, u, am, an int32
	var ao, A, ap, B int32
	var C, D, E, aq, ar, F, e, G, H, as, at, au, av, aw, I, v int64
	var ax, ay, J, az, aA, aB, aC, f, aD, aE, aF, aG, aH, k, aI, aJ int64
	var K, g, L, N, aK, aL, aM, aN, aO, O, l int64
	var aP, aQ, aR, P, n, Q, aS, aT, h, R, aU, q, aV, aW, S, T float64
	var U, V, o float64
	W = m.G0
	b = W - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+192)) < 131073 {
		goto f
	}
	Fn937(m, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = 7
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if E != D {
		goto g
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto g
	}
	l = D
	o = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2256
	return
e:
	return
g:
	r = base.I32_wrap_i64(E)
	if r != 33 {
		goto m
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	i = b + 160
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b+128)))
	s = w + base.I32_trunc_sat_f64_u(aQ)
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == Z {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ac != 0 {
		goto o
	}
n:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
b:
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	x = base.I32_wrap_i64(H)
	if x == 33 {
		goto p
	}
	if x != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
h:
	m.G0 = c + 48
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ae = Fn2630(m, b+112, 7664, 6)
	a = m.M
	if ae == 0 {
		l = 7
		o = float64(0)
		goto a
	}
r:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	p = af + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = n
	v = base.I64_extend_i32_u(t) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	if 1 < uint32((t+-1)&255) {
		goto s
	}
	Q = float64(0)
	if base.F64_gt(n, Q)|base.F64_lt(n, Q) == 1 {
		goto i
	}
	f = v
	h = n
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto t
	}
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto c
	}
	k = f
	q = h
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l2))) = q
	y = base.I32_wrap_i64(k)
	if y != 33 {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	j = b + 144
	ak = 0
	al = m.G0
	d = al - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+16)))
	u = z + base.I32_trunc_sat_f64_u(aV)
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == ak {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if an != 0 {
		goto w
	}
v:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
d:
	N = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aK
	A = base.I32_wrap_i64(N)
	if A == 33 {
		goto x
	}
	if A != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
l:
	m.G0 = d + 48
	aN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	ap = Fn2630(m, b, 7648, 8)
	a = m.M
	T = base.F64_convert_i32_s(ap)
z:
	U = float64(0)
	B = base.F64_ne(T, U)
	if B != 0 {
		goto A
	}
	V = U
B:
	if B != 0 {
		goto C
	}
	O = 7
D:
	l = O
	o = V
	goto a
m:
	I = 7
	P = float64(0)
	if uint32(r&-5) < 3 {
		l = I
		o = P
		goto a
	}
	if r&-129 == 67 {
		l = I
		o = P
		goto a
	}
	goto r
o:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(w+ad)))
	if e == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto h
p:
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aR = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aR))
	goto h
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn2649(m, b+176, b+32, 69632, 1082816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = aH
	q = aU
	goto k
i:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aS = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aS
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn1717(m, b+2240, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = aC
	h = aT
	goto j
s:
	if t&255 == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	ag = Fn2524(m, b+96)
	a = m.M
	if ag == 0 {
		f = v
		h = n
		goto j
	}
	goto i
t:
	if f == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	ai = Fn2524(m, b+48)
	a = m.M
	if ai != 0 {
		k = f
		q = h
		goto k
	}
	goto c
u:
	if y == 6 {
		goto E
	}
	S = float64(0)
F:
	T = S
	goto z
w:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+ao)))
	if g == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2519(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto l
x:
	aL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	aW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto l
E:
	S = float64(1)
	goto F
A:
	V = q
	goto B
C:
	O = k
	goto D
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, g, f, B, C, c, j, h, D, E, F, k, G int32
	var H, I, i, J, K, L, N int32
	var d, l, O, P, n, e, o, p, Q, R, S, T, U, V, W, q int64
	var X, Y, r, Z, aa, s, ab, ac, t, u, ad, ae, af, ag, ah, ai int64
	var v, w, aj, ak, al, am int64
	var an, ao, x, ap, aq, ar float64
	y = m.G0
	b = y - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+304)) < 131073 {
		goto e
	}
	Fn937(m, b+304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = base.I32_wrap_i64(l)
	if g != 33 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	f = b + 240
	B = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b+160)))
	h = j + base.I32_trunc_sat_f64_u(an)
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D == B {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != 0 {
		goto i
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	k = base.I32_wrap_i64(p)
	if k == 33 {
		goto j
	}
	if k != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
f:
	m.G0 = c + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	G = Fn2630(m, b+144, 7664, 6)
	a = m.M
	x = base.F64_convert_i32_s(G)
l:
	if base.F64_eq(x, float64(0)) != 0 {
		goto c
	}
	if l&4294967295 != 7 {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto c
	}
m:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn2649(m, l0, b+128, 69416, 1082024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto n
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto c
	}
n:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn2649(m, b+288, b+112, 69416, 1082096)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if i < 6 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto d
	}
	if i|128 == 195 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	s = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn1161(m, b+272, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
o:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1202(m, b+256, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn357(m, b+192, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
p:
	m.G0 = b + 2352
	return
a:
	return
g:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(g&-5)) & base.B2i32(g&-129 != 67))
	goto l
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+F)))
	if e == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto f
j:
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	ao = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ao))
	goto f
c:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn1729(m, b+192, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto p
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	goto o
}
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn937(m, b+240)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[13]))))
	r = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	if uint32(ar) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14]))) = k + K
	as = *(*int32)(unsafe.Add(a, _consts[16]))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if P != 0 {
		goto h
	}
	aA = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	s = Fn2609(m, h, h)
	a = m.M
	Q = h << 3
	if Q == aA {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+aD, t+70752, Q)
i:
	if h < 1 {
		goto j
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	u = 70752
	v = aE
	w = aF
k:
	ae = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ae&-8796093022208 != -1618481116086272 {
		R = w
		goto l
	}
	aG = Fn2618(m, base.I32_wrap_i64(ae))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aG)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	Fn2615(m, s, v, d)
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
	Fn1490(m, b+176, b+144, 1053656, b+128)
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
	Fn1565(m, b+176, b+112, 70704, b+96, 1053728, 1)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[13]))))
	x = U * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(aM) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = o + V
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if Z != 0 {
		goto r
	}
	aT = 0
	aU = m.G0
	e = aU - 32
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	y = Fn2609(m, i, i)
	a = m.M
	aa = i << 3
	if aa == aT {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aW, z+70832, aa)
s:
	if i < 1 {
		goto t
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	A = 70832
	B = aX
	C = aY
u:
	aj = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if aj&-8796093022208 != -1618481116086272 {
		ab = C
		goto v
	}
	aZ = Fn2618(m, base.I32_wrap_i64(aj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aZ)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	Fn2615(m, y, B, e)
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
	Fn1490(m, b+176, b+80, 1053800, b+64)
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
	Fn1565(m, b+176, b+48, 70720, b+32, 1053872, 1)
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
	au = Fn2540(m, K, 7)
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
	aP = Fn2540(m, V, 7)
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
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, r, i, Z, aa, c, w, s, ab, ac, ad, x, ae int32
	var af, p, t, ag, ah, ai, aj, y, j, ak, al, d, z, u, am, an int32
	var ao, A, ap, B int32
	var C, D, E, aq, ar, F, e, G, H, as, at, au, av, aw, I, v int64
	var ax, ay, J, az, aA, aB, aC, f, aD, aE, aF, aG, aH, k, aI, aJ int64
	var K, g, L, N, aK, aL, aM, aN, aO, O, l int64
	var aP, aQ, aR, P, n, Q, aS, aT, h, R, aU, q, aV, aW, S, T float64
	var U, V, o float64
	W = m.G0
	b = W - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+192)) < 131073 {
		goto f
	}
	Fn937(m, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = 7
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if E != D {
		goto g
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto g
	}
	l = D
	o = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2256
	return
e:
	return
g:
	r = base.I32_wrap_i64(E)
	if r != 33 {
		goto m
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	i = b + 160
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b+128)))
	s = w + base.I32_trunc_sat_f64_u(aQ)
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == Z {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ac != 0 {
		goto o
	}
n:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
b:
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	x = base.I32_wrap_i64(H)
	if x == 33 {
		goto p
	}
	if x != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
h:
	m.G0 = c + 48
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ae = Fn2630(m, b+112, 7664, 6)
	a = m.M
	if ae == 0 {
		l = 7
		o = float64(0)
		goto a
	}
r:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	p = af + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = n
	v = base.I64_extend_i32_u(t) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	if 1 < uint32((t+-1)&255) {
		goto s
	}
	Q = float64(0)
	if base.F64_gt(n, Q)|base.F64_lt(n, Q) == 1 {
		goto i
	}
	f = v
	h = n
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto t
	}
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto c
	}
	k = f
	q = h
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l2))) = q
	y = base.I32_wrap_i64(k)
	if y != 33 {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	j = b + 144
	ak = 0
	al = m.G0
	d = al - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+16)))
	u = z + base.I32_trunc_sat_f64_u(aV)
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == ak {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if an != 0 {
		goto w
	}
v:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
d:
	N = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aK
	A = base.I32_wrap_i64(N)
	if A == 33 {
		goto x
	}
	if A != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
l:
	m.G0 = d + 48
	aN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	ap = Fn2630(m, b, 7648, 8)
	a = m.M
	T = base.F64_convert_i32_s(ap)
z:
	U = float64(0)
	B = base.F64_ne(T, U)
	if B != 0 {
		goto A
	}
	V = U
B:
	if B != 0 {
		goto C
	}
	O = 7
D:
	l = O
	o = V
	goto a
m:
	I = 7
	P = float64(0)
	if uint32(r&-5) < 3 {
		l = I
		o = P
		goto a
	}
	if r&-129 == 67 {
		l = I
		o = P
		goto a
	}
	goto r
o:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(w+ad)))
	if e == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto h
p:
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aR = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aR))
	goto h
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn2649(m, b+176, b+32, 69632, 1127096)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = aH
	q = aU
	goto k
i:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aS = *(*float64)(unsafe.Add(a, uint32(p)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aS
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn1717(m, b+2240, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = aC
	h = aT
	goto j
s:
	if t&255 == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	ag = Fn2524(m, b+96)
	a = m.M
	if ag == 0 {
		f = v
		h = n
		goto j
	}
	goto i
t:
	if f == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	ai = Fn2524(m, b+48)
	a = m.M
	if ai != 0 {
		k = f
		q = h
		goto k
	}
	goto c
u:
	if y == 6 {
		goto E
	}
	S = float64(0)
F:
	T = S
	goto z
w:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+ao)))
	if g == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2519(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto l
x:
	aL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	aW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto l
E:
	S = float64(1)
	goto F
A:
	V = q
	goto B
C:
	O = k
	goto D
}
func Fn376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var g, E, F, h, e, G, H, I, J, K, L, N, i, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, j int64
	var k, f, c, l, af, ag, n, d, o float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+224)) < 131073 {
		goto d
	}
	Fn937(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn2649(m, b+192, b+176, 93784, 1156904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	f = k
	e = h
	c = float64(0)
g:
	if 1 < uint64(e+-1) {
		goto h
	}
	l = float64(0)
	if base.F64_gt(f, l)|base.F64_lt(f, l) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 2272
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn2649(m, b+192, b+144, 72472, 1156976)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if K != 1 {
		d = c
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(af, float64(8)) != 0 {
		d = c
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn2649(m, b+192, b+128, 73696, 1157048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	w = Fn2630(m, b+112, 69488, 1)
	a = m.M
	if w != 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	x = Fn2630(m, b+96, 93808, 2)
	a = m.M
	if x != 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	y = Fn2630(m, b+80, 93816, 2)
	a = m.M
	if y != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	z = Fn2630(m, b+64, 93824, 2)
	a = m.M
	if z != 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	A = Fn2630(m, b+48, 93832, 1)
	a = m.M
	if A == 0 {
		goto j
	}
c:
	if base.F64_ne(c, float64(0)) != 0 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto i
h:
	if e == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	t = Fn2524(m, b+160)
	a = m.M
	if t == 0 {
		goto f
	}
	goto e
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn2649(m, b+192, b, 93784, 1157120)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	f = o
	e = j
	c = d
	goto g
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	B = Fn2630(m, b+32, 93840, 2)
	a = m.M
	if B == 0 {
		goto l
	}
	d = base.F64_add(c, float64(1))
	goto b
k:
	d = base.F64_add(c, float64(-1))
	goto b
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	C = Fn2630(m, b+16, 93848, 2)
	a = m.M
	if C != 0 {
		goto m
	}
	n = c
n:
	d = n
	goto b
m:
	n = base.F64_add(c, float64(1))
	goto n
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, az, j, E, F, s, k, aA, aB, aC, aD, c, aE int32
	var l, G, H, aF, I, aG, J, t, aH, aI, K, aJ, g, aK, L, aL int32
	var N, O, aM, aN, P, Q, u, n, aO, aP, aQ, aR, h, aS, R, o int32
	var S, T, aT, U, aU, V, W, aV, aW, aX, v, X, aY, Y, Z, aZ int32
	var aa, ab, w, p, a0, a1, a2, a3, q, a4, a5, r, ac, ad, ae, f int32
	var a6, af, a7, a8, d, a9, i, x, ag, y, ba, bb, bc, z, A, B int32
	var bd, be, ah, ai, bf, bg, aj, bh, ak, al, bi, bj, bk, am, bl, an int32
	var bm, ao, bn, ap, bo, bp, bq, br int32
	var e, aq, ar, bs, bt, bu, bv, as, at, au, bw, av, bx, by, bz, bA int64
	var C, bB, bC, D, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS int64
	var bT, bU, bV, bW float64
	aw = m.G0
	b = aw - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+240)) < 131073 {
		goto d
	}
	Fn937(m, b+240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	az = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[13]))))
	s = E * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if uint32(aA) <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = k + F
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = 37
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(k)>>4)))) = uint8(aC)
	c = k
i:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aE+c))) = az
	l = c + 32
	G = 0
j:
	H = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aF + l
	*(*uint8)(unsafe.Add(a, uint32(I+-16))) = uint8(H)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(I+-24))) = aq
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aG + l
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(J+-8))) = aq
	t = G + 2
	if 2 != t {
		l = l + 32
		G = t
		goto j
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aI + c + t<<4
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(aH)
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aJ+c)+4)) = 3
	g = j + c
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bT
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	aK = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if L == aK {
		goto b
	}
	if uint32(c) < uint32(L) {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	N = int32(uint32(c) >> 5)
	O = aL + N&134217472 + N&224
	bs = *(*int64)(unsafe.Add(a, uint32(O)))
	bt = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bt^-1) == 0 {
		goto b
	}
k:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(c)>>9)))) = uint8(aN)
b:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[13]))))
	u = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(aO) <= uint32(n) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = n + Q
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = 72
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(aQ)
	h = n
m:
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	o = R + h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	S = h + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(j+h))) = T
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_convert_i32_u(h)
	aT = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aT)
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if U == T {
		goto e
	}
	if uint32(c) < uint32(U) {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	V = int32(uint32(c) >> 5)
	W = aU + V&134217472 + V&224
	bu = *(*int64)(unsafe.Add(a, uint32(W)))
	bv = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bv^-1) == 0 {
		goto e
	}
n:
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(c)>>9)))) = uint8(aW)
e:
	aX = 0
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	X = Fn2518(m, aX, 6)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + aY
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = v + 327
	Z = b + 224
	aZ = 4
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[13]))))
	w = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	if uint32(a0) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14]))) = p + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	a2 = 7
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(p)>>4)))) = uint8(a2)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(q)
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = a5 + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aZ)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ac = q + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto q
	}
	ae = ad
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	bU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = j + base.I32_trunc_sat_f64_u(bU)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 101124035
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679526985372794880
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = as
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(X)
	a6 = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a6)
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	if af != 0 {
		goto s
	}
	a7 = 0
	a8 = m.G0
	d = a8 - 32
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[26])))
	x = Fn2609(m, i, i)
	a = m.M
	ag = i << 3
	if ag == a7 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+ba, y+111976, ag)
t:
	if i < 1 {
		goto u
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 111976
	A = bb
	B = bc
v:
	at = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if at&-8796093022208 != -1618481116086272 {
		ah = B
		goto w
	}
	bd = Fn2618(m, base.I32_wrap_i64(at))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bd)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = au
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bw
	Fn2615(m, x, A, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = be
w:
	ai = A + 1
	if i != ai {
		z = z + 8
		A = ai
		B = ah
		goto v
	}
u:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(x)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	bx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	Fn1490(m, b+160, b+144, 1074464, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
x:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(C)
	bV = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bV
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto c
	}
	bg = 0
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if aj == bg {
		goto c
	}
	if uint32(c) < uint32(aj) {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = int32(uint32(c) >> 5)
	al = bh + ak&134217472 + ak&224
	bB = *(*int64)(unsafe.Add(a, uint32(al)))
	bC = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bC^-1) == 0 {
		goto c
	}
y:
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(c)>>9)))) = uint8(bj)
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto f
	}
	if D != 7 {
		goto z
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto f
	}
z:
	bk = 0
	am = Fn2518(m, bk, 6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	an = am + bl
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(an))) = v + 328
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(am)
	bm = 0
	ao = Fn2518(m, bm, 6)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + bn
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ap))) = v + 329
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ao)
	if base.I32_wrap_i64(D) != 32 {
		goto A
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn1455(m, b+160, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
g:
	m.G0 = b + 2288
	return
a:
	return
h:
	aD = Fn2540(m, F, 37)
	a = m.M
	c = aD
	goto i
l:
	aR = Fn2540(m, Q, 72)
	a = m.M
	h = aR
	goto m
o:
	a3 = Fn2540(m, ab, 7)
	a = m.M
	q = a3
	goto p
q:
	ae = ac
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(af)
	goto x
f:
	Fn2538(m, 42, 69496)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	Fn2649(m, b+192, b+112, 31320, 1481480)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	Fn1723(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var o, f, I, g, i, J, p, q, r, K, L, N int32
	var O, P, Q, R float64
	var S, T, U, V, s, t, u, v, W, X, Y, Z, aa, ab, ac, ad int64
	var w, x, y, z, ae, af, ag, ah, ai, aj, A int64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+224)) < 131073 {
		goto b
	}
	Fn937(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	P = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 4681433538535358464
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn1723(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	R = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	y = 4679392295198392320
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1723(m, b+192, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
n:
	m.G0 = b + 2272
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(O)
	goto f
c:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn1559(m, b+192, b+144, 81912, 1347560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(Q)
	goto j
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn1559(m, b+192, b+64, 81912, 1347632)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto n
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z int32
	var c, A, B, d, C, D, E, F, G, H, I, J, e, K, L, N int64
	var O, P, Q, R, S, T, U, f, V, W, X, Y, Z, aa, ab, ac int64
	var g int64
	var ad, ae, af float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn937(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn2649(m, b+192, b+176, 72624, 1211048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn2649(m, b+208, b+160, 72624, 1211120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1565(m, b+192, b+144, 72624, b+128, 1211192, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn2649(m, b+192, b+112, 72992, 1211264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto h
	}
	if e != 7 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn2649(m, b+192, b+96, 72992, 1211336)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	if q == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1565(m, b+192, b+80, 72992, b+64, 1211408, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn2649(m, b+192, b+48, 72712, 1211480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto j
	}
	if f != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn2649(m, b+192, b+32, 72712, 1211552)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	if u == 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1565(m, b+192, b+16, 72712, b, 1211624, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn2538(m, 42, 67144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2538(m, 42, 67144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2538(m, 42, 67144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, k, l, H, I, J, K, L, n, o, N, O, p, f, g int32
	var c, q, P, Q, r, R, s, S, t, u, v, T, U, w, V, W int32
	var X, x, y, h, z, A, Y, i, Z, aa, ab, j, ac, ad int32
	var B, ae, af, ag, ah, ai, aj, d, ak, al, e, C, am, an, ao, ap int64
	var aq, D, ar, as, at int64
	var au, av, aw, E, F float64
	_, _, _, _, _ = L, O, P, aa, ac
	G = m.G0
	b = G - 2336
	m.G0 = b
	k = -1
	l = 0
h:
	if k == 1 {
		v = l
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+288)) < 131073 {
		goto d
	}
	Fn937(m, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn2649(m, b+224, b+136, 99840, 1264400)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = au
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn2649(m, b+208, b+120, 4392, 1264472)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l2))) = av
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = o
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	if n < N {
		s = o
		goto e
	}
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if p <= f {
		q = f
		goto i
	}
	g = f
j:
	if g != 0 {
		goto k
	}
	c = 8
l:
	if c < p {
		g = c
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	q = c
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	r = Fn933(m, Q, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = r
	if r != 0 {
		goto m
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 2336
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ad + -1
	goto f
n:
	j = base.B2i32(W == 0)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ab + -1
	goto f
a:
	X = int32(m.ExcTag)
	at = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if v != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn1727(m, b+256, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = U + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	aw = *(*float64)(unsafe.Add(a, uint32(w)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1723(m, b+176, b+72, b+56, b+40, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto r
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+176))
	F = float64(0)
	j = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
	goto b
e:
	S = *(*int32)(unsafe.Add(a, _consts[31]))
	t = S + s*164 + -164
	u = b + 156
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
m:
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	s = R
	goto e
k:
	c = g << 1
	goto l
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.B2i32(D == 0) != 0 {
		j = 1
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	W = Fn2524(m, b+8)
	a = m.M
	goto n
p:
	x = int32(at)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 156
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == z {
		goto t
	}
	i = 0
u:
	if i != 0 {
		goto v
	}
	Fn21(m, h, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = i
	l = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = A
	goto u
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, g, h, i, J, j, k, l, K, L int32
	var N, O, P int32
	var n, o, p, Q, R, S, T, U, q, V, W, r, X, Y, Z, s int64
	var t, aa, ab, ac, ad, u, v, ae, af, w, x, ag, ah, y int64
	var c, z, e, A, d, B, f, C, ai float64
	D = m.G0
	b = D - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+336)) < 131073 {
		goto b
	}
	Fn937(m, b+336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto c
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = 4680750741814509568
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn1173(m, b+320, b+176, b+160, 639743193)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if S == 1 {
		g = b + 320
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn1035(m, b+256, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = b + 256
d:
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q == 1 {
		j = l2
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn1035(m, b+240, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = b + 240
g:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(l | i)
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn1565(m, b+288, b+112, 87520, b+96, 1141352, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != 1 {
		goto j
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(ai, float64(2.68435456e+08)) != 0 {
		goto k
	}
j:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1565(m, b+288, b+80, 90368, b+64, 1141424, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1565(m, b+288, b+48, 90392, b+32, 1141496, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn1565(m, b+288, b+16, 90496, b, 1141568, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2384
	return
a:
	return
c:
	Fn2538(m, 42, 67144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		h = 0
		goto l
	}
	z = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto m
	}
	A = e
n:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
l:
	i = h
	goto f
m:
	A = base.F64_add(e, z)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto o
	}
	B = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	C = f
q:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
o:
	l = k
	goto i
p:
	C = base.F64_add(f, B)
	goto q
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, q, r, s, aa, t, u, v, w, x, ab, ac int32
	var ad, y, z, A, ae, B, C, D, af, E, F, G int32
	var i, ag, H, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az int64
	var c, I, j, J, K, h, L, k, N, d, O, l, P, e, Q, n float64
	var R, f, S, o, T, g, U, p, V float64
	W = m.G0
	b = W - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+208)) < 131073 {
		goto b
	}
	Fn937(m, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	if H == 1 {
		q = b + 176
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn1035(m, b+144, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = b + 144
c:
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn1035(m, b+128, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = base.F64_neg(K)
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	v = u & s
	d = base.F64_convert_i32_s(v)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		x = v
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto i
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), O)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto j
	}
	P = l
k:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
i:
	x = w
h:
	if x&42 == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
m:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn2649(m, b+160, b+48, 90368, 1413656)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if ap == 1 {
		y = b + 176
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn1035(m, b+144, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = b + 144
n:
	e = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if as == 1 {
		B = b + 160
		goto q
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn1035(m, b+128, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = b + 128
q:
	f = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
s:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 1 {
		E = l3
		goto t
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn1035(m, b+112, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = b + 112
t:
	g = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
v:
	if (G|D)&A == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
x:
	m.G0 = b + 2256
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto y
	}
	I = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), I)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	J = j
A:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
y:
	s = r
	goto e
z:
	J = base.F64_add(j, I)
	goto A
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		t = 0
		goto B
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), L)), h)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	N = k
D:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
B:
	u = t
	goto g
C:
	N = base.F64_add(k, L)
	goto D
j:
	P = base.F64_add(l, O)
	goto k
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn732(m, b+176, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto E
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Q)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto F
	}
	R = n
G:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
E:
	A = z
	goto p
F:
	R = base.F64_add(n, Q)
	goto G
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		C = 0
		goto H
	}
	S = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	T = o
J:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
H:
	D = C
	goto s
I:
	T = base.F64_add(o, S)
	goto J
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		F = 0
		goto K
	}
	U = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto L
	}
	V = p
M:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
K:
	G = F
	goto v
L:
	V = base.F64_add(p, U)
	goto M
w:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto x
}
func Fn737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, r, B, i, s, an, c, C, ao, D, t, ap, aq int32
	var ar, as, at, au, av, E, aw, F, G, u, k, ax, ay, az, aA, l int32
	var aB, aC, n, H, I, J, aD, aE, aF, aG, aH, K, L, v, o, aI int32
	var aJ, aK, aL, p, aM, aN, q, N, O, P, d, aO, aP, Q, aQ, aR int32
	var e, aS, j, w, R, x, aT, aU, aV, y, z, A, aW, aX, S, T int32
	var aY, aZ int32
	var g, U, a0, V, f, W, X, Y, Z, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, aa, ab, a9, ba, ac, ad, h, ae, bb, bc, af, ag, bd, ah, be int64
	var bf, bg int64
	var bh, bi, bj, ai, aj, bk, bl, bm float64
	ak = m.G0
	b = ak - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+368)) < 131073 {
		goto c
	}
	Fn937(m, b+368)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	B = r + l1
	bh = *(*float64)(unsafe.Add(a, uint32(B)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
	U = int64(*(*uint8)(unsafe.Add(a, uint32(B)+2176)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	i = b + 304
	s = b + 200
	an = m.G0
	c = an - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if C == 6 {
		goto g
	}
	if C != 33 {
		goto h
	}
	ao = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(s)))
	t = D + base.I32_trunc_sat_f64_u(bi)
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap == ao {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aq != 0 {
		goto j
	}
i:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
b:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Fn1255(m, i, c)
	a = m.M
d:
	m.G0 = c + 48
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(Z+-1) {
		goto k
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto e
	}
f:
	Fn2538(m, 42, 67392)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*float64)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(bj))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(au)>>4) & 1)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(D+ar)))
	if f == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2519(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
e:
	E = b + 336
	aw = 4
	F = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[13]))))
	u = F * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(ax) <= uint32(k) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = k + G
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	az = 7
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(k)>>4)))) = uint8(az)
	l = k
m:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(l)
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aC + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aw)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	H = l + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto n
	}
	J = I
o:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	Fn2649(m, b+320, b+168, 328, 1271024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	Fn1182(m, b+288, b+152, b+136)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn1752(m, b+288, b+120, b+104, b+88, 0, b+280)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	bk = *(*float64)(unsafe.Add(a, uint32(b)+288))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn1020(m, b+288, b+72, b+56, b+40)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+288))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aH = 3
	K = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[13]))))
	v = K * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if uint32(aI) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = o + L
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	aK = 7
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(o)>>4)))) = uint8(aK)
	p = o
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aN + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aH)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	N = p + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto r
	}
	P = O
s:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = P
	bm = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bb)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bk
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	aP = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aP)
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	if Q != 0 {
		goto t
	}
	aQ = 0
	aR = m.G0
	e = aR - 32
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34])))
	w = Fn2609(m, j, j)
	a = m.M
	R = j << 3
	if R == aQ {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aT, x+100408, R)
u:
	if j < 1 {
		goto v
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 100408
	z = aU
	A = aV
w:
	af = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if af&-8796093022208 != -1618481116086272 {
		S = A
		goto x
	}
	aW = Fn2618(m, base.I32_wrap_i64(af))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aW)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	bd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bd
	Fn2615(m, w, z, e)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aX
x:
	T = z + 1
	if j != T {
		y = y + 8
		z = T
		A = S
		goto w
	}
v:
	m.G0 = e + 32
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(w)
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn1490(m, b+288, b+24, 1065176, b+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
y:
	m.G0 = b + 2416
	return
k:
	if Z == 0 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	av = Fn2524(m, b+184)
	a = m.M
	if av == 0 {
		goto f
	}
	goto e
l:
	aA = Fn2540(m, G, 7)
	a = m.M
	l = aA
	goto m
n:
	J = H
	goto o
p:
	aL = Fn2540(m, L, 7)
	a = m.M
	p = aL
	goto q
r:
	P = N
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Q)
	goto y
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, c, r, s, t, u, v int32
	var w, x int32
	var y, z, A, B, C, d, e, D, E, F, G, H, I, f, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, g int64
	var ai, aj, ak float64
	h = m.G0
	b = h - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+336)) < 131073 {
		goto c
	}
	Fn937(m, b+336)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	Fn2649(m, b+320, b+256, 101456, 1281104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+320))
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l4))) = ai
	Fn747(m, b+320, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	Fn741(m, b+304, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if o == 0 {
		goto e
	}
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn1565(m, b+288, b+224, 87584, b+208, 1281176, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	Fn1565(m, b+288, b+192, 91192, b+176, 1281248, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l6)))
	c = base.I32_trunc_sat_f64_u(aj)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if f != 0 {
		goto f
	}
	if c != 0 {
		goto b
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn742(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if t != 7 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto h
	}
g:
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn750(m, b+288, l1, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn743(m, b+288, l1, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
j:
	m.G0 = b + 2384
	return
a:
	return
e:
	Fn2538(m, 42, 67144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1565(m, b+288, b+160, 67256, b+144, 1281320, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	if f != 7 {
		goto b
	}
	if c == 0 {
		goto d
	}
	goto b
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto j
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, o, w, x, p, f, ah, ai, aj, ak, c, al, g int32
	var y, z, am, A, an, B, C, ao, h, ap, D, aq, E, F, ar, as int32
	var at, G, au, H, I, av, aw, ax, ay, az, J, aA, K, L, q, i int32
	var aB, aC, aD, aE, j, aF, aG, k, N, O, P, l, aH, aI, Q, aJ int32
	var aK, d, aL, e, r, R, s, aM, aN, aO, t, u, v, aP, aQ, S int32
	var T, aR, aS, aT, aU, aV, U, aW, V, aX, aY, aZ, a0, a1 int32
	var n, W, X, a2, a3, Y, a4, a5, a6, a7, a8, a9, Z, aa, ba, bb int64
	var bc, bd, ab, ac, be, ad, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt int64
	var bu, bv, bw float64
	ae = m.G0
	b = ae - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+224)) < 131073 {
		goto d
	}
	Fn937(m, b+224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[13]))))
	p = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if uint32(ah) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = f + x
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(f)>>4)))) = uint8(aj)
	c = f
f:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al+c))) = l1
	g = c + 32
	y = 0
g:
	z = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	A = am + g
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = W
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	B = an + g
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = W
	C = y + 2
	if 2 != C {
		g = g + 32
		y = C
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao+c)+4)) = 2
	h = o + c
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = bu
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto b
	}
	ap = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if D == ap {
		goto b
	}
	if uint32(c) < uint32(D) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	E = int32(uint32(c) >> 5)
	F = aq + E&134217472 + E&224
	a2 = *(*int64)(unsafe.Add(a, uint32(F)))
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if a2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a3^-1) == 0 {
		goto b
	}
h:
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
b:
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bv
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto c
	}
	at = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if G == at {
		goto c
	}
	if uint32(c) < uint32(G) {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	H = int32(uint32(c) >> 5)
	I = au + H&134217472 + H&224
	a4 = *(*int64)(unsafe.Add(a, uint32(I)))
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if a4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a5^-1) == 0 {
		goto c
	}
i:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>9)))) = uint8(aw)
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	Fn741(m, b+176, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a9
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ay == 0 {
		goto j
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn1565(m, b+208, b+112, 87584, b+96, 1147472, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	J = b + 192
	aA = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[13]))))
	q = K * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	if uint32(aB) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = i + L
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = 7
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(i)>>4)))) = uint8(aD)
	j = i
l:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(j)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aG + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aA)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	N = j + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto m
	}
	P = O
n:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	bw = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = o + base.I32_trunc_sat_f64_u(bw)
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 0
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aI)
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if Q != 0 {
		goto o
	}
	aJ = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[36])))
	r = Fn2609(m, e, e)
	a = m.M
	R = e << 3
	if R == aJ {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+aM, s+91296, R)
p:
	if e < 1 {
		goto q
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 91296
	u = aN
	v = aO
r:
	ab = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if ab&-8796093022208 != -1618481116086272 {
		S = v
		goto s
	}
	aP = Fn2618(m, base.I32_wrap_i64(ab))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aP)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	Fn2615(m, r, u, d)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aQ
s:
	T = u + 1
	if e != T {
		t = t + 8
		u = T
		v = S
		goto r
	}
q:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(r)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	bf = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn1490(m, b+176, b+80, 1059848, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aS == 0 {
		goto u
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn1565(m, b+176, b+48, 91192, b+32, 1147544, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	U = Fn2518(m, aU, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + aW
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 507
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(U)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aX == 0 {
		goto v
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1565(m, b+176, b+16, 67256, b, 1147904, 1)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bt
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	ak = Fn2540(m, x, 37)
	a = m.M
	c = ak
	goto f
v:
	Fn2538(m, 42, 67144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2538(m, 42, 67144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 67144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = Fn2540(m, L, 7)
	a = m.M
	j = aE
	goto l
m:
	P = N
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(Q)
	goto t
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, g, D, E, F, h, i int32
	var o, G, j, H, k int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, c, p int64
	var X, Y, Z, aa, ab, ac, q, e int64
	var ad, ae, d, l, r, n, s, t, f float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+144)) < 131073 {
		goto e
	}
	Fn937(m, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	x = Fn2630(m, b+128, 90120, 14)
	a = m.M
	if x != 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	y = Fn2630(m, b+96, 84544, 8)
	a = m.M
	if y != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	z = Fn2630(m, b+64, 89792, 9)
	a = m.M
	if z != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2208
	return
b:
	return
h:
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn2649(m, b+2192, b+48, 73696, 1174040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	h = F + l1
	l = *(*float64)(unsafe.Add(a, uint32(h)+1288))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = l
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto i
	}
	if i != 1 {
		f = d
		e = c
		goto a
	}
	if base.F64_eq(r, l) != 0 {
		goto d
	}
	f = d
	e = c
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto c
g:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn2649(m, b+2192, b+80, 84680, 1173968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if T != 1 {
		goto j
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.F64_eq(ad, float64(32)) != 0 {
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn795(m, l0, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	g = C + l1
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+1280)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(g)+1272)) = 4607182418800017408
	U = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1296)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	ae = *(*float64)(unsafe.Add(a, uint32(g)+1288))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	goto c
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1280)))
	n = *(*float64)(unsafe.Add(a, uint32(h)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto l
	}
	s = float64(0)
	k = base.F64_gt(n, s) | base.F64_lt(n, s) ^ 1
m:
	if k != 0 {
		goto n
	}
	q = 7
o:
	if k != 0 {
		goto p
	}
	t = float64(0)
q:
	f = t
	e = q
	goto a
i:
	o = base.I32_wrap_i64(p)
	if o&-129 != 67 {
		goto r
	}
	if i&127 == 67 {
		goto s
	}
r:
	if o != i {
		f = d
		e = c
		goto a
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(l) {
		goto d
	}
	f = d
	e = c
	goto a
s:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	G = Fn2631(m, b+32, b+16)
	a = m.M
	if G == 0 {
		f = d
		e = c
		goto a
	}
	goto d
l:
	if j&255 == 0 {
		f = d
		e = c
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	H = Fn2524(m, b)
	a = m.M
	k = base.B2i32(H == 0)
	goto m
n:
	q = c
	goto o
p:
	t = d
	goto q
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, q, d, r, s, k, f, H, I, J, K, e, L int32
	var t, g, u, v, h, N, i, l, O, w, x, y, P, Q, z, R int32
	var S, T, U, A, V, W, n, o, p int32
	var j, X, Y, Z, aa, B, C, ab, c, D, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av float64
	E = m.G0
	b = E - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+384)) < 131073 {
		goto b
	}
	Fn937(m, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[13]))))
	k = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if uint32(H) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = f + s
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(f)>>4)))) = uint8(J)
	e = f
f:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = t + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	u = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	base.MemoryFill(m, t+u, int32(0), int32(32))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d+e))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(e)
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X == 7 {
		goto g
	}
	h = v
h:
	if h == 0 {
		i = q
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = N
i:
	if i == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != i {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + O
	x = l & 65535
	y = x << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	at = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn2649(m, b+336, b+176, 87640, 1291904)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = d + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	au = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	T = Fn2518(m, R, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	A = T + U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 133
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	Fn833(m, b+208, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto d
	}
	if o&2147483519 == 67 {
		goto d
	}
	av = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(av) != 0) != 0 {
		p = n
		goto l
	}
d:
	p = b
l:
	ao = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
m:
	m.G0 = b + 2432
	return
a:
	return
e:
	K = Fn2540(m, s, 72)
	a = m.M
	e = K
	goto f
g:
	h = base.I32_trunc_sat_f64_u(as)
	goto h
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	Fn1559(m, b+320, b+192, 98344, 1291832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto m
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, e, f, w, x, y, z, A, B int32
	var C int32
	var g, h, D, E, F, G, c, H, I, J, K, i, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, j int64
	var k, l, d, n, o, ab float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+208)) < 131073 {
		goto c
	}
	Fn937(m, b+208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1565(m, b+2256, b+16, 92672, b, 1154024, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2272
	return
b:
	return
g:
	Fn2538(m, 42, 67144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn2649(m, b+2256, b+144, 93104, 1153736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(c+-1) {
		goto i
	}
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto a
	}
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn2649(m, b+176, b+112, 93120, 1153808)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	o = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if c != 1 {
		goto k
	}
	if i != 1 {
		goto a
	}
	if base.F64_ne(d, o) != 0 {
		goto a
	}
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn2649(m, b+2256, b+64, 72472, 1153880)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if S != 1 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.F64_ne(ab, float64(3)) != 0 {
		goto a
	}
	if base.I32_wrap_i64(c) == 0 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1565(m, b+2256, b+48, 93136, b+32, 1153952, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto h
f:
	if h == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	s = Fn2524(m, b+160)
	a = m.M
	if s == 0 {
		goto a
	}
	goto d
i:
	if c == 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	u = Fn2524(m, b+128)
	a = m.M
	if u == 0 {
		goto a
	}
	goto j
k:
	e = base.I32_wrap_i64(i)
	f = base.I32_wrap_i64(c)
	if f&-129 != 67 {
		goto m
	}
	if e&-129 == 67 {
		goto n
	}
m:
	if f != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(o) {
		goto a
	}
	goto e
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	w = Fn2631(m, b+96, b+80)
	a = m.M
	if w == 0 {
		goto a
	}
	goto e
l:
	Fn2538(m, 42, 67144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, d, z, A, B, C, D, E, F, G, H, e, f, I int64
	var J, K, L, g, h, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, i int64
	var j, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+320)) < 131073 {
		goto c
	}
	Fn937(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn2649(m, b+304, b+192, 94616, 1207016)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	if 1 < uint64(d+-1) {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn2649(m, b+224, b+160, 88064, 1207088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn2649(m, b+272, b+144, 97072, 1207160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	t = Fn2630(m, b+128, 87936, 5)
	a = m.M
	if t == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn2649(m, b+240, b+112, 97688, 1207232)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = 4681451130721402880
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1716(m, b+256, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn1723(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2368
		return
	}
a:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	goto d
e:
	if d == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	q = Fn2524(m, b+176)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	goto g
}
func Fn920(m *base.Module, l0 float64) float64 {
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
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, f, e, D, E, c, h, g, F, G, H, i, I int32
	var j, k, J, K, L, N, O, P, l, Q int32
	var n, R, S, o, d, p, q, T, U, V, W, X, r, s, Y, Z int64
	var aa, ab, ac, ad, ae, af, t, ag, ah, ai, aj, ak, al, am, an, u int64
	var ao, ap, aq, v, w, x, y, z, ar, as float64
	A = m.G0
	b = A - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+192)) < 131073 {
		goto f
	}
	Fn937(m, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
f:
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto a
	}
i:
	f = base.I32_wrap_i64(n)
	if f != 33 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	e = b + 176
	D = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(b+144)))
	g = h + base.I32_trunc_sat_f64_u(ap)
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == D {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != 0 {
		goto l
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
c:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	i = base.I32_wrap_i64(q)
	if i == 33 {
		goto m
	}
	if i != 6 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
g:
	m.G0 = c + 48
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	I = Fn2630(m, b+128, 7664, 6)
	a = m.M
	v = base.F64_convert_i32_s(I)
o:
	if base.F64_eq(v, float64(0)) != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, _consts[40]))
	x = *(*float64)(unsafe.Add(a, _consts[41]))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto p
	}
	if r != 1 {
		goto d
	}
	if base.F64_eq(w, x) != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1720(m, b+160, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(t+-1) {
		goto q
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto a
	}
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn2649(m, b+2240, b+32, 64256, 1050768)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if 33030144 <= uint32(b+2240) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+2240)) < 131073 {
		goto h
	}
	Fn937(m, b+2240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	l = base.I32_trunc_sat_f64_u(ar) << 4
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))) = 6
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = as
r:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 4288
	return
b:
	return
a:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn939(m, b+2240, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto r
j:
	v = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto o
l:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+H)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2519(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto g
m:
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto g
p:
	j = base.I32_wrap_i64(r)
	k = base.I32_wrap_i64(s)
	if k&-129 != 67 {
		goto s
	}
	if j&-129 == 67 {
		goto t
	}
s:
	if k != j {
		goto d
	}
	if base.I32_trunc_sat_f64_u(w) != base.I32_trunc_sat_f64_u(x) {
		goto d
	}
	goto a
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	J = Fn2631(m, b+112, b+96)
	a = m.M
	if J != 0 {
		goto a
	}
	goto d
q:
	if t == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	L = Fn2524(m, b+48)
	a = m.M
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d, v, w, x, e, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac int64
	var f, g float64
	h = m.G0
	a = h - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+352)) < 131073 {
		goto c
	}
	Fn937(m, a+352)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	k = Fn1362(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(k)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	Fn2649(m, a+320, a+240, 64328, 1049760)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if o != 6 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn1541(m, a+256, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(e+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn1716(m, a+304, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2400
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn2649(m, a+272, a+224, 64160, 1052064)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	Fn1723(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn2649(m, a+288, a+112, 64160, 1050840)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn1723(m, a+304, a+96, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	p = Fn2524(m, a+128)
	b = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, c, C, d, D, E, F int32
	var e, G, H, I, J, K, L, N, O, P, Q, f, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, g, h int64
	var i, j, af, ag, ah float64
	_ = w
	k = m.G0
	b = k - 4352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+256)) < 131073 {
		goto b
	}
	Fn937(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e != 5 {
		goto i
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn1075(m, b+240, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1263(m, b+2304, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4352
	return
a:
	return
i:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn951(m, b+2304, b+192, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(f+-1) {
		goto j
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto d
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1155(m, b+2304, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	w = base.B2i32(33030144 <= uint32(b+2304))
	if 33030144 <= uint32(b+2304) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+2304)) < 131073 {
		goto f
	}
	Fn937(m, b+2304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, _consts[45])) = af
	*(*int64)(unsafe.Add(a, _consts[44])) = 6
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2304) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+2304)) < 131073 {
		goto g
	}
	Fn937(m, b+2304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	c = B + base.I32_trunc_sat_f64_u(ag)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[48])) = C
	if e == 195 {
		goto k
	}
	d = 5
l:
	*(*int32)(unsafe.Add(a, _consts[49])) = d
	*(*float64)(unsafe.Add(a, _consts[50])) = base.F64_convert_i32_u(c + 4)
	ah = *(*float64)(unsafe.Add(a, _consts[51]))
	if 33030144 <= uint32(b+2304) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2304)) < 131073 {
		goto h
	}
	Fn937(m, b+2304)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ah), int32(2))
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn945(m, b+2304, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn1075(m, b+224, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn1263(m, b+2304, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn949(m, b+2304, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
j:
	if f == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	r = Fn2524(m, b+160)
	a = m.M
	if r == 0 {
		goto e
	}
	goto d
k:
	d = 4
	goto l
}
func Fn1070(m *base.Module, l0 int32, l1 int32) {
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
	Fn1156(m, b+208, b+112)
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
	aj = Fn2540(m, D, 72)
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
	Fn1155(m, b+208, b+32, b+16)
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
	Fn2623(m, b+208, e, b)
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
	Fn2538(m, 42, 5296)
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
	Fn2608(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[52]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[13]))))
	r = E * 12
	p = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14]))) = p + F
		al = *(*int32)(unsafe.Add(a, _consts[16]))
		am = 72
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		e = p
		goto f
	}
	an = Fn2540(m, F, 72)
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
	Fn1120(m, b+192, b+96, b+80)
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
	Fn1155(m, b+176, b+64, b+48)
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
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ba, b, ab, bb, e, ac, D, bc, bd, E, ad, ae, f, af, g, ag int32
	var ah, be, h, k, bf, bg, bh, F, bi, ai, G, r, bj, bk, aj, bl int32
	var bm, bn, bo, ak, al, H, s, bp, bq, br, am, bs, i, l, bt, bu int32
	var bv, I, bw, an, J, t, bx, by, ao, bz, bA, bB, bC, n, ap, K int32
	var L, aq, ar, as, at, au, u, av, bD, aw, v, bE, w, x, ax, o int32
	var ay, az, p, N, bF, O, P, bG, aA, y, aB, aC, aD, aE, aF, aG int32
	var Q, R, aH, bH, bI, aI, aJ int32
	var aK, aL, bJ, bK, bL, bM, bN, bO, aM, bP, bQ, aN, S, bR, bS, aO int64
	var aP, T, aQ, U, aR, aS, z, aT, aU, aV, bT, bU, bV, aW, V, bW int64
	var bX, aX, aY, W, aZ, X, a0, a1, A, a2, a3, a4, bY, Y, a5, bZ int64
	var b0, b1 int64
	var b2, b3, b4, b5, j, a6, a7, c, a8, Z, a9, aa, B, b6, C, d float64
	var q float64
	_, _, _, _, _, _ = bg, bl, bo, bu, bz, bC
	ba = m.G0
	b = ba - 64
	m.G0 = b
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aK == 0 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = base.B2i32(aK != 0) | base.B2i32(base.I32_trunc_sat_f64_u(b2) != 0)
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn1452(m, b+48, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bM
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = base.I32_trunc_sat_f64_u(b3)
	D = *(*int32)(unsafe.Add(a, uint32(e+ac)))
	if ab != 0 {
		goto s
	}
	f = D
a:
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aM == 195 {
		a5 = aM
		a9 = a8
		goto g
	}
	af = e + base.I32_trunc_sat_f64_u(a8)
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = g + 6
	if uint32(ag) < 8193 {
		goto t
	}
	ah = 195
	be = m.G0
	h = be - 32
	m.G0 = h
	k = ag
h:
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	if bf != 0 {
		goto u
	}
	Fn2542(m)
	a = m.M
	goto h
q:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	ab = 0
	goto r
f:
	return
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto v
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b4
w:
	E = 0
	a6 = float64(0)
	if base.F64_gt(j, a6)|base.F64_lt(j, a6) != 1 {
		f = E
		goto a
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = j
		goto x
	}
	a7 = base.F64_trunc(j)
	if base.F64_eq(a7, float64(0)) != 0 {
		f = E
		goto a
	}
	c = a7
x:
	if base.F64_le(c, float64(0)) != 0 {
		f = E
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(D)) != 0 {
		f = D
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_s(c)
	goto a
v:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	Fn1023(m, b+48, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	j = b5
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	ad = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	ae = ad
B:
	f = ae
	goto a
y:
	ad = -2147483648
	goto z
A:
	ae = 0
	goto B
g:
	u = base.I32_trunc_sat_f64_u(a9)
	aa = float64(0)
	if base.I32_wrap_i64(a5) != 0 {
		goto C
	}
	if u == 0 {
		q = aa
		goto b
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if av != -1 {
		y = av
		goto D
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	B = float64(0)
	bD = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)))
	v = aw + base.I32_trunc_sat_f64_u(b6)
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aw+(bE-w)+-4)))
	if x < bD {
		d = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < ax {
		P = ax
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(b1)
	if 83 <= o {
		goto E
	}
	p = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < N {
		goto F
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
G:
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
	aA = base.I32_trunc_sat_f64_s(d)
H:
	y = aA
D:
	aB = f - y
	if aB < 0 {
		q = aa
		goto b
	}
	if 1 <= y {
		goto I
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
	ap = 4
	K = n + e + ap
	L = af + ap
	aq = g
J:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(ar) <= 255 {
		goto K
	}
	Y = 0
	Z = float64(0)
L:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	a5 = Y
	a9 = Z
	goto g
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[52]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[13]))))
	H = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	if uint32(bp) <= uint32(s) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14]))) = s + al
	bq = *(*int32)(unsafe.Add(a, _consts[16]))
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(s)>>4)))) = uint8(br)
	n = s
	goto e
N:
	n = aj
	goto e
O:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bT) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[55]))
	bo = Fn2512(m, bn, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))) = r + ai
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(r)>>4)))) = uint8(ah)
	aj = r
	goto n
u:
	bg = 0
	bP = *(*int64)(unsafe.Add(a, _consts[56]))
	bQ = *(*int64)(unsafe.Add(a, _consts[57]))
	aN = bP + bQ
	S = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bR = *(*int64)(unsafe.Add(a, _consts[59]))
	if bR < 51 {
		U = S
		goto Q
	}
	bS = *(*int64)(unsafe.Add(a, _consts[60]))
	aO = bS << 1
	aP = 134217728
	if aO < aP {
		goto R
	}
	T = aP
S:
	if S < T {
		goto T
	}
	aQ = S
U:
	U = aQ
Q:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aS) < uint64(aR) {
		goto V
	}
	z = 0
W:
	aT = 1048576
	if uint64(aT) < uint64(z) {
		goto X
	}
	aU = aT
Y:
	if uint64(z) < uint64(U) {
		goto Z
	}
	aV = U
aa:
	if aN < aV {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn2561(m, aN)
	a = m.M
ab:
	if uint32(k) < 8193 {
		goto ac
	}
	bh = Fn2562(m, k, ah)
	a = m.M
	aj = bh
	goto n
R:
	T = aO
	goto S
T:
	aQ = T
	goto U
V:
	z = int64(uint64(aR-aS) >> 2)
	goto W
X:
	aU = z
	goto Y
Z:
	aV = aU
	goto aa
ac:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[52]))))
	bi = Fn2560(m, F)
	a = m.M
	if bi == 0 {
		goto O
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[13]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	if uint32(bj) <= uint32(r) {
		k = ai
		goto h
	}
	goto P
M:
	am = 195
	bs = m.G0
	i = bs - 32
	m.G0 = i
	l = al
o:
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	if bt != 0 {
		goto ad
	}
	Fn2542(m)
	a = m.M
	goto o
ae:
	n = ao
	goto e
af:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bY = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bY) >> 20)
	bB = *(*int32)(unsafe.Add(a, _consts[55]))
	bC = Fn2512(m, bB, 33561962, i)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14]))) = t + an
	by = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(t)>>4)))) = uint8(am)
	ao = t
	goto p
ad:
	bu = 0
	bU = *(*int64)(unsafe.Add(a, _consts[56]))
	bV = *(*int64)(unsafe.Add(a, _consts[57]))
	aW = bU + bV
	V = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bW = *(*int64)(unsafe.Add(a, _consts[59]))
	if bW < 51 {
		X = V
		goto ah
	}
	bX = *(*int64)(unsafe.Add(a, _consts[60]))
	aX = bX << 1
	aY = 134217728
	if aX < aY {
		goto ai
	}
	W = aY
aj:
	if V < W {
		goto ak
	}
	aZ = V
al:
	X = aZ
ah:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(a1) < uint64(a0) {
		goto am
	}
	A = 0
an:
	a2 = 1048576
	if uint64(a2) < uint64(A) {
		goto ao
	}
	a3 = a2
ap:
	if uint64(A) < uint64(X) {
		goto aq
	}
	a4 = X
ar:
	if aW < a4 {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn2561(m, aW)
	a = m.M
as:
	if uint32(l) < 8193 {
		goto at
	}
	bv = Fn2562(m, l, am)
	a = m.M
	ao = bv
	goto p
ai:
	W = aX
	goto aj
ak:
	aZ = W
	goto al
am:
	A = int64(uint64(a0-a1) >> 2)
	goto an
ao:
	a3 = A
	goto ap
aq:
	a4 = a3
	goto ar
at:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[52]))))
	bw = Fn2560(m, I)
	a = m.M
	if bw == 0 {
		goto af
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[13]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	if uint32(bx) <= uint32(t) {
		l = an
		goto o
	}
	goto ag
m:
	at = 0
	if at < g {
		goto au
	}
	au = at
av:
	*(*int32)(unsafe.Add(a, uint32(e+n))) = au
	Y = 195
	Z = base.F64_convert_i32_u(n)
	goto L
K:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ar)
	as = aq + -1
	if as != 0 {
		K = K + 1
		L = L + 2
		aq = as
		goto J
	}
	goto m
au:
	au = g
	goto av
E:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto aw
	}
	ay = 8
ax:
	if o == 89 {
		goto ay
	}
	az = ay
az:
	p = az
	goto d
aw:
	ay = 4
	goto ax
ay:
	az = 2
	goto az
k:
	bF = Fn2527(m, C)
	a = m.M
	O = bF
	goto G
F:
	if N*p+w <= x {
		P = N
		goto j
	}
	d = B
	goto c
l:
	bG = Fn2527(m, d)
	a = m.M
	aA = bG
	goto H
I:
	aC = aB + ac
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto aA
	}
	aE = aD
aB:
	aF = 2147483647
	if uint32(u) < uint32(aF) {
		goto aC
	}
	aG = aF
aD:
	Q = aG + e + 4
	R = aE + e + 4
	aH = y
aE:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bH != bI {
		q = aa
		goto b
	}
	aI = 1
	aJ = aH + -1
	if aJ != 0 {
		Q = Q + aI
		R = R + aI
		aH = aJ
		goto aE
	}
	q = float64(1)
	goto b
aA:
	aE = aC
	goto aB
aC:
	aG = u
	goto aD
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1452(m, b+48, b+32)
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
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	if bd != 0 {
		goto v
	}
	Fn2542(m)
	a = m.M
	goto i
f:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn1023(m, b+48, b+16)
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
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[13]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	if uint32(bn) <= uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14]))) = s + ak
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bm = Fn2512(m, bl, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))) = r + ah
	bi = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aK)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	bf = Fn2562(m, k, ag)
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
	bg = Fn2560(m, F)
	a = m.M
	if bg == 0 {
		goto M
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[13]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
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
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	if br != 0 {
		goto ab
	}
	Fn2542(m)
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
	bA = Fn2512(m, bz, 33561962, i)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14]))) = t + am
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aT)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	bt = Fn2562(m, l, al)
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
	bu = Fn2560(m, I)
	a = m.M
	if bu == 0 {
		goto ad
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[13]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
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
	bD = Fn2527(m, C)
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
	bE = Fn2527(m, d)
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
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, b, ad, aZ, a0, a1, a2, F, f, g, ae, af, a3, ag, ah, G int32
	var p, a4, a5, a6, a7, h, ai, aj, H, I, q, r, s, a8, ak, a9 int32
	var al, ba, bb, J, K, am, L, N, an, bc, ao, ap, bd, t, aq, O int32
	var be, bf, P, ar, as, e, bg, Q, i, j, at, au, bh, av, aw, R int32
	var u, bi, bj, bk, bl, k, ax, ay, S, T, v, w, x, bm, az, bn int32
	var aA, bo, bp, U, V, aB, W, X, aC, bq, aD, Y, aE, br, aF, y int32
	var bs, z, A, aG, n, aH, aI, o, Z, bt, aa, ab, bu, aJ, ac, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, B, bv, bw, aS int32
	var bx, by, bz, bA, bB, bC, l, aT, aU, c, bD, bE, C, bF, D, d float64
	var aV, E float64
	var bG, bH, bI, bJ, bK, bL, bM, aW, aX, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV int64
	aY = m.G0
	b = aY - 80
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
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG&4294967167 != 67 {
		goto r
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
s:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bM
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 195 {
		goto g
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(by)
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a3 = Fn2540(m, af, 67)
	a = m.M
	h = a3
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a8)
	ak = 6
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a9)
	al = 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(bb)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bc)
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
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aW == 0 {
		goto x
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = base.B2i32(aW != 0) | base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0)
y:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn1452(m, b+64, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = base.I32_trunc_sat_f64_u(bA)
	O = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ap != 0 {
		goto z
	}
	e = O
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg != 195 {
		goto A
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bD)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	at = j << 1
	au = at + 6
	if uint32(au) < 8193 {
		goto B
	}
	bh = Fn2540(m, au, 67)
	a = m.M
	k = bh
j:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto k
	}
	ax = j & 3
	if uint32(j) < 4 {
		V = 0
		goto C
	}
	ay = 0
	S = k
	T = Q
D:
	v = i + S
	w = 4
	x = i + T
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bm)
	az = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bn)
	aA = 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x+az))))
	*(*uint16)(unsafe.Add(a, uint32(v+aA))) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bp)
	U = ay + w
	if j&-4 != U {
		ay = U
		S = S + aA
		T = T + w
		goto D
	}
	if ax == 0 {
		goto k
	}
	V = U
C:
	aB = 4
	W = V + Q + i + aB
	X = k + V<<1 + i + aB
	aC = ax
E:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bq)
	aD = aC + -1
	if aD != 0 {
		W = W + 1
		X = X + 2
		aC = aD
		goto E
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
A:
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bE)
	aE = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aE != -1 {
		ac = aE
		goto F
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	C = float64(0)
	br = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aF + base.I32_trunc_sat_f64_u(bF)
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aF+(bs-z)+-4)))
	if A < br {
		d = C
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aG {
		ab = aG
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bV)
	if 83 <= n {
		goto G
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto H
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aa = base.I32_trunc_sat_f64_s(D)
I:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
l:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aJ = base.I32_trunc_sat_f64_s(d)
J:
	ac = aJ
F:
	aV = float64(0)
	aK = e - ac
	if aK < 0 {
		E = aV
		goto e
	}
	aL = 1
	aM = ac << (uint(aL) % 32)
	if aL <= aM {
		goto K
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bx) != 0 {
		goto f
	}
	Fn2538(m, 42, 38568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2538(m, 42, 38568)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn1016(m, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[52]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[13]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	if !(uint32(a4) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))) = p + ah
		a5 = *(*int32)(unsafe.Add(a, _consts[16]))
		a6 = 67
		*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(p)>>4)))) = uint8(a6)
		h = p
		goto h
	}
	a7 = Fn2540(m, ah, 67)
	a = m.M
	h = a7
	goto h
x:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l3))) = aX
	ap = 0
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be != 1 {
		goto L
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = bB
M:
	P = 0
	aT = float64(0)
	if base.F64_gt(l, aT)|base.F64_lt(l, aT) != 1 {
		e = P
		goto a
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto N
	}
	aU = base.F64_trunc(l)
	if base.F64_eq(aU, float64(0)) != 0 {
		e = P
		goto a
	}
	c = aU
N:
	if base.F64_le(c, float64(0)) != 0 {
		e = P
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(O)) != 0 {
		e = O
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_s(c)
	goto a
L:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	Fn1023(m, b+64, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bC
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto O
	}
	ar = 2147483647
P:
	if base.F64_ne(c, c) != 0 {
		goto Q
	}
	as = ar
R:
	e = as
	goto a
O:
	ar = -2147483648
	goto P
Q:
	as = 0
	goto R
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+13)>>3))+uint32(_consts[52]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[13]))))
	R = av * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	bi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	if !(uint32(bi) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14]))) = u + aw
		bj = *(*int32)(unsafe.Add(a, _consts[16]))
		bk = 67
		*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(u)>>4)))) = uint8(bk)
		k = u
		goto j
	}
	bl = Fn2540(m, aw, 67)
	a = m.M
	k = bl
	goto j
G:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto S
	}
	aH = 8
T:
	if n == 89 {
		goto U
	}
	aI = aH
V:
	o = aI
	goto d
S:
	aH = 4
	goto T
U:
	aI = 2
	goto V
m:
	bt = Fn2527(m, D)
	a = m.M
	aa = bt
	goto I
H:
	if Z*o+z <= A {
		ab = Z
		goto l
	}
	d = C
	goto c
n:
	bu = Fn2527(m, d)
	a = m.M
	aJ = bu
	goto J
K:
	aN = aK<<1 + aq
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	aQ = 2147483647
	if uint32(Y) < uint32(aQ) {
		goto Y
	}
	aR = aQ
Z:
	B = 0
aa:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aR+t+4+B))))
	if bv != bw {
		E = aV
		goto e
	}
	aS = B + 2
	if aS < aM {
		B = aS
		goto aa
	}
	E = float64(1)
	goto e
W:
	aP = aN
	goto X
Y:
	aR = Y
	goto Z
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ag = Fn2540(m, G, 67)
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
	Fn1574(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
k:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto d
	}
	Fn2538(m, 42, 33680)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 33680)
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
	Fn1016(m, b+128, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+13)>>3))+uint32(_consts[52]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[13]))))
	u = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if !(uint32(ah) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = k + I
		ai = *(*int32)(unsafe.Add(a, _consts[16]))
		aj = 67
		*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(k)>>4)))) = uint8(aj)
		e = k
		goto f
	}
	ak = Fn2540(m, I, 67)
	a = m.M
	e = ak
	goto f
s:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1023(m, b+128, b+64)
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
	Fn1023(m, b+128, b+48)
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
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aj = Fn2540(m, H, 67)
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
	Fn1574(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
j:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto d
	}
	Fn2538(m, 42, 28952)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2538(m, 42, 28952)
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
	Fn1016(m, b+128, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+13)>>3))+uint32(_consts[52]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[13]))))
	u = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if !(uint32(ak) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = k + J
		al = *(*int32)(unsafe.Add(a, _consts[16]))
		am = 67
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(k)>>4)))) = uint8(am)
		f = k
		goto f
	}
	an = Fn2540(m, J, 67)
	a = m.M
	f = an
	goto f
r:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn1023(m, b+128, b+64)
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
	Fn1023(m, b+128, b+48)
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
func Fn1148(m *base.Module, l0 int32, l1 int32) {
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
	a5 = Fn2540(m, ag, 67)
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
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	if bh != 0 {
		goto C
	}
	Fn2542(m)
	a = m.M
	goto l
q:
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto f
	}
	Fn2538(m, 42, 37312)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2538(m, 42, 37312)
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
	Fn1016(m, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	goto s
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+13)>>3))+uint32(_consts[52]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[13]))))
	F = ah * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	if !(uint32(a6) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = q + ai
		a7 = *(*int32)(unsafe.Add(a, _consts[16]))
		a8 = 67
		*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(q)>>4)))) = uint8(a8)
		i = q
		goto h
	}
	a9 = Fn2540(m, ai, 67)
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
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[13]))))
	V = ay * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	if uint32(br) <= uint32(z) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))) = z + az
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bq = Fn2512(m, bp, 33561962, l)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = l + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))) = y + aw
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aI)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bj = Fn2562(m, o, av)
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
	bk = Fn2560(m, T)
	a = m.M
	if bk == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[13]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	bl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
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
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	if bv != 0 {
		goto Z
	}
	Fn2542(m)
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
	bE = Fn2512(m, bD, 33561962, n)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14]))) = A + aB
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aR)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bx = Fn2562(m, p, aA)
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
	by = Fn2560(m, W)
	a = m.M
	if by == 0 {
		goto ab
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[13]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	if uint32(bz) <= uint32(A) {
		p = aB
		goto n
	}
	goto ac
G:
	aG = S
	goto H
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1155(m, b+176, b+16, b)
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
	Fn1120(m, b+176, b+128, b+112)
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
	Fn1168(m, b+144, b+64)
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
	Fn1155(m, b+160, b+96, b+80)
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
	Fn1155(m, l0, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2615(m, d, f, b+128)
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
	Fn1160(m, b+256, b+96, b+80, b+64)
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
	Fn1160(m, b+272, b+224, b+208, b+192)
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
	Fn1168(m, b+256, b+112)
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
	Fn2615(m, d, g, b)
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
	Fn1160(m, b+256, b+176, b+160, b+144)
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
	Fn1160(m, b+240, b+48, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, j, o, Q, R, S, p, T, U, c, d, V, W, X int32
	var k, q, f, l, r, Y, s, Z, aa, t, u, v, g, w, ab, ac int32
	var ad, n, x, ae, y, af, z, ag, A, B int32
	var ah, ai, h, aj, ak, C, al, am, an, ao, D, ap, aq, ar, E, as int64
	var at, F int64
	var G, H, I, au, i, J, K, L, N, e float64
	O = m.G0
	b = O - 160
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	if P != 0 {
		e = float64(0)
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn1541(m, b+144, b+96)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if h == 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = base.I32_trunc_sat_f64_u(G)
	if h != 7 {
		goto g
	}
	if j == 0 {
		goto c
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	o = base.I32_wrap_i64(h)
	if o == 7 {
		p = j
		goto f
	}
	if o != 33 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1279(m, b+144, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(C+-1) {
		goto i
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = float64(0)
	i = base.F64_convert_i32_u(base.F64_gt(H, I) | base.F64_lt(H, I) ^ 1)
e:
	J = float64(0)
	if base.F64_ne(i, J) != 0 {
		e = J
		goto a
	}
j:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + j
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if V != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	k = W
l:
	if k < 1 {
		goto c
	}
	q = d + 12
	f = 0
	l = c + 8
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if r != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	s = c + Y + f*20
	u = s + 18
	v = s
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(g)
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	if g == 5 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	L = float64(0)
	ab = Fn1117(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if ab != -1 {
		e = L
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto p
	}
	x = q
q:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if n != 0 {
		goto r
	}
	y = 20
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae+f*y+16))))
	if af&8 != 0 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	F = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	z = Fn2644(m, b+16, b)
	a = m.M
	if z != 2 {
		A = z
		goto t
	}
	if 1 < uint32((g+-1)&255) {
		goto b
	}
	if g == 2 {
		goto u
	}
	N = K
v:
	if base.F64_ne(N, float64(0)) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+304))
	A = base.B2i32(ag == 0)
t:
	if A != 0 {
		e = L
		goto a
	}
b:
	B = f + 1
	if k != B {
		f = B
		l = l + 12
		goto m
	}
c:
	e = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 160
	return
f:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+p)+4)))
	i = base.F64_convert_i32_u(U & 1)
	goto e
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1163(m, b+128, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	if base.I32_wrap_i64(D) != 7 {
		goto j
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+112))
	p = base.I32_trunc_sat_f64_u(au)
	goto f
d:
	return
i:
	if base.B2i32(C == 0) != 0 {
		i = base.F64_convert_i32_u(int32(1))
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	R = Fn2524(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(R == 0))
	goto e
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = X
	goto l
n:
	Z = *(*int32)(unsafe.Add(a, _consts[62]))
	aa = *(*int32)(unsafe.Add(a, uint32(c+Z+r*24)+8))
	t = l + aa
	u = t + 9
	v = t
	goto o
p:
	x = c + ad + n*24 + 8
	goto q
r:
	y = 12
	goto s
u:
	N = base.F64_convert_i32_u(w)
	goto v
}
func Fn1192(m *base.Module, l0 int32) int32 {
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
	Fn1165(m, b+96, b+48)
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
	Fn1446(m, b+64, f)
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
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn1165(m, b+96, b+16)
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
	Fn1446(m, b+112, 7)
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
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[64])) = av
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
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	if U == V {
		d = T
		goto b
	}
	W = Fn1362(m)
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
	aa = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = aa + x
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
	Fn1163(m, b+112, b+32)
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
	Fn1163(m, b+112, b)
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
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1176(m, l0, b+112, b+96, b+80, l4)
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
	am = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn1308(m, l0, b+64, b+48, b+32, l4)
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
	av = *(*int32)(unsafe.Add(a, _consts[62]))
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
	B = *(*int32)(unsafe.Add(a, _consts[62]))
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
	au = Fn2631(m, b+16, b)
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
	G = Fn1619(m, D, g, l4)
	a = m.M
	if G == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1016(m, a+288, a+176)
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
	Fn1201(m, a+208, a+160, a+144)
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
	Fn1016(m, a+272, a+128)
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
	Fn1201(m, a+224, a+112, a+96)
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
	Fn1163(m, a+224, a+80)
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
	Fn2641(m, a+208, a+64, a+48)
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
	Fn1550(m, a+288, a+32, a+16, a, 2)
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
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, F, G, H, I, h, c, J, K, L, N, r, s, t, u int64
	var O, P, v, w, Q, R, S, x, T, U, V, y, W, X, Y, Z int64
	var aa int64
	var ab, b, ac, z, i, f, A, e, ad, ae, af, B, g, j, k, l int32
	var C, D, ag, ah, n, o, ai, aj, ak, al, am, an, ao int32
	var ap, aq, E, p float64
	q = 0
	ab = m.G0
	b = ab - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 72 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(ap)
	f = z + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A < 1 {
		goto b
	}
	e = A + -1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ad) <= uint32(e) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(z+ae+e<<3)))
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	j = g + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(k) <= uint32(e) {
		n = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(l) <= uint32(e) {
		n = g
		goto d
	}
	if uint32(k) < uint32(l) {
		goto i
	}
	C = l
j:
	D = (C - e) << 3
	if D == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryFill(m, g+ag+e<<3, int32(0), D)
k:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	n = ah
d:
	*(*int32)(unsafe.Add(a, uint32(n+i))) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 288
	return
f:
	Fn2538(m, 42, 5200)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto f
	}
	if h != 7 {
		goto l
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto f
	}
l:
	o = base.I32_wrap_i64(h)
	if uint32(o+-1) < 2 {
		goto g
	}
	if o == 195 {
		goto g
	}
	if o != 67 {
		goto m
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	Fn1399(m, b+208, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn1156(m, b+272, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(E, float64(0)) != 0 {
		goto o
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1540(m, b+272, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto e
h:
	if d&4398046511104 != 0 {
		B = b + 256
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
i:
	C = k
	goto j
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	goto n
a:
	return
o:
	p = base.F64_add(E, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn1158(m, b+240, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn1262(m, b+256, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn1540(m, b+256, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto e
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2538(m, 42, 37632)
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
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ad + -1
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
	Fn1174(m, b+160, b+40, b+24, b+8)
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
	Fn2538(m, 42, 37664)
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
	Fn1161(m, b+208, b+136, b+120)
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
	Fn1277(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = u
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	h = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	x = Fn933(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = x
	if x != 0 {
		goto x
	}
	Fn1337(m)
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
	Fn1016(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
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
	W = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn21(m, j, D)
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
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1173(m, b+176, b+112, b+96, -1793307432)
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
	Fn1311(m, b+144, b+48)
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
	Fn1716(m, b+144, b+32, b+16, b)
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
	S = Fn2631(m, b+80, b+64)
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
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	l = Fn1548(m, c+16, c, x, l4)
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
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, i, L, N, O, k, p, P, Q, R, q, r, s, l int32
	var j, S, T, U, n, V, W, o, t, X int32
	var u, Y, Z, v, w, aa, ab, g, x, y, ac, ad, ae, af, ag, ah int64
	var z, A, ai, aj, h, B, C, ak, al, am, an, ao, ap, c int64
	var D, E, e, F, G, aq, ar, f, H, I, as, at, d float64
	J = m.G0
	b = J - 240
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(u+-1) {
		goto f
	}
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = float64(0)
	i = base.F64_gt(D, E) | base.F64_lt(D, E)
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 0 {
		goto g
	}
	e = base.F64_convert_i32_s(i)
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(v+-1) {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
	c = 2
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 240
	return
f:
	if base.B2i32(u == 0) != 0 {
		i = 0
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	K = Fn2524(m, b+160)
	a = m.M
	i = K
	goto d
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	r = 34
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(R)%32))+uint32(_consts[13]))))
	l = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	if uint32(S) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = j + s
	T = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(j)>>4)))) = uint8(r)
	n = j
j:
	*(*int64)(unsafe.Add(a, uint32(Q+n))) = base.I64_extend_i32_u(i) | -2234207627640832
	f = base.F64_convert_i32_u(n)
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(z+-1) {
		goto k
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto c
	}
	c = 34
	d = f
	goto a
e:
	g = 2
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) == 57560 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	x = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1173(m, b+224, b+48, b+32, 132808088)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if k&-129 == 67 {
		c = g
		d = e
		goto a
	}
	if k < 6 {
		c = g
		d = e
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ar) != p) == p {
		c = g
		d = e
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1182(m, b+192, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = g
	d = e
	goto a
h:
	w = 2
	if v == 0 {
		c = w
		d = e
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	N = Fn2524(m, b+64)
	a = m.M
	if N == 0 {
		c = w
		d = e
		goto a
	}
	goto e
b:
	return
i:
	U = Fn2540(m, s, r)
	a = m.M
	n = U
	goto j
c:
	h = 34
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(as) == 57560 {
		c = h
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	B = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn1173(m, b+224, b+128, b+112, 132808088)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if o&-129 == 67 {
		c = h
		d = f
		goto a
	}
	if o < 6 {
		c = h
		d = f
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != t) == t {
		c = h
		d = f
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1182(m, b+192, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = h
	d = f
	goto a
k:
	A = 34
	if z == 0 {
		c = A
		d = f
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	V = Fn2524(m, b+144)
	a = m.M
	if V == 0 {
		c = A
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn1411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1035(m, b+144, b+128)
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
	ac = Fn2631(m, b+112, b+96)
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
	ae = Fn2644(m, b+48, b+32)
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
	af = Fn2644(m, b+16, b)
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
	ad = Fn2631(m, b+80, b+64)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, n, f, E, g, o, c, p, q, r, F, G, s, t, u int64
	var H, I, v, J, K, w, L int64
	var N, b, h, x, i, e, O, P, Q, y, R, S, T, z, U, j int32
	var V, W, k, X, Y int32
	var Z, aa, A, B, C, D float64
	d = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	h = base.I32_trunc_sat_f64_u(Z)
	x = 2
	Fn2615(m, h, x, b+96)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e = i + h
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < uint32(x) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(P) < 2 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+Q)+8))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	if f&4398046511104 == 0 {
		goto f
	}
	y = b + 128
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	A = aa
	g = E
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	if base.I32_wrap_i64(g) != 6 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto i
	}
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1727(m, b+128, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		goto d
	}
	if j < 6 {
		goto d
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(B) == 0) != 0 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1173(m, b+176, b+48, b+32, 931225541)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(v+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = float64(0)
	k = base.F64_gt(C, D) | base.F64_lt(C, D)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(k)
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn2615(m, h, 2, b)
	a = m.M
	m.G0 = b + 208
	return
d:
	Fn2538(m, 42, 4344)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2538(m, 42, 4272)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto g
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+T)))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		z = b + 128
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
j:
	if base.B2i32(v == 0) != 0 {
		k = 0
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	W = Fn2524(m, b+16)
	a = m.M
	k = W
	goto e
}
func Fn1446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	if 66 < l1 {
		goto d
	}
	switch l1 + -35 {
	case 0:
		goto c
	case 1:
		goto b
	default:
	}
	if l1 == 1 {
		goto c
	}
e:
	if l1&-33 != 2 {
		goto f
	}
	d = Fn1350(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	ad = Fn1360(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
b:
	b = Fn1375(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(b)
	return
d:
	if l1 == 195 {
		goto b
	}
	if l1 != 67 {
		goto e
	}
	goto b
a:
	return
f:
	switch l1 + -5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 23:
		goto m
	case 25:
		goto n
	case 26:
		goto o
	case 27:
		goto p
	case 35:
		goto q
	case 36:
		goto r
	case 37:
		goto s
	case 38:
		goto t
	case 39:
		goto u
	case 40:
		goto v
	case 42:
		goto w
	case 46:
		goto x
	case 48:
		goto y
	case 49:
		goto z
	case 50:
		goto A
	case 51:
		goto B
	case 67:
		goto C
	}
	ab = Fn1362(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	return
B:
	Z = Fn1393(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
A:
	X = Fn1392(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
z:
	V = Fn1391(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
y:
	T = Fn1389(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
x:
	R = Fn1390(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
w:
	P = Fn1383(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
v:
	N = Fn1366(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
u:
	K = Fn1379(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
t:
	I = Fn1368(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
s:
	G = Fn1381(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
r:
	E = Fn1344(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
q:
	C = Fn1347(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
p:
	A = Fn1364(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
o:
	y = Fn1385(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn1388(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn1386(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn1357(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn1373(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
j:
	o = Fn1352(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
i:
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
C:
	j = Fn1349(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn1353(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
g:
	f = Fn1377(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1198(m, b+320, b+240, b+224)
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
	if l != 62840 {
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
	Fn1067(m, l0, b+64, b+48)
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
	Fn1197(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1198(m, b+288, b+144, b+128)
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
	Fn1716(m, l0, b+112, b+96, b+80)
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
	Fn1716(m, l0, b+32, b+16, b)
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
	Fn1016(m, b+320, b+208)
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
	Fn1016(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1537(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, b, au, G, c, r, H, k, I, av, J, K, s, t, aw, L int32
	var u, d, N, O, P, v, w, l, Q, ax, R, g, x, ay, S, az int32
	var T, U, aA, V, n, aB, y, z, o, W, X, aC, p, A, q, aD int32
	var Y, h, Z, aa, aE, ab, ac, aF, ad, B, aG, aH, ae, C, af, ag int32
	var i, ah, aI, aJ, D, E, F, aK, ai, aL, e, aM, aj, aN, f int32
	var aO, aP, ak, aQ, al, am, an, aR, aS, aT, ao, ap, aq, ar, aU int64
	var as, aV, j, aW float64
	at = m.G0
	b = at - 160
	m.G0 = b
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn1163(m, b+144, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	G = 304
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+304))
	H = r + G
	if r < 4 {
		s = G
		t = 374761393
		goto g
	}
	k = 308
	I = 374761393
h:
	av = *(*int32)(unsafe.Add(a, uint32(c+k)))
	J = base.I32_rotl(av*-1028477379+I, int32(17)) * 668265263
	K = k + 4
	if K <= H {
		k = K
		I = J
		goto h
	}
	s = k + 0
	t = J
g:
	as = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if s == H {
		u = t
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	L = -1
	u = base.I32_rotl(aw&int32(int64(L<<(uint(r<<3)%32))^int64(L))*-1028477379+t, int32(17)) * 668265263
i:
	d = 0
	N = base.I32_trunc_sat_f64_u(as)
	if N == d {
		f = d
		goto a
	}
	O = (int32(uint32(u)>>15) ^ u) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	v = int32(uint32(P)>>16) ^ P
	ak = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn1538(m, b+144, b+80)
	a = m.M
	w = c + N
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if Q&8 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	R = ax * 20
	if R < 1 {
		f = d
		goto a
	}
	g = l
k:
	x = c + g
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay != v {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S == 304 {
		e = g
		goto b
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(S)
	am = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	aR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	az = Fn2631(m, b+16, b)
	a = m.M
	if az != 0 {
		e = g
		goto b
	}
l:
	T = g + 20
	if T < R+l {
		g = T
		goto k
	}
	f = d
a:
	m.G0 = b + 160
	return f
f:
	return 0
b:
	if e == 0 {
		f = d
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aW))))
	aj = c + e
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+17)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = base.F64_convert_i32_u(aM)
	f = e
	goto a
j:
	if Q&32 == 0 {
		goto m
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	U = b + 144
	aA = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+64)))
	n = V + base.I32_trunc_sat_f64_u(aV)
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = V + aB
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	o = z & 31
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(1) << (uint(z) % 32)
	if X < 16 {
		p = aA
		goto c
	}
	if 15 < uint32(o) {
		goto n
	}
	j = base.F64_convert_i32_u(int32(5) << (uint(o) % 32))
o:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(j)
c:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if p == 0 {
		goto p
	}
	base.MemoryFill(m, A, int32(0), p)
p:
	if W < 1 {
		goto q
	}
	q = 0
r:
	aD = *(*int32)(unsafe.Add(a, uint32(y+q*20)))
	Y = aD
s:
	h = Y & int32(int64(int32(2)<<(uint(o)%32))+int64(int32(-1)))
	if X < 32769 {
		goto t
	}
	Z = 2
	aa = A + int32(uint32(h)>>(uint(Z)%32))*20 + h<<(uint(Z)%32)&12
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE != 0 {
		goto e
	}
	ab = q + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	B = ab
u:
	if B != W {
		q = B
		goto r
	}
q:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = ao
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ao
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	aH = aG & 223
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aH)
m:
	ae = c + l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	af = int32(int64(ae) + int64(int32(20)<<(uint(C)%32)))
	ag = v
v:
	i = ag & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto w
	}
	ah = 2
	aI = *(*int32)(unsafe.Add(a, uint32(af+int32(uint32(i)>>(uint(ah)%32))*20+i<<(uint(ah)%32)&12)))
	D = aI
x:
	if D == 0 {
		f = d
		goto a
	}
	E = l + -20 + D*20
	F = c + E
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if aK != v {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ai == 304 {
		e = E
		goto b
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(ai)
	aq = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aL = Fn2631(m, b+48, b+32)
	a = m.M
	if aL != 0 {
		e = E
		goto b
	}
y:
	ag = i + 1
	goto v
d:
	aC = Fn2527(m, j)
	a = m.M
	p = aC
	goto c
n:
	j = base.F64_convert_i32_s(int32(10) << (uint(o) % 32))
	goto o
z:
	ad = q + 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(ad)
	B = ad
	goto u
e:
	Y = h + 1
	goto s
t:
	ac = A + h>>3*20 + h<<1&14
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if aF == 0 {
		goto z
	}
	goto e
w:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af+i>>3*20+i<<1&14))))
	D = aJ
	goto x
}
func Fn1542(m *base.Module, l0 int32) {
	a := m.M
	var z, b, k, A, l, n, j, f, B, C, D, E, g, F, G, h int32
	var o, p, q, d, r, c, s, H, I, t, J, K int32
	var u, e, v, w, L, N, i, x, O int64
	var P, y float64
	z = m.G0
	b = z - 144
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	k = b + 112
	A = 16
	l = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[13]))))
	j = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if uint32(B) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = f + n
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	D = 7
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(f)>>4)))) = uint8(D)
	g = f
c:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(g)
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	h = G + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	o = g + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto d
	}
	q = p
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = base.I32_trunc_sat_f64_u(P)
	c = d + r
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 144680345676153346
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 33686018
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	H = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = e
	I = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(I)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if t != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = -536561674311328
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = -536561674311344
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = -536561674311360
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = -536561674311376
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = -536561674311384
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = -536561674311616
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = -536561674311400
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = -536561674311408
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = -536561674311432
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = -536561674311448
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = -536561674311464
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = -536561674311472
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = -536561674311480
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = -536561674311496
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = -536561674311512
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = -536561674311520
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = 4507585357021200
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = 4697258328357601280
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn1490(m, b+80, b+48, 1049416, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	y = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	Fn1182(m, b+80, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 144
	return
b:
	E = Fn2540(m, n, 7)
	a = m.M
	g = E
	goto c
d:
	q = o
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto g
a:
	return
}
func Fn1546(m *base.Module, l0 int32, l1 int32) {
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
	ag = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn1155(m, b+224, b+160, b+144)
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
	Fn1727(m, b+208, b+128, b+112)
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
	Fn1173(m, b+208, b+96, b+80, 1083501751)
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
	h = Fn2609(m, L, 6)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	Fn2615(m, h, L, c+48)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	Fn2615(m, h, K, c+32)
	a = m.M
	C = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	Fn2615(m, h, 2, c+J)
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
	Fn2615(m, h, 3, c)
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
	Fn2538(m, 42, 4176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2538(m, 42, 4072)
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
	Fn1492(m, b+208, b+32, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aX))
	goto g
b:
	return
m:
	if base.I32_trunc_sat_f64_u(t) == 58872 {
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
	if base.I32_trunc_sat_f64_u(t) == 58976 {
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
	if base.I32_trunc_sat_f64_u(t) == 58960 {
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
	aO = Fn2527(m, f)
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
	i = Fn2609(m, s, 6)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aD
	Fn2615(m, i, s, d+P)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	Fn2615(m, i, 1, d+32)
	a = m.M
	F = 2
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	Fn2615(m, i, 2, d+16)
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
	Fn2615(m, i, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(i)
	m.G0 = d + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto g
F:
	if base.I32_trunc_sat_f64_u(u) == 58872 {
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
	if base.I32_trunc_sat_f64_u(u) == 58976 {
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
	if base.I32_trunc_sat_f64_u(u) == 58960 {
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
	aS = Fn2527(m, g)
	a = m.M
	goto I
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = Y + 1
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
	*(*int32)(unsafe.Add(a, _consts[61])) = 1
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
	ah = Fn1549(m, b, B+C)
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
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == ao {
		f = e
		goto a
	}
	P = int32(uint32(d) >> 4)
	if uint32(d) < uint32(O) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = int32(uint32(d) >> 5)
	R = ap + Q&134217472 + Q&224
	aN = *(*int64)(unsafe.Add(a, uint32(R)))
	aO = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aO^-1) == 0 {
		goto s
	}
r:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
s:
	as = *(*int32)(unsafe.Add(a, _consts[16]))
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
	au = *(*int32)(unsafe.Add(a, _consts[65]))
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
	z = Fn1185(m, y, b+48, l2, q)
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
		af = Fn1549(m, b+32, A)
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
	Fn1538(m, b+64, b+16)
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
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>4)))) = uint8(at)
	goto c
u:
	if d&8191 != 0 {
		goto c
	}
	goto g
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if aQ != 0 {
		goto D
	}
	Fn2542(m)
	a = m.M
	goto i
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	Fn1023(m, b+32, b+16)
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
	Fn1023(m, b+32, b)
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
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[13]))))
	C = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	if uint32(a0) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))) = r + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	aZ = Fn2512(m, aY, 33561962, f)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = f + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))) = q + Y
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aq)
	a = m.M
af:
	if uint32(n) < 8193 {
		goto ag
	}
	aS = Fn2562(m, n, X)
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
	aT = Fn2560(m, A)
	a = m.M
	if aT == 0 {
		goto S
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[13]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a4 != 0 {
		goto ah
	}
	Fn2542(m)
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
	bd = Fn2512(m, bc, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = s + ad
	a9 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, az)
	a = m.M
aw:
	if uint32(o) < 8193 {
		goto ax
	}
	a6 = Fn2562(m, o, ac)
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
	a7 = Fn2560(m, D)
	a = m.M
	if a7 == 0 {
		goto aj
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[13]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	if uint32(a8) <= uint32(s) {
		o = ad
		goto k
	}
	goto ak
O:
	ai = e
	goto P
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	if aU != 0 {
		goto G
	}
	Fn2542(m)
	a = m.M
	goto g
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn1023(m, b+32, b+16)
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
	Fn1023(m, b+32, b)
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
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[13]))))
	C = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	if uint32(a4) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))) = r + af
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	a3 = Fn2512(m, a2, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))) = q + ac
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, au)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	aW = Fn2562(m, k, ab)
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
	aX = Fn2560(m, A)
	a = m.M
	if aX == 0 {
		goto aa
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[13]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a8 != 0 {
		goto ap
	}
	Fn2542(m)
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
	bh = Fn2512(m, bg, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = s + ah
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, aD)
	a = m.M
aE:
	if uint32(l) < 8193 {
		goto aF
	}
	ba = Fn2562(m, l, ag)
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
	bb = Fn2560(m, D)
	a = m.M
	if bb == 0 {
		goto ar
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[13]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	if uint32(bc) <= uint32(s) {
		l = ah
		goto j
	}
	goto as
W:
	am = f
	goto X
}
func Fn1618(m *base.Module, l0 int32, l1 int32) {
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
	aI = Fn2540(m, U, 72)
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
	Fn2615(m, x, t, b)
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
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq == aS {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(bw)
	if uint32(d) < uint32(aq) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = int32(uint32(d) >> 5)
	as = aT + ar&134217472 + ar&224
	bx = *(*int64)(unsafe.Add(a, uint32(as)))
	by = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(by^-1) == 0 {
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(d)>>9)))) = uint8(aV)
J:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(d)>>4)))))
	if at == u&255 {
		goto a
	}
	if at == 246 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	if ax == a8 {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	az = int32(uint32(c) >> 5)
	aA = a9 + az&134217472 + az&224
	bz = *(*int64)(unsafe.Add(a, uint32(aA)))
	bA = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bA^-1) == 0 {
		goto Q
	}
P:
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	bd = 72
	be = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Fn2608(m, base.I64_extend_i32_u(l))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+23)>>3))+uint32(_consts[52]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[13]))))
	y = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	if !(uint32(aJ) <= uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = o + W
		aK = *(*int32)(unsafe.Add(a, _consts[16]))
		aL = 72
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(o)>>4)))) = uint8(aL)
		f = o
		goto c
	}
	aM = Fn2540(m, W, 72)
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
	Fn1160(m, b+80, b+48, b+32, b+16)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(d)>>4)))) = uint8(u)
	goto a
L:
	if d&8191 != 0 {
		goto a
	}
	goto g
K:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(c)>>4)))) = uint8(bd)
	goto b
S:
	if c&8191 != 0 {
		goto b
	}
	goto h
R:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn1657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, aR, aS, V, w, aT, aU, W, X, x, Y, y, Z, aa, l, ab int64
	var ac, ad, aV, aW, aX, ae, z, aY, aZ, af, ag, A, ah, B, ai, aj int64
	var n, ak, al, am, a0, e, an, ao, a1, a2, a3, a4, a5, ap, aq int64
	var a6, b, f, o, c, ar, as, at, a7, g, j, a8, a9, ba, C, bb int32
	var au, D, p, bc, bd, av, be, bf, bg, bh, aw, ax, E, q, bi, bj int32
	var bk, ay, bl, h, k, bm, bn, bo, F, bp, az, G, r, bq, br, aA int32
	var bs, bt, bu, bv, d, H, aB, aC, s, I, J, bw, bx, by, aD, bz int32
	var aE, K, aF, aG, aH, L, N, aI, t, u, v, bA, aJ, bB, aK, bC int32
	var bD, O, P, aL, Q, R, aM, bE, aN int32
	var bF, aO, i, aP, S, aQ, T float64
	_, _, _, _, _, _ = a9, be, bh, bn, bs, bv
	U = 0
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = f + base.I32_trunc_sat_f64_u(bF)
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = c << 1
	as = ar + 6
	if uint32(as) < 8193 {
		goto i
	}
	at = 67
	a7 = m.G0
	g = a7 - 32
	m.G0 = g
	j = as
e:
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a8 != 0 {
		goto j
	}
	Fn2542(m)
	a = m.M
	goto e
a:
	H = 0
	aB = f + d
	if H < c {
		goto k
	}
	aC = H
l:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if c < 1 {
		goto b
	}
	s = H
	I = aB + 4
	aO = float64(1)
	J = f
m:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bw) <= uint32(s) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bx) <= uint32(s) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(J+by)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	if base.I32_wrap_i64(ao) != 1 {
		goto o
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
p:
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
r:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(K)
	if K&65280 != 0 {
		goto s
	}
	T = aO
t:
	aF = s + 1
	if c != aF {
		s = aF
		I = I + 2
		aO = T
		J = J + 8
		goto m
	}
	aG = base.F64_eq(T, float64(0))
	if aG == 0 {
		goto u
	}
	if aG != 0 {
		goto v
	}
	ap = 195
w:
	aq = ap
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+13)>>3))+uint32(_consts[52]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[13]))))
	E = aw * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	if uint32(bi) <= uint32(q) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = q + ax
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	bk = 67
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(q)>>4)))) = uint8(bk)
	d = q
	goto a
z:
	d = av
	goto a
A:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	aV = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(aV) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	bh = Fn2512(m, bg, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = g + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14]))) = p + au
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(p)>>4)))) = uint8(at)
	av = p
	goto f
j:
	a9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[56]))
	aS = *(*int64)(unsafe.Add(a, _consts[57]))
	V = aR + aS
	w = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	aT = *(*int64)(unsafe.Add(a, _consts[59]))
	if aT < 51 {
		y = w
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, _consts[60]))
	W = aU << 1
	X = 134217728
	if W < X {
		goto D
	}
	x = X
E:
	if w < x {
		goto F
	}
	Y = w
G:
	y = Y
C:
	Z = 134217728
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aa) < uint64(Z) {
		goto H
	}
	l = 0
I:
	ab = 1048576
	if uint64(ab) < uint64(l) {
		goto J
	}
	ac = ab
K:
	if uint64(l) < uint64(y) {
		goto L
	}
	ad = y
M:
	if V < ad {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn2561(m, V)
	a = m.M
N:
	if uint32(j) < 8193 {
		goto O
	}
	ba = Fn2562(m, j, at)
	a = m.M
	av = ba
	goto f
D:
	x = W
	goto E
F:
	Y = x
	goto G
H:
	l = int64(uint64(Z-aa) >> 2)
	goto I
J:
	ac = l
	goto K
L:
	ad = ac
	goto M
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[52]))))
	bb = Fn2560(m, C)
	a = m.M
	if bb == 0 {
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[13]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	if uint32(bc) <= uint32(p) {
		j = au
		goto e
	}
	goto B
y:
	ay = 67
	bl = m.G0
	h = bl - 32
	m.G0 = h
	k = ax
g:
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	if bm != 0 {
		goto P
	}
	Fn2542(m)
	a = m.M
	goto g
Q:
	d = aA
	goto a
R:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	a0 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a0) >> 20)
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	bv = Fn2512(m, bu, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = h + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))) = r + az
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(r)>>4)))) = uint8(ay)
	aA = r
	goto h
P:
	bn = 0
	aW = *(*int64)(unsafe.Add(a, _consts[56]))
	aX = *(*int64)(unsafe.Add(a, _consts[57]))
	ae = aW + aX
	z = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	aY = *(*int64)(unsafe.Add(a, _consts[59]))
	if aY < 51 {
		B = z
		goto T
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[60]))
	af = aZ << 1
	ag = 134217728
	if af < ag {
		goto U
	}
	A = ag
V:
	if z < A {
		goto W
	}
	ah = z
X:
	B = ah
T:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aj) < uint64(ai) {
		goto Y
	}
	n = 0
Z:
	ak = 1048576
	if uint64(ak) < uint64(n) {
		goto aa
	}
	al = ak
ab:
	if uint64(n) < uint64(B) {
		goto ac
	}
	am = B
ad:
	if ae < am {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn2561(m, ae)
	a = m.M
ae:
	if uint32(k) < 8193 {
		goto af
	}
	bo = Fn2562(m, k, ay)
	a = m.M
	aA = bo
	goto h
U:
	A = af
	goto V
W:
	ah = A
	goto X
Y:
	n = int64(uint64(ai-aj) >> 2)
	goto Z
aa:
	al = n
	goto ab
ac:
	am = al
	goto ad
af:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[52]))))
	bp = Fn2560(m, F)
	a = m.M
	if bp == 0 {
		goto R
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[13]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	if uint32(bq) <= uint32(r) {
		k = az
		goto g
	}
	goto S
k:
	aC = c
	goto l
b:
	aq = 195
	goto x
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	goto d
n:
	if e&4398046511104 != 0 {
		aD = b + 16
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn1023(m, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		goto p
	}
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aE = 0
		goto ag
	}
	aP = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aP)), i)
	if base.F64_lt(S, float64(0)) != 0 {
		goto ah
	}
	aQ = S
ai:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
ag:
	K = aE
	goto r
ah:
	aQ = base.F64_add(S, aP)
	goto ai
s:
	T = float64(0)
	goto t
u:
	aH = c & 3
	if uint32(c) < 4 {
		P = 0
		goto aj
	}
	L = f
	N = f
	aI = 0
ak:
	t = N + d
	u = 4
	v = L + d
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+u))))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(bA)
	aJ = 6
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(bB)
	aK = 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v+aK))))
	*(*uint8)(unsafe.Add(a, uint32(t+aJ))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(bD)
	O = aI + u
	if c&2147483644 != O {
		L = L + aK
		N = N + u
		aI = O
		goto ak
	}
	if aH == 0 {
		goto b
	}
	P = O
aj:
	aL = 4
	Q = d + P + f + aL
	R = d + P<<1 + f + aL
	aM = aH
al:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bE)
	aN = aM + -1
	if aN != 0 {
		Q = Q + 1
		R = R + 2
		aM = aN
		goto al
	}
	goto b
v:
	ap = 67
	goto w
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn937(m, b+368)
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
	Fn2649(m, b+352, b+128, 119824, 1483496)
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
	Fn1715(m, b+288, b+112, b+96, b+80)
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
	Fn1106(m, l0, b+272, b+256, b+240)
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
	Fn1259(m, l0, b+224, b+208, b+192)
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
	Fn1140(m, l0, b+176, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn2512(m, y, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1846 <= uint32(k) {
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
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[92])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn937(m, b+368)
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
	Fn2649(m, b+352, b+128, 119848, 1483640)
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
	Fn1715(m, b+288, b+112, b+96, b+80)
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
	Fn1595(m, l0, b+272, b+256, b+240)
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
	Fn1266(m, l0, b+224, b+208, b+192)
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
	Fn1143(m, l0, b+176, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn2512(m, y, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1846 <= uint32(k) {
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
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[92])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, f, g, u int32
	var v, w, d, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad int64
	var ae float64
	_ = y
	h = m.G0
	b = h - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+304)) < 131073 {
		goto c
	}
	Fn937(m, b+304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 19:
		goto g
	case 20:
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn2649(m, b+288, b+128, 119880, 1483856)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1715(m, b+272, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
b:
	m.G0 = b + 2400
	return
a:
	return
j:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	y = Fn2512(m, x, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn1473(m, l0, b+256, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn1476(m, l0, b+224, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn1427(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn1468(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = base.I32_trunc_sat_f64_u(ae)
	g = *(*int32)(unsafe.Add(a, uint32(t+f)))
	if 1846 <= uint32(g) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[92])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn937(m, b+368)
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
	Fn2649(m, b+352, b+128, 119952, 1484216)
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
	Fn1715(m, b+288, b+112, b+96, b+80)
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
	Fn1105(m, l0, b+272, b+256, b+240)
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
	Fn1258(m, l0, b+224, b+208, b+192)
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
	Fn1139(m, l0, b+176, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn2512(m, y, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1846 <= uint32(k) {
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
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[92])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn937(m, b+336)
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
	Fn2649(m, b+320, b+144, 119848, 1484432)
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
	Fn1722(m, b+304, b+128, b+112, b+96, b+80)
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
	Fn1595(m, l0, b+288, b+272, b+256)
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
	Fn1266(m, l0, b+240, b+224, b+208)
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
	Fn1143(m, l0, b+192, b+176, b+160)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	w = Fn2512(m, v, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = base.I32_trunc_sat_f64_u(aj)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1846 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[92])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+304, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var g, y, z, A int32
	var h, d, B, C, e, D, E, F, G, H, I, J, K, c, L, N int64
	var O, P, f, Q, R int64
	var S float64
	_ = z
	l = m.G0
	b = l - 2512
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+400)) < 131073 {
		goto c
	}
	Fn937(m, b+400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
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
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn2649(m, b+384, b+112, 119848, 1484576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if s == 6 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1726(m, b+272, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
b:
	m.G0 = b + 2512
	return
a:
	return
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn1595(m, l0, b+256, b+240, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn1266(m, l0, b+208, b+192, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Fn1143(m, l0, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	g = x - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561786
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn2512(m, y, 33561804, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = base.I32_trunc_sat_f64_u(S)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1846 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[92])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(j), b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn1753(m, l0, 486, b+128, 0, b+112, b+96, l4+3, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
r:
	Fn2538(m, 42, 0)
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561786
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	X = Fn2512(m, W, 33561804, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = S + base.I32_trunc_sat_f64_u(an)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1846 <= uint32(g) {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))))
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
	Fn1754(m, l0, x&39, g, b+32, w, b+16, b, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	Fn2538(m, 42, 0)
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
	o = Fn2518(m, L, 4)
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
	r = Fn2518(m, O, 4)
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
	Fn1753(m, l0, g, b+80, w, b+64, b+48, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2482(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = h + 1
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	if h < X {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	Y = 0
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	r = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = i
	D = i
l:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
	E = Fn933(m, aa, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = E
	if E != 0 {
		goto g
	}
	Fn1337(m)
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
	Fn2541(m, 33561659)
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
	ab = *(*int32)(unsafe.Add(a, _consts[31]))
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
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[93])) = al
	aL = *(*int64)(unsafe.Add(a, _consts[94]))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[94])) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aL
	aN = *(*int64)(unsafe.Add(a, _consts[95]))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[95])) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	am = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[96])) = am
	k = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == ak {
		goto c
	}
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if N == an {
		goto c
	}
	if uint32(k) < uint32(N) {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	O = int32(uint32(k) >> 5)
	P = ao + O&134217472 + O&224
	aP = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aQ^-1) == 0 {
		goto c
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aT = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn1073(m, b+128, b+104, b+88)
	a = m.M
	goto b
x:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d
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
	Fn1250(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	goto b
a:
	ah = Fn2659(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J == ad {
		goto a
	}
	if uint32(j) < uint32(J) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	K = int32(uint32(j) >> 5)
	L = ae + K&134217472 + K&224
	aB = *(*int64)(unsafe.Add(a, uint32(L)))
	aC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(aC^-1) == 0 {
		goto a
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2654(m, b+24, c, b+8)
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
	Fn21(m, t, R)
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
func Fn2546(m *base.Module, l0 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	if C == B {
		o = B
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	g = int32(uint32(al) >> 6)
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 33778752
	q = 0 - g<<6
k:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto l
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = C + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = (p + -1) & p
	F = base.I32_wrap_i64(base.I64_ctz(p)) - q
	*(*int32)(unsafe.Add(a, _consts[100])) = F + 1
	return F
a:
	return o
j:
	if 16 < uint32(l0) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))))
	if I == 0 {
		goto c
	}
	J = I + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(l0<<5+J&255<<2)+uint32(_consts[102])))
	o = ao
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = H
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
	K = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(K) < uint32(l0) {
		o = ap
		goto a
	}
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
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
	as = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[104])))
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
	au = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[104])))
	if au == 0 {
		goto u
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[104])))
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
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	aj = -2
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[104]))) = aw & base.I64_rotl(aj, base.I64_extend_i32_u(f))
	af = f + 1
	ag = int32(uint32(af)>>(uint(ac)%32)) & ad
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[104]))) = ax & base.I64_rotl(aj, base.I64_extend_i32_u(af))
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
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[104]))) = ay & base.I64_rotl(int64(-2), base.I64_extend_i32_u(A))
A:
	*(*int32)(unsafe.Add(a, _consts[99])) = K - l0
y:
	*(*int32)(unsafe.Add(a, _consts[103])) = n + l0
	return n
m:
	N = r
	goto n
o:
	e = N
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[104])))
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
func Fn2602(m *base.Module) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	if ag < 1 {
		goto h
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, _consts[106]))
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
	an = *(*int32)(unsafe.Add(a, _consts[107]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O) < uint32(ap) {
		P = N
		goto r
	}
d:
	aq = Fn2577(m, q, L)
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
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(T) < uint32(ar) {
		U = S
		goto v
	}
f:
	as = Fn2577(m, r, R)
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
	aA = *(*int32)(unsafe.Add(a, _consts[105]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	l = ak + int32(uint32(c)>>5)&67108832
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if aB&p == 0 {
		d = f
		g = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[107]))
	if am == al {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aC&p == 0 {
		d = f
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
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
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	au = *(*int32)(unsafe.Add(a, _consts[111]))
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
	*(*int32)(unsafe.Add(a, _consts[111])) = z
	av = 0
	A = Fn933(m, X, z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[109])) = A
	if A == av {
		goto x
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	az = *(*int32)(unsafe.Add(a, _consts[106]))
	Y = ax
	Z = az
	aa = A
	B = ay
C:
	*(*int32)(unsafe.Add(a, _consts[110])) = B + 1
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
func Fn2637(m *base.Module, l0 int32, l1 float64, l2 int32) {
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
	Fn2636(m, l0, l1)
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
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[112]))))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b3 != 0 {
		goto L
	}
	Fn2542(m)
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[112]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[113]))))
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
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[13]))))
	ad = aU * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if uint32(cd) <= uint32(I) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14]))) = I + aV
	ce = *(*int32)(unsafe.Add(a, _consts[16]))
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
	cc = Fn2512(m, cb, 33561962, j)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14]))) = H + aS
	b8 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, bD)
	a = m.M
aP:
	if uint32(q) < 8193 {
		goto aQ
	}
	b5 = Fn2562(m, q, aR)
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
	b6 = Fn2560(m, ab)
	a = m.M
	if b6 == 0 {
		goto aC
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[13]))))
	ac = ab * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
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
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	if ch != 0 {
		goto aR
	}
	Fn2542(m)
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
	cq = Fn2512(m, cp, 33561962, k)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = k + 32
	goto aS
u:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14]))) = J + aX
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2561(m, bM)
	a = m.M
a5:
	if uint32(r) < 8193 {
		goto a6
	}
	cj = Fn2562(m, r, aW)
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
	ck = Fn2560(m, ae)
	a = m.M
	if ck == 0 {
		goto aT
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[13]))))
	af = ae * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	if uint32(cl) <= uint32(J) {
		r = aX
		goto s
	}
	goto u
	goto u
}
func Fn2638(m *base.Module, l0 int32, l1 int32) float64 {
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
	v = Fn931(m, e+17, 4)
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
	*(*int32)(unsafe.Add(a, _consts[114])) = 48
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
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ay)&65535)%64))+-4))) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115]))) = s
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
	Fn1692(m, au, 0)
	a = m.M
	av = 1
	Fn1695(m, c, au, av, av)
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
	a5 = Fn2701(m, a3, a2)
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
	aS = 33561415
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
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[117]))))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))<<(uint(aA)%32)+-4))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118]))) = s
	goto i
}
func Fn2677(m *base.Module, l0 float64) float64 {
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
			Q = Fn2678(m, l0, f)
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
func Fn2684(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
		j = 33775728
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 33775736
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
	Fn2690(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn2689(m, b, T, U, T, U)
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
	aC = 33775728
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
	h = 33775736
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
	aK = 33775728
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
	i = 33775736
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
	j = 33775744
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 33775752
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 33775752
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
	j = 33775744
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 33775736
	goto Q
N:
	aw = 33775736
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
	Fn2690(m, b+80, l3, d, 0, 4645181540655955968)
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
	Fn2690(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn2690(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn2690(m, b+112, l1, l2, ab, ab)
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
	h = 33775744
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 33775752
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 33775752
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
	h = 33775744
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 33775736
	goto ag
ad:
	aI = 33775736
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
	i = 33775744
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 33775752
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 33775752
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
	i = 33775744
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 33775736
	goto ar
ao:
	aQ = 33775736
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
	Fn2690(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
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
	Fn2690(m, b+48, l1, l2, ao, ao)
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
