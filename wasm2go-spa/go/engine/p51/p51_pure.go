package p51

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p50"
	"math"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, d, z, A, B, k, l, C, D, E, f, g, h int32
	var F, n, G, c, o, i, p, q, r, s, H float64
	var t, I, J, K, L, N, u, O, P, v, e, w, Q, j, R, S int64
	var T, U, V, W, X, Y, Z, aa int64
	x = m.G0
	b = x - 272
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = y + l1
	F = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2612(m, b+144, b+128, 72256, 1301336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn1693(m, b+192, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	n = *(*float64)(unsafe.Add(a, uint32(d)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = n
	if u == 1 {
		c = n
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn1001(m, b+240, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = G
e:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	if l&6 != 0 {
		q = float64(1)
		goto h
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn91(m, b+208, l1, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = float64(0)
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	if 1 < uint64(j+-1) {
		goto i
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto d
	}
	if g&2147483519 == 67 {
		goto d
	}
	H = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		h = f
		goto k
	}
d:
	h = b
k:
	X = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
l:
	m.G0 = b + 272
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto m
	}
	o = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto n
	}
	p = i
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
m:
	l = k
	goto g
n:
	p = base.F64_add(i, o)
	goto o
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	goto c
i:
	if j == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	D = Fn2487(m, b+32)
	a = m.M
	if D != 0 {
		goto c
	}
	goto b
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto l
}
func Fn52(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, e, y float64
	var z, A, f, g, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, h int64
	i = m.G0
	b = i - 256
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn2612(m, b+160, b+144, 69528, 1405952)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(d) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	w = *(*float64)(unsafe.Add(a, uint32(c)+360))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = w
	if g != 1 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
c:
	x = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(n)
	e = base.F64_add(x, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = e
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	y = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = y
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	Fn2612(m, b+208, b+112, 69792, 1395656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn1685(m, b+192, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d&255 == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1531(m, b+192, b+48, 69792, b+32, 1395728, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn1531(m, b+240, b+16, 69528, b, 1406024, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 256
		return
	}
a:
	return
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn989(m, b+224, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
e:
	Fn2501(m, 42, 67560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 67560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, t, u, v, g, w, x, y, z, A, B, h, f, C, D int64
	var E, F, G, H, I int64
	var J, b, i, K, L, j, N, O, P, Q, R int32
	var S, e, k, l, d, n, T, o, p, q, r float64
	c = 0
	J = m.G0
	b = J - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	i = Fn2593(m, b+112, 97392, 3)
	a = m.M
	if i != 0 {
		goto e
	}
	e = base.F64_convert_i32_u(i)
f:
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 1 {
		d = e
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn2612(m, b+160, b+80, 88248, 1377368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	j = 0
	N = Fn2593(m, b+64, j, j)
	a = m.M
	if N != 0 {
		goto g
	}
	l = float64(1)
h:
	d = l
c:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn2612(m, l0, b+48, 88168, 1377440)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(h == 0) == 0 {
		goto j
	}
	o = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
i:
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	if 1 < uint64(f+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
b:
	m.G0 = b + 176
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn2612(m, b+128, b+96, 88248, 1377296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.B2i32(g == 0) == 0 {
		goto m
	}
	d = float64(0)
	goto c
a:
	return
m:
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = base.F64_convert_i32_u(base.B2i32(g != 7) | base.B2i32(base.I32_trunc_sat_f64_u(S) != 0))
	goto f
g:
	l = float64(0)
	goto h
j:
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.F64_convert_i32_u(base.B2i32(h == 7) & base.B2i32(base.I32_trunc_sat_f64_u(T) == 0))
	goto k
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn2612(m, b+144, b+16, 98264, 1377512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	R = Fn2593(m, b, 69920, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if R != 0 {
		goto n
	}
	r = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	goto b
l:
	if f == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	P = Fn2487(m, b+32)
	a = m.M
	if P == 0 {
		goto b
	}
	goto d
n:
	r = float64(0)
	goto o
}
func Fn84(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, B, g, C, D, E, F, G, H, I, J, h, i, K, L int64
	var N, O, P, Q, R, S, j, T, U, k int64
	var V, b, W, c, X, Y, Z, aa, l, ab, n, o, ac, ad, ae, af int32
	var p, ag, q, r, ah, ai, aj, ak, al, s, am, t, u, an, ao, ap int32
	var aq, ar, as, at, au, v, av, w, x, aw, ax int32
	var ay, y, z, az, aA, aB, e, A float64
	f = 0
	V = m.G0
	b = V - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	c = W + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if d != 7 {
		goto h
	}
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	if X != 1 {
		goto d
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if base.F64_ne(az, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn2612(m, b+96, b+80, 4488, 1137968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	aA = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = g
	e = aA
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = e
	if base.I32_wrap_i64(i) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto j
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn2612(m, b+144, b+48, 87824, 1139048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn69(m, b+96, l1, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn2612(m, b+96, b, 4488, 1139120)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	A = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = A
	if base.I32_wrap_i64(j) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = 0
	au = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == au {
		goto b
	}
	if uint32(l1) < uint32(v) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = av + w&134217472 + w&224
	T = *(*int64)(unsafe.Add(a, uint32(x)))
	U = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(U^-1) == 0 {
		goto b
	}
k:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l1)>>9)))) = uint8(ax)
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 160
	return
d:
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2144)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(c)+2136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	aa = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if l == aa {
		goto e
	}
	if uint32(l1) < uint32(l) {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	n = int32(uint32(l1) >> 5)
	o = ab + n&134217472 + n&224
	C = *(*int64)(unsafe.Add(a, uint32(o)))
	D = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(D^-1) == 0 {
		goto e
	}
l:
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l1)>>9)))) = uint8(ad)
e:
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2160)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(c)+2152)) = 0
	af = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p == af {
		goto f
	}
	if uint32(l1) < uint32(p) {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	q = int32(uint32(l1) >> 5)
	r = ag + q&134217472 + q&224
	E = *(*int64)(unsafe.Add(a, uint32(r)))
	F = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(F^-1) == 0 {
		goto f
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(l1)>>9)))) = uint8(ai)
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn233(m, b+112, l1, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2496)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+2488)) = 0
	al = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if s == al {
		goto g
	}
	if uint32(l1) < uint32(s) {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	t = int32(uint32(l1) >> 5)
	u = am + t&134217472 + t&224
	I = *(*int64)(unsafe.Add(a, uint32(u)))
	J = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(J^-1) == 0 {
		goto g
	}
n:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(l1)>>9)))) = uint8(ao)
g:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(c)+2472)) = 0
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	i = h
	e = aB
	goto i
a:
	return
}
func Fn88(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, t, u, v, w, x, y, z, e, j, A, f, k, B, g int64
	var l, C, h, n, D int64
	var E, b, F, c, G, H, I, J, o, K, p, q, L, N, O, P int32
	var Q, R int32
	var S, r, s, T, U, V, W float64
	d = 0
	E = m.G0
	b = E - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	c = F + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	if i == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	s = S
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn2612(m, b+256, b+160, 90792, 1143872)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn1693(m, b+240, b+144, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = 0
	J = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	if o == J {
		goto b
	}
	if uint32(l1) < uint32(o) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	p = int32(uint32(l1) >> 5)
	q = K + p&134217472 + p&224
	y = *(*int64)(unsafe.Add(a, uint32(q)))
	z = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(z^-1) == 0 {
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
b:
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn1693(m, b+240, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = U
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn1693(m, b+240, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn1693(m, b+240, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn1693(m, l0, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 304
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
	s = r
	goto d
a:
	return
}
func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, q, r, s, t, g, h, u, v, w, x, y, z, i int64
	var j, k, l, A, B, n, C, D, E, F, o int64
	var G, b, H, c, I, J, K, L, N, O, P, Q, R int32
	var p, S, T, U, V, W, X float64
	d = 0
	G = m.G0
	b = G - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	c = H + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+360))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	if e != f {
		goto e
	}
	if base.F64_lt(p, float64(0)) == 0 {
		goto b
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 288
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = T
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn1683(m, b+224, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn1531(m, b+272, b+80, 69792, b+64, 1138544, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = V
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn1685(m, b+272, b+48, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+360))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	if n != 1 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
d:
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_add(X, float64(-1))
	goto c
e:
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	I = Fn2606(m, b+144, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 1 {
		goto c
	}
	goto b
a:
	return
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn989(m, b+160, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, p, q, f, r, s, t, u, v, w, x, d, y, z, A, B int64
	var C, D, g, E, F, G, H, h int64
	var I, b, J, K, i, L, N, O, P, Q, R int32
	var j, S, k, l, n, o, e float64
	c = 0
	I = m.G0
	b = I - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn2612(m, b+256, b+144, 88056, 1401992)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto d
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	i = K + l1
e:
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	S = *(*float64)(unsafe.Add(a, uint32(i)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn2612(m, b+240, b+128, 67600, 1402064)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn2612(m, b+224, b+112, 69528, 1402136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn2612(m, b+208, b+96, 88464, 1402208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1689(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(g+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
	e = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 272
	return
a:
	return
d:
	e = float64(0)
	goto c
b:
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2612(m, b+160, b, 4208, 1402280)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l2))) = o
	if base.I32_wrap_i64(h) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto e
	}
	goto d
g:
	n = float64(1)
	if g == 0 {
		e = n
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Q = Fn2487(m, b+16)
	a = m.M
	if Q == 0 {
		e = n
		goto c
	}
	goto b
	goto b
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, k, d, f, g, l, n, o, p, q, r, s, t, u, v, e int64
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, h int64
	var K, b, L, N, i, O, P, j, Q, R, S, T int32
	var U, V, W float64
	c = 0
	K = m.G0
	b = K - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L != 7 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	i = N + l1
	V = *(*float64)(unsafe.Add(a, uint32(i)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn2440(m, b+336, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	if k != 0 {
		goto d
	}
	Fn2501(m, 42, 67560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	j = P + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	W = *(*float64)(unsafe.Add(a, uint32(j)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = W
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn2612(m, b+304, b+224, 87840, 1404152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	Fn2440(m, b+336, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto c
	}
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1531(m, b+240, b+16, 87840, b, 1404224, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 352
	return
}
func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, h, i, J, K, L, N, O, P, Q, R, j int64
	var S, b, T, U, V, k, W, X, Y, Z, l, aa, n, o, g, d int32
	var ab, ac, ad, ae, e, af, ag, f, p, q, r, ah, ai int32
	var aj, s float64
	c = 0
	S = m.G0
	b = S - 288
	m.G0 = b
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
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	Fn159(m, b+272, l1, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn2612(m, b+256, b+128, 4208, 1301552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if V == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
b:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2612(m, b+240, b+80, 4208, 1301768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn2612(m, b+160, b+64, 88816, 1301840)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	l = b + 192
	aa = 2
	n = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[21]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if uint32(ab) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = d + o
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(d)>>4)))) = uint8(ad)
	e = d
e:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(e)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	f = ag + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	p = e + 16
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto f
	}
	r = q
g:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	Fn693(m, b+176, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn694(m, b+160, l1, b+48, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 288
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = base.I32_trunc_sat_f64_u(aj)
	if k != 0 {
		goto h
	}
	s = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if k != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn2612(m, b+224, b+112, 87824, 1301624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn2612(m, b+208, b+96, 87936, 1301696)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	goto b
h:
	s = float64(0)
	goto i
d:
	ae = Fn2503(m, o, 7)
	a = m.M
	e = ae
	goto e
f:
	r = p
	goto g
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, x, j, y, z, A, B, k, C, d, l, n, D, o, E int64
	var F int64
	var G, b, H, I, c, J, p, K, q, r, L, N, h, O, P, f int32
	var Q, R, S, T, U, s, V, t, u, W, X int32
	var Y, i, v, Z, e, aa, ab float64
	_ = Q
	g = 0
	G = m.G0
	b = G - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn2612(m, b+96, b+48, 4488, 1373984)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = Y
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p == J {
		goto b
	}
	if uint32(l1) < uint32(p) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	q = int32(uint32(l1) >> 5)
	r = K + q&134217472 + q&224
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	z = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(z^-1) == 0 {
		goto b
	}
i:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto j
	}
	v = float64(0)
	if base.F64_gt(i, v)|base.F64_lt(i, v) == 1 {
		goto g
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 112
	return
e:
	return
f:
	aa = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = aa
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn2612(m, b+96, b, 4488, 1374128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+96))
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = ab
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto b
	}
	U = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if s == U {
		goto h
	}
	if uint32(l1) < uint32(s) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	t = int32(uint32(l1) >> 5)
	u = V + t&134217472 + t&224
	E = *(*int64)(unsafe.Add(a, uint32(u)))
	F = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(F^-1) == 0 {
		goto h
	}
k:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(l1)>>9)))) = uint8(X)
h:
	goto b
g:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn2612(m, b+96, b+16, 87784, 1374056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if d != 1 {
		goto l
	}
	if base.F64_eq(e, float64(5)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(31)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(13)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto c
	}
	goto f
j:
	if h&255 == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	O = Fn2487(m, b+32)
	a = m.M
	if O == 0 {
		goto d
	}
	goto g
a:
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 0
	goto d
c:
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 4607182418800017408
	goto d
l:
	f = base.I32_trunc_sat_f64_u(e)
	Q = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto m
	}
	if f == 5 {
		goto a
	}
m:
	if base.I32_wrap_i64(d) != 1 {
		goto n
	}
	if f == 31 {
		goto a
	}
n:
	if base.I32_wrap_i64(d) != 1 {
		goto o
	}
	if f == 13 {
		goto a
	}
o:
	if base.I32_wrap_i64(d) != 1 {
		goto p
	}
	if f == 27 {
		goto c
	}
p:
	if base.I32_wrap_i64(d) != 1 {
		goto f
	}
	if f != 3 {
		goto f
	}
	goto c
	goto c
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, c, e, H, I, J, K, L, N, O, P, Q, R, g int32
	var S, h, i, T, U, V, W, j, X, k, l, Y, Z, aa, ab, n int32
	var ac, o, p, ad, ae, q, af, ag, ah, r, ai, s, t, aj, ak int32
	var f, u, v, w, x float64
	var al, am, an, ao, y, ap, aq, z, A, B, ar, as, at, au, C, D int64
	var av, aw, ax, ay, az, aA, d, aB, aC, E int64
	F = m.G0
	b = F - 144
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2880)))
	f = *(*float64)(unsafe.Add(a, uint32(c)+2872))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto i
	}
	u = float64(0)
	if base.F64_gt(f, u)|base.F64_lt(f, u) == 1 {
		goto d
	}
b:
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(P)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = D
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(c)+2712)) = D
	R = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == R {
		goto e
	}
	if uint32(l1) < uint32(g) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	h = int32(uint32(l1) >> 5)
	i = S + h&134217472 + h&224
	av = *(*int64)(unsafe.Add(a, uint32(i)))
	aw = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto e
	}
j:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(l1)>>9)))) = uint8(U)
e:
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == W {
		goto f
	}
	if uint32(l1) < uint32(j) {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	k = int32(uint32(l1) >> 5)
	l = X + k&134217472 + k&224
	ax = *(*int64)(unsafe.Add(a, uint32(l)))
	ay = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ay^-1) == 0 {
		goto f
	}
k:
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(l1)>>9)))) = uint8(Z)
f:
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	ab = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if n == ab {
		goto g
	}
	if uint32(l1) < uint32(n) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(l1) >> 5)
	p = ac + o&134217472 + o&224
	az = *(*int64)(unsafe.Add(a, uint32(p)))
	aA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aA^-1) == 0 {
		goto g
	}
l:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
g:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(q)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2952)) = d
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = d
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = d
	ah = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r == ah {
		goto h
	}
	if uint32(l1) < uint32(r) {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	s = int32(uint32(l1) >> 5)
	t = ai + s&134217472 + s&224
	aB = *(*int64)(unsafe.Add(a, uint32(t)))
	aC = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aC^-1) == 0 {
		goto h
	}
m:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
h:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 144
	return
d:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn2612(m, b+128, b+64, 87936, 1138040)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	if base.I32_wrap_i64(y) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto n
	}
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn2612(m, b+112, b+48, 88816, 1138112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	w = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = w
	switch base.I32_wrap_i64(z) {
	case 0:
		goto o
	default:
	case 7:
		goto p
	}
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1531(m, b+112, b+32, 68600, b+16, 1138184, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
r:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn2612(m, b+112, b, 4208, 1138256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l2))) = x
	if base.I32_wrap_i64(C) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
n:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = 0
	goto b
i:
	if e&255 == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	H = Fn2487(m, b+80)
	a = m.M
	if H == 0 {
		goto b
	}
	goto d
a:
	return
p:
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto r
	}
	goto q
o:
	Fn2501(m, 42, 67560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, i, j, n, o, p, q, r, s, t, u, d, v, w, x, y int64
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, b, R, e, S, T, U, V, k, W, X, Y, Z, f, g, h int32
	var aa, ab, ac, l, ad float64
	c = 0
	Q = m.G0
	b = Q - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = R + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2992)))
	aa = *(*float64)(unsafe.Add(a, uint32(e)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	ab = *(*float64)(unsafe.Add(a, uint32(e)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ab
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	Fn1682(m, b+336, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	Fn2612(m, b+320, b+160, 73896, 1282112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn1680(m, b+272, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if V == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		h = f
		goto f
	}
c:
	h = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 352
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = base.I32_trunc_sat_f64_u(ac)
	if k != 0 {
		goto h
	}
	l = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	if k != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn1693(m, b+240, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn2612(m, b+304, b+80, 73896, 1282184)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn1687(m, b+240, b+64, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
h:
	l = float64(0)
	goto i
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, e, v, w, x, y, z, j, k, A, B, C, D, E, l, F int64
	var G, H, I, J int64
	var K, b, L, n, f, N, O, P, Q, R, S, T, o, p, q, U int32
	var V int32
	var d, r, W, g, s, c, t, h, u float64
	i = 0
	K = m.G0
	b = K - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	n = L + l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	e = base.I64_extend_i32_u(f) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	if 1 < uint32((f+-1)&255) {
		goto e
	}
	r = float64(0)
	if base.F64_gt(d, r)|base.F64_lt(d, r) == 1 {
		goto c
	}
	g = d
f:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) == 1 {
		goto d
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 208
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto g
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn1139(m, b+176, b+64, b+48, -1554927784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if C == 1 {
		o = b + 176
		goto h
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1001(m, b+128, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = b + 128
h:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
j:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(q | 134217730)
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn1531(m, b+192, b+16, 32800, b, 1123064, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Q = Fn2487(m, b+96)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn2612(m, b+192, b+80, 87824, 1122992)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	W = *(*float64)(unsafe.Add(a, uint32(b)+192))
	g = base.F64_convert_i32_u(base.B2i32(P == 7) & base.B2i32(base.I32_trunc_sat_f64_u(W) == 0))
	goto f
e:
	if f&255 == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	N = Fn2487(m, b+112)
	a = m.M
	if N == 0 {
		goto k
	}
	goto c
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto l
	}
	t = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto m
	}
	u = h
n:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
l:
	q = p
	goto j
m:
	u = base.F64_add(h, t)
	goto n
}
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, w, x, f, y, z, A, g, B, C, h, d, i, j, D, E int64
	var F, k, l, n, o, p, q, G, H, I, J, K, r int64
	var L, b, N, s, c, O, t, P, Q, R, S, T, U, V int32
	var W, u, v, X, Y float64
	e = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	N = Fn2593(m, b+176, 90224, 15)
	a = m.M
	if N != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + O
	W = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	f = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn1686(m, b+192, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(g+-1) {
		goto e
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+192))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Y
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	p = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn279(m, b+256, T, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 288
	return
a:
	return
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = X
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn279(m, b+256, R, b+112, b+96, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	goto c
e:
	if g == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Q = Fn2487(m, b+128)
	a = m.M
	if Q != 0 {
		goto c
	}
	goto b
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, i, j, G, H, I, J, k, l, n, K, L, N, O, o, P int64
	var Q, R, S, T, U, V, W, X, Y int64
	var Z, b, p, q, aa, ab, r, s, t, ac, ad, d, ae, af, u, ag int32
	var v, w, ah, ai, aj, e, f, g int32
	var x, y, ak, z, A, B, C, D, al, am, E, F, c, an float64
	h = 0
	Z = m.G0
	b = Z - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j != 1 {
		goto i
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(x, y) != 0 {
		goto b
	}
d:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ab + l1
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(r)+88)) = ak
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+96)) = uint8(k)
	z = float64(0)
	if 3 <= uint32(base.I32_wrap_i64(k)) {
		F = z
		goto e
	}
	c = z
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto f
	}
	if f&2147483519 == 67 {
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(an) != 0) != 0 {
		g = e
		goto k
	}
f:
	g = b
k:
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
l:
	m.G0 = b + 112
	return
e:
	af = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if u == af {
		goto g
	}
	if uint32(l1) < uint32(u) {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	v = int32(uint32(l1) >> 5)
	w = ag + v&134217472 + v&224
	P = *(*int64)(unsafe.Add(a, uint32(w)))
	Q = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if P&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Q^-1) == 0 {
		goto g
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(l1)>>9)))) = uint8(ai)
g:
	c = F
	goto a
b:
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if n != 1 {
		goto n
	}
	C = float64(0)
	if l != 1 {
		c = C
		goto a
	}
	if base.F64_eq(A, B) != 0 {
		goto c
	}
	c = C
	goto a
i:
	p = base.I32_wrap_i64(i)
	q = base.I32_wrap_i64(j)
	if q&-129 != 67 {
		goto o
	}
	if p&-129 == 67 {
		goto p
	}
o:
	if q != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(y) {
		goto d
	}
	goto b
p:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	aa = Fn2594(m, b+80, b+64)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto d
c:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ad + l1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if ae != 7 {
		goto h
	}
	al = *(*float64)(unsafe.Add(a, uint32(d)+88))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto h
	}
	c = float64(1)
	goto a
n:
	s = base.I32_wrap_i64(l)
	t = base.I32_wrap_i64(n)
	if t&-129 != 67 {
		goto q
	}
	if s&-129 == 67 {
		goto r
	}
q:
	D = float64(0)
	if t != s {
		c = D
		goto a
	}
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B) {
		c = D
		goto a
	}
	goto c
r:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	ac = Fn2594(m, b+48, b+32)
	a = m.M
	if ac != 0 {
		goto c
	}
	c = float64(0)
	goto a
h:
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = am
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(o)
	E = float64(1)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		c = E
		goto a
	}
	F = E
	goto e
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto l
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, B, C, D, f, o, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U int64
	var V, b, W, p, q, h, X, g, Y, r, Z, s, aa, t, u, ab int32
	var i, j, k int32
	var c, v, l, w, ac, x, ad, ae, y, d, z, n, A, af float64
	e = 0
	V = m.G0
	b = V - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if B == 1 {
		p = l4
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn1001(m, b+208, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = b + 208
c:
	c = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(h)
	if h != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4629700416936869888
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		k = i
		goto i
	}
b:
	k = b
i:
	R = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
j:
	m.G0 = b + 240
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		q = 0
		goto k
	}
	v = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(l, float64(0)) != 0 {
		goto l
	}
	w = l
m:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
k:
	h = q
	goto e
l:
	w = base.F64_add(l, v)
	goto m
f:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	g = X + l1
	ac = *(*float64)(unsafe.Add(a, uint32(g)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn1682(m, b+192, b+96, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(g)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = x
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(r) & 255
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if H == 1 {
		s = b + 192
		goto n
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn1001(m, b+144, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = b + 144
n:
	ad = *(*float64)(unsafe.Add(a, uint32(s)))
	if r&255 == 1 {
		y = x
		goto o
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn1001(m, b+128, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = ae
o:
	d = base.F64_div(ad, y)
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
q:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(31 - u)
	goto g
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto r
	}
	z = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto s
	}
	A = n
t:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
r:
	u = t
	goto q
s:
	A = base.F64_add(n, z)
	goto t
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto j
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, q, K, L, N, r, s, O, P, t, Q, R, S, g, T, U int64
	var V, W, X, Y int64
	var Z, b, e, u, v, o, h, aa, ab, ac, ad, c, ae, w, af, x int32
	var ag, i, ah, y, ai, z, A, aj, ak, al, B, j, am, an, ao, ap int32
	var aq, ar, as, at, au, av, C, aw, D, ax, E, F, p, k, ay, az int32
	var aA, aB, l, aC, aD, n, G, H, I, d, aE, aF, aG, J, aH, aI int32
	var aJ, aK int32
	var aL, aM, aN, aO float64
	f = 0
	Z = m.G0
	b = Z - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[21]))))
	o = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if uint32(aa) <= uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = h + v
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = 37
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(h)>>4)))) = uint8(ac)
	c = h
d:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ae+c))) = l1
	w = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af + c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag+c)+4)) = 1
	i = e + c
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aL
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	ah = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if y == ah {
		goto b
	}
	if uint32(c) < uint32(y) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	z = int32(uint32(c) >> 5)
	A = ai + z&134217472 + z&224
	K = *(*int64)(unsafe.Add(a, uint32(A)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if K&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(L^-1) == 0 {
		goto b
	}
e:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(c)>>9)))) = uint8(ak)
b:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	B = e + al
	N = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	aM = *(*float64)(unsafe.Add(a, uint32(B)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aM
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	am = Fn2579(m, j+230, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(am)
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn1139(m, b+208, b+112, b+96, 132808088)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn2579(m, j+231, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn2579(m, j+232, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn2579(m, j+233, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	C = e + av
	aN = *(*float64)(unsafe.Add(a, uint32(C)+1096))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1104)))
	D = b + 192
	ax = 4
	E = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[21]))))
	p = E * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	if uint32(ay) <= uint32(k) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = k + F
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(k)>>4)))) = uint8(aA)
	l = k
g:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(l)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aD + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(ax)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	G = l + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto h
	}
	I = H
i:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	aO = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = e + base.I32_trunc_sat_f64_u(aO)
	aE = 1542
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aE)
	aF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aN
	aG = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aG)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if J != 0 {
		goto j
	}
	aH = Fn2581(m, 82568)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(aH)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn1456(m, b+144, b+80, 1056104, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1689(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.G0 = b + 240
	return
c:
	ad = Fn2503(m, v, 37)
	a = m.M
	c = ad
	goto d
a:
	return
f:
	aB = Fn2503(m, F, 7)
	a = m.M
	l = aB
	goto g
h:
	I = G
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto k
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, o, p, q, r, s, t, h, i, u, v, w, x, y, z, A int64
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, b, S, T, U, V, j, k, W, X, Y, Z, d, aa, e, f int32
	var g int32
	var ab, l, n, ac float64
	c = 0
	R = m.G0
	b = R - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn2612(m, b+224, b+144, 82696, 1106000)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if T != 0 {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn2612(m, b+208, b+112, 82720, 1106072)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn2612(m, b+192, b+96, 82736, 1106144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	n = *(*float64)(unsafe.Add(a, uint32(b)+192))
	i = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if i != 1 {
		goto f
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(l, n) != 0 {
		goto b
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn2612(m, b+160, b+48, 82752, 1106216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	d = b + 176
h:
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto e
	}
	if f&2147483519 == 67 {
		goto e
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0) != 0 {
		g = e
		goto j
	}
e:
	g = b
j:
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
k:
	m.G0 = b + 240
	return
a:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn2612(m, b+160, b+32, 82720, 1106288)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn2612(m, b+208, b+128, 82696, 1106360)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = b + 208
	goto h
f:
	j = base.I32_wrap_i64(h)
	k = base.I32_wrap_i64(i)
	if k&-129 != 67 {
		goto l
	}
	if j&-129 == 67 {
		goto m
	}
l:
	if k != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto d
	}
	goto b
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	W = Fn2594(m, b+80, b+64)
	a = m.M
	if W == 0 {
		goto b
	}
	goto d
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto k
}
func Fn459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, j, k, l, d, e, n, o, p, q, r, s, f, g, t int64
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, h int64
	var J, b, K, L, N, O, P, Q, R, S, T, U, V int32
	var W float64
	c = 0
	J = m.G0
	b = J - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn2612(m, b+208, b+128, 87840, 1417256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto b
	}
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1531(m, b+192, b+112, 87840, b+96, 1417328, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O != 7 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto e
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn2612(m, b+144, b+80, 87808, 1417400)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn2612(m, b+176, b+64, 87840, 1417472)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if R == 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1531(m, b+144, b+48, 87808, b+32, 1417544, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1531(m, b+144, b+16, 87840, b, 1417616, 1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		F = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
		goto c
	}
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 240
	return
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, j, k, e, l, n, o, p, q, r, s, t, u, v, w int64
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, f int64
	var R, b, S, g, T, U, V, W, X, Y, Z int32
	var aa, h, i float64
	c = 0
	R = m.G0
	b = R - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	g = S + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	aa = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aa
	if d != 6 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	Fn1507(m, b+256, b+144)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(e+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto b
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1565(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
h:
	m.G0 = b + 320
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	Fn2612(m, b+272, b+224, 7544, 1467008)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn1689(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
b:
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	Fn2612(m, b+288, b+112, 7544, 1079504)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1689(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
f:
	if e == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	T = Fn2487(m, b+128)
	a = m.M
	if T == 0 {
		goto c
	}
	goto b
a:
	return
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto h
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, j, k, z, l, n, g, d, A, B, C, D, c, E, o int32
	var e, p, F, G, h, H, I, J int32
	var K, q float64
	var r, L, N, O, P, Q, i, R, S, s, f, T, U, t, V, W int64
	var u, X, Y, v, Z, aa, w, ab, ac, ad, ae, x int64
	y = m.G0
	b = y - 304
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = j + l1
	K = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn1687(m, b+288, b+176, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[21]))))
	g = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if uint32(A) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = d + n
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	C = 72
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(d)>>4)))) = uint8(C)
	c = d
d:
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	p = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, o+p, int32(0), int32(32))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn2575(m, c, 0, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn486(m, b+256, l1, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = base.I32_wrap_i64(i)
	if h < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(q) == 0)&base.B2i32(h == 7) != 0 {
		goto b
	}
	if h|128 == 195 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	u = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn1127(m, b+288, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	w = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1168(m, b+272, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn486(m, b+224, l1, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 304
		return
	}
a:
	return
c:
	D = Fn2503(m, n, 72)
	a = m.M
	c = D
	goto d
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	goto e
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, c, x, y, z, A, B, C, D, d, E, e, f, F int32
	var G, H, g, I, h, i, J, K int32
	var L, j, N, O, P, Q, k, l, R, S, T, U, V, n, W, X int64
	var Y, Z, o, p, aa, ab, ac, ad, q, ae, af, r, ag, ah, s int64
	var ai, aj, t, ak, al, am, u, an, ao, ap float64
	v = m.G0
	b = v - 208
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = w + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	ai = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aj
	if j != 1 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
f:
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = base.F64_add(t, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	ak = *(*float64)(unsafe.Add(a, uint32(c)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ak
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1840)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1685(m, b+192, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	al = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
	if n != 1 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
d:
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = base.F64_add(u, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	an = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = an
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn1685(m, b+192, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1848)) = ao
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	D = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == D {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	e = int32(uint32(l1) >> 5)
	f = E + e&134217472 + e&224
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	af = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(af^-1) == 0 {
		goto b
	}
h:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l1)>>9)))) = uint8(G)
b:
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+1832)) = ap
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == H {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	h = int32(uint32(l1) >> 5)
	i = I + h&134217472 + h&224
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	ah = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ah^-1) == 0 {
		goto c
	}
i:
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(l1)>>9)))) = uint8(K)
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 208
	return
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn989(m, b+160, b+112)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn989(m, b+128, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, k, l, n, o, p, q, r, s, t, u, v, w int64
	var g, h, x, y, z, A, B, C, i, j int64
	var D, b, E, F, G, H, I, J, K, L, N int32
	var O, P float64
	c = 0
	D = m.G0
	b = D - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	d = 4678149297303191552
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
	Fn986(m, l0, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 7 {
		goto e
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto f
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn2612(m, b+208, b+144, 68296, 1131200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if H != 7 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn2612(m, b+272, b+64, 30856, 1131272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn1687(m, b+208, b+48, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn2612(m, b+208, b, 87808, 1131416)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		i = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l1))) = j
		goto d
	}
a:
	return
f:
	m.G0 = b + 288
	return
b:
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn2612(m, b+208, b+128, 68296, 1131344)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn1687(m, b+208, b+112, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, l, n, o, p, q, r, s, t, u, v, w, h, x, y int64
	var z, A, B, C, D, E, F, G, H, I, J, i int64
	var K, b, f, j, L, N, O, P, Q, R, d, S, e, k, T, U int32
	var V, W, X int32
	var Y, Z float64
	c = 0
	K = m.G0
	b = K - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	Y = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Y
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	l = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	Fn2612(m, b+256, b+176, 94736, 1266920)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if N != 72 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	O = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Z))+12))
	if O == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn2612(m, b+240, b+96, 68512, 1266992)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1682(m, b+208, b+80, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 288
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2612(m, b+224, b+160, 68512, 1476080)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1682(m, b+208, b+144, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
d:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	d = Fn2481(m, R, 72)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1136(m, b+208, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, L, N, o, O, P, Q, R, p, g, S, T, U, V, W, X int64
	var Y, b, Z, aa, ab, q, r, ac, s, t, ad, ae, af, u, v, w int32
	var x, ag, y, z int32
	var ah, A, ai, d, B, h, C, f, D, i, E, c, j, F, G, H float64
	var k, I, aj, e, J, l, K float64
	n = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 7 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto c
	}
	c = float64(0)
e:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = j
	if uint64(p) < uint64(g+-1) {
		goto f
	}
	F = float64(0)
	if base.F64_gt(j, F)|base.F64_lt(j, F) == 1 {
		goto d
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 128
	return
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn2612(m, b+112, b+64, 88024, 1410272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	A = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	if o == 1 {
		d = A
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn1001(m, b+112, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = ai
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn1001(m, b+80, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	c = base.F64_convert_i32_s(r & (t ^ -1))
	goto e
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto l
	}
	B = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto m
	}
	C = h
n:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
l:
	r = q
	goto i
m:
	C = base.F64_add(h, B)
	goto n
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto o
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), D)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto p
	}
	E = i
q:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
o:
	t = s
	goto k
p:
	E = base.F64_add(i, D)
	goto q
d:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	u = af + l1
	G = *(*float64)(unsafe.Add(a, uint32(u)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(v) & 255
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == ae {
		goto r
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
s:
	if v&255 == 1 {
		e = G
		goto t
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn1001(m, b+112, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = aj
t:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(z | x)
	goto b
f:
	if g == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	ad = Fn2487(m, b+16)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto d
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		w = 0
		goto w
	}
	H = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto x
	}
	I = k
y:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
w:
	x = w
	goto s
x:
	I = base.F64_add(k, H)
	goto y
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		y = 0
		goto z
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto A
	}
	K = l
B:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
z:
	z = y
	goto v
A:
	K = base.F64_add(l, J)
	goto B
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, s, f, t, u, v, w, d, x, y, g, e, z, h, A, i int64
	var B, C, D, E, F, G, H, I, J, K, L, j int64
	var N, b, O, P, k, Q, l, R, S, T, U int32
	var n, o, p, q, r, V, W float64
	c = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s&4294967167 != 67 {
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
f:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Q + l1
	V = *(*float64)(unsafe.Add(a, uint32(l)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = V
	h = int64(*(*uint8)(unsafe.Add(a, uint32(l)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn2612(m, b+144, b+80, 72408, 1095704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2612(m, b+160, b+64, 72280, 1095776)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1689(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
h:
	m.G0 = b + 208
	return
b:
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn2612(m, b+144, b+112, 72824, 1095632)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l5))) = p
	if d&4294967167 == 67 {
		goto i
	}
	e = 0
	r = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l5))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	goto f
e:
	if f == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	O = Fn2487(m, b+128)
	a = m.M
	if O == 0 {
		goto c
	}
	goto b
a:
	return
i:
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	k = Fn2593(m, b+96, 72840, 15)
	a = m.M
	if k != 0 {
		goto k
	}
	q = float64(0)
l:
	if k != 0 {
		goto m
	}
	g = 195
n:
	e = g
	r = q
	goto j
k:
	q = p
	goto l
m:
	g = d
	goto n
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto h
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, A, B, C, D, E, F, i, n, G, H, I, J, K, L, N int64
	var O, P int64
	var Q, b, R, o, S, T, U, p, V, q, r, j, e, W, X, Y int32
	var Z, f, aa, ab, g, s, t, u, v, c, ac, w, ad, ae, af, ag int32
	var ah, ai int32
	var aj, k, ak, x, h, y, al, l, z, am float64
	d = 0
	Q = m.G0
	b = Q - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn2612(m, b+128, b+96, 87784, 1410488)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+128))
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = base.F64_convert_i32_u(base.B2i32(C == 1) & base.F64_eq(ak, float64(22)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	h = x
d:
	y = float64(0)
	if base.F64_gt(h, y)|base.F64_lt(h, y) != 0 {
		l = h
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2612(m, b+128, b+80, 87856, 1410560)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = base.F64_convert_i32_u(base.B2i32(U != 7) | base.B2i32(base.I32_trunc_sat_f64_u(al) != 0))
e:
	z = float64(0)
	if base.F64_gt(l, z)|base.F64_lt(l, z) != 0 {
		goto f
	}
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	p = b + 144
	V = 4
	q = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[21]))))
	j = q * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if uint32(W) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = e + r
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(e)>>4)))) = uint8(Y)
	f = e
h:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(f)
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ab + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	s = f + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto i
	}
	u = t
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = v + base.I32_trunc_sat_f64_u(am)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 117901057
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ac)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	if w != 0 {
		goto k
	}
	ad = Fn2581(m, 110072)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(ad)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn1456(m, b+128, b+64, 1071944, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	if F == 0 {
		goto m
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	Fn1531(m, b+128, b+32, 87856, b+16, 1410632, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2612(m, l0, b, 87808, 1410704)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = b + 160
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(aj)
	if o != 0 {
		goto n
	}
	k = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	if o == 0 {
		h = k
		goto d
	}
	goto c
n:
	k = float64(1)
	goto o
a:
	return
m:
	Fn2501(m, 42, 67560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = Fn2503(m, r, 7)
	a = m.M
	f = Z
	goto h
i:
	u = s
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto l
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, n, L, N, o, O, P, Q, R, S, T, p, U, q, V, r int64
	var W, X, Y, Z, aa, ab, ac, s int64
	var ad, b, g, t, u, j, h, ae, af, ag, ah, d, ai, v, aj, w int32
	var ak, e, k, al, x, am, y, z, an, ao, A, B, i, C, ap, aq int32
	var f, D, ar, E, as, F, G, at, au, av, H, aw, ax, I, ay, az int32
	var aA, aB, aC int32
	var J, l, K, aD, aE float64
	c = 0
	ad = m.G0
	b = ad - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[21]))))
	j = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if uint32(ae) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = h + u
	af = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = 37
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(h)>>4)))) = uint8(ag)
	d = h
h:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai+d))) = l1
	v = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aj + d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+d)+4)) = 1
	e = g + d
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = J
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	k = base.I32_wrap_i64(n)
	if uint32(k) < 3 {
		goto c
	}
	al = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if x == al {
		goto c
	}
	if uint32(d) < uint32(x) {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	y = int32(uint32(d) >> 5)
	z = am + y&134217472 + y&224
	L = *(*int64)(unsafe.Add(a, uint32(z)))
	N = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(N^-1) == 0 {
		goto c
	}
i:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(d)>>9)))) = uint8(ao)
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = g + A
	l = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if i != 1 {
		goto j
	}
	if o != 1 {
		goto a
	}
	if base.F64_ne(l, K) != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 224
	return
g:
	ah = Fn2503(m, u, 37)
	a = m.M
	d = ah
	goto h
f:
	D = g + f
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[35]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[34]))) = J
	if uint32(k) < 3 {
		goto e
	}
	ar = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if E == ar {
		goto e
	}
	if uint32(f) < uint32(E) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	F = int32(uint32(f) >> 5)
	G = as + F&134217472 + F&224
	S = *(*int64)(unsafe.Add(a, uint32(G)))
	T = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(T^-1) == 0 {
		goto e
	}
k:
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(f)>>9)))) = uint8(au)
e:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	H = g + av
	aD = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aD
	p = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn2612(m, b+176, b+80, 71712, 1188368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	I = g + ax
	aE = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aE
	q = int64(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn2612(m, b+144, b+64, 71304, 1188440)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	aA = Fn2579(m, az+864, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(aA)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1689(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aq
	goto f
j:
	C = base.I32_wrap_i64(o)
	if i&127 != 67 {
		goto l
	}
	if C&-129 == 67 {
		goto m
	}
l:
	if i != C {
		f = A
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(K) {
		goto a
	}
	goto d
m:
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	ap = Fn2594(m, b+112, b+96)
	a = m.M
	if ap != 0 {
		goto d
	}
	goto a
b:
	return
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, l, b, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, e, A, B, C, D, E, F, G, H, I, J, K, L int64
	var f, g, N, O, P, Q, R, S, h, i int64
	var j, T, U, k, V float64
	d = 0
	c = 0
	l = m.G0
	b = l - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	n = Fn2593(m, b+144, d, d)
	a = m.M
	if n != 0 {
		goto g
	}
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
e:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn2612(m, b+160, b+128, 72672, 1455560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if C != 1 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(T, float64(3)) != 0 {
		goto i
	}
h:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn2612(m, b+192, b+112, 72672, 1455632)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if F != 1 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(U, float64(1)) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn2612(m, b+176, b+96, 94288, 1455704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	r = Fn2593(m, b+80, 109808, 5)
	a = m.M
	if r == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn2612(m, b+160, b+64, 68448, 1455776)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = Fn2593(m, b+48, 92728, 6)
	a = m.M
	if t != 0 {
		goto f
	}
c:
	if 1 < uint64(e+-1) {
		goto j
	}
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn2612(m, b+160, b+16, 97008, 1455848)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn638(m, l2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 7 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 208
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
a:
	return
i:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
j:
	if e == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	u = Fn2487(m, b+32)
	a = m.M
	if u != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, k, l, n, o, p, q, r, s, t, u, v, w, e, f int64
	var x, y, z, A, B, C, g, h int64
	var D, b, E, F, G, H, I, J, K, L, N, O int32
	var i, P, Q, j, R float64
	c = 0
	D = m.G0
	b = D - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
d:
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn2612(m, b+144, b+128, 72672, 1408472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if n != 1 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(P, float64(8)) != 0 {
		goto h
	}
g:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	Fn2612(m, b+176, b+112, 72672, 1408544)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if q != 1 {
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(Q, float64(1)) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+160, b+96, 94288, 1408616)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	H = Fn2593(m, b+80, 109808, 5)
	a = m.M
	if H == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn2612(m, b+144, b+64, 68448, 1408688)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn2593(m, b+48, 92728, 6)
	a = m.M
	if J != 0 {
		goto e
	}
c:
	if 1 < uint64(d+-1) {
		goto i
	}
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
e:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn2612(m, b+144, b+16, 97008, 1408760)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn638(m, l2, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 7 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 192
	return
a:
	return
h:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
i:
	if d == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	K = Fn2487(m, b+32)
	a = m.M
	if K != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, o, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var p, O, P, Q, R, S, T, U, V, W, X, Y, q int64
	var Z, b, e, f, l, r, s, n, g, aa, ab, ac, ad, d, ae, t int32
	var h, u, af, ag, ah, v, ai, w, x, aj, ak, al, am, an, ao, i int32
	var ap, j, y, aq, ar, as, at int32
	var k float64
	c = 0
	Z = m.G0
	b = Z - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	k = *(*float64)(unsafe.Add(a, uint32(f)+2088))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2096)))
	o = base.I64_extend_i32_u(l)
	if l != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn2612(m, b+224, b+64, 68512, 1475792)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn1682(m, b+208, b+48, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 272
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	if l != 72 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(k))+12))
	if al == 0 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	Fn2612(m, b+240, b+176, 68512, 1266200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1682(m, b+208, b+160, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[21]))))
	n = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	if uint32(aa) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = g + s
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = 72
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(g)>>4)))) = uint8(ac)
	d = g
i:
	ae = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	u = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, t+u, int32(0), int32(32))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn2575(m, d, 0, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+d))) = 1
	*(*float64)(unsafe.Add(a, uint32(f)+2088)) = base.F64_convert_i32_u(d)
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+2096)) = uint8(ag)
	ah = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == ah {
		goto c
	}
	if uint32(l1) < uint32(v) {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = ai + w&134217472 + w&224
	B = *(*int64)(unsafe.Add(a, uint32(x)))
	C = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if B&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(C^-1) == 0 {
		goto c
	}
j:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
c:
	goto b
h:
	ad = Fn2503(m, s, 72)
	a = m.M
	d = ad
	goto i
a:
	return
g:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	i = Fn2481(m, ao, 72)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = e + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn2575(m, i, y, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(i)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn1136(m, b+208, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, k, l, f, g, n, o, p, q, r, s, t, u, v, w int64
	var x, y, z, A, B, C, D, E, F, G, h int64
	var H, b, I, c, i, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W int32
	var j float64
	d = 0
	H = m.G0
	b = H - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(i)
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn2612(m, b+160, b+144, 68600, 1136672)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = j
	g = f & 4294967295
	if g != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1531(m, b+208, b+48, 4208, b+32, 1136744, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1531(m, b+160, b+16, 68600, b, 1137032, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 224
		return
	}
a:
	return
e:
	Fn2501(m, 42, 67560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 67560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 67560)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn2612(m, b+176, b+128, 4208, 1136816)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if O == 0 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn1531(m, b+160, b+112, 4208, b+96, 1136888, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn1531(m, b+160, b+80, 4208, b+64, 1136960, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, q, r, c, s, t int32
	var u, v, w, x, y, z, A, B, d, e, C, D, E, F, G, H int64
	var f, g, I, J, K, L, N, O, h, i, P, Q, R, S, j int64
	var T, k float64
	l = m.G0
	b = l - 272
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn227(m, b+256, l1, b+176, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn2612(m, b+256, b+144, 87856, 1148480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	e = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn706(m, b+240, l1, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn688(m, b+240, l1, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 7 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
c:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn677(m, b+240, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn699(m, b+240, l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 272
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.I32_trunc_sat_f64_u(T)
	if c != 0 {
		goto e
	}
	k = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	if c == 0 {
		goto d
	}
	goto c
e:
	k = float64(1)
	goto f
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, z, A, j, k, B, C, D, E, l, n, d, o, p, q, F int64
	var c, G, H, I, J, r int64
	var K, b, L, s, t, N, O, u, v, w, h, f, P, Q, R, e int32
	var g, x, S, T, U, V int32
	var y, W, X float64
	i = 0
	K = m.G0
	b = K - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn719(m, b+368, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if k != 1 {
		goto d
	}
	if j != 1 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(W, y) != 0 {
		goto c
	}
b:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 72
	v = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[21]))))
	h = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if uint32(P) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = f + w
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(u)
	e = f
f:
	g = O + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	l = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	Fn2574(m, e, x, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	o = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn776(m, b+352, b+128, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn984(m, b+256, b+64, b+48, b+32, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn2499(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 384
	return
d:
	s = base.I32_wrap_i64(j)
	t = base.I32_wrap_i64(k)
	if t&-129 != 67 {
		goto g
	}
	if s&-129 == 67 {
		goto h
	}
g:
	if t != s {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto c
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	N = Fn2594(m, b+176, b+160)
	a = m.M
	if N != 0 {
		goto c
	}
	goto b
e:
	R = Fn2503(m, w, u)
	a = m.M
	e = R
	goto f
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, j, k, l, i, f, x, y, z, e, g, n int32
	var A, B, C, D int32
	var E, F, G, H, I, J, K, o, p, d, q, r, s, L, N, O int64
	var c, P, Q, R, S int64
	var h float64
	t = m.G0
	b = t - 352
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn2612(m, l0, b+176, 87784, 1168136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if G != 1 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(h, float64(5))&base.F64_ne(h, float64(26))&base.F64_ne(h, float64(27))&base.F64_ne(h, float64(6)) != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn2612(m, b+336, b+160, 87856, 1168208)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		J = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(l0))) = K
		m.G0 = b + 352
		return
	}
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 72
	k = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[21]))))
	i = k * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	if uint32(x) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = f + l
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(f)>>4)))) = uint8(j)
	e = f
d:
	g = w + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	Fn2574(m, e, n, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	q = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(e)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn776(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn984(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn2499(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = Fn2503(m, l, j)
	a = m.M
	e = z
	goto d
}
func Fn737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, r, s, k, l, g, t, u, v, w, x, f, h, n, c, o int64
	var y, z, A, B, C, D, E int64
	var F, b, G, H, I, p, J, K int32
	var i, L, e, d, q, N float64
	j = 0
	F = m.G0
	b = F - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn2612(m, l0, b+80, 84760, 1107368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = 4680562175570345984
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn1090(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(L, float64(0)) != 0 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2612(m, b+112, b+32, 84776, 1107440)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if f != 1 {
		c = f
		d = e
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		c = f
		d = e
		goto a
	}
	h = 1
	if g != h {
		c = h
		d = e
		goto a
	}
	if base.F64_ne(i, float64(13)) != 0 {
		c = h
		d = e
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4623507967449235456
	c = n
	d = float64(13)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = base.B2i32(c == 1) & base.F64_eq(d, float64(10))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	if p != 1 {
		q = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4623507967449235456
	q = float64(13)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4629700416936869888
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != o {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(N, float64(32)) == 0 {
		goto c
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
i:
	m.G0 = b + 144
	return
b:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l1))) = i
	c = g
	d = i
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
c:
	if c != 1 {
		goto e
	}
	if base.F64_ne(q, float64(13)) != 0 {
		goto e
	}
	goto d
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	J = Fn2606(m, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 1 {
		goto d
	}
	goto c
	goto c
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, f, v, w, x, y, z, A, c, d, e int32
	var B, C, D, E, F, G, g, H, h, I, J, K, L, i, N, O int64
	var P, Q, R, S, j, k, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, l, n, o, p, ae float64
	q = m.G0
	b = q - 224
	m.G0 = b
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	r = Fn2593(m, b+128, 90224, 15)
	a = m.M
	if r != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	s = Fn2593(m, b+112, 84808, 5)
	a = m.M
	if s != 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	t = Fn2593(m, b+96, 84792, 7)
	a = m.M
	if t == 0 {
		goto g
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1424)))
	ad = *(*float64)(unsafe.Add(a, uint32(f)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn725(m, b+208, b, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(h+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto f
	}
	if d&2147483519 == 67 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		e = c
		goto k
	}
f:
	e = b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
b:
	m.G0 = b + 224
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto b
d:
	return
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn729(m, b+192, b, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(i+-1) {
		goto m
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto a
	}
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	goto i
h:
	if h == 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	w = Fn2487(m, b+64)
	a = m.M
	if w == 0 {
		goto a
	}
	goto e
m:
	if i == 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	y = Fn2487(m, b+32)
	a = m.M
	if y == 0 {
		goto a
	}
	goto n
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto b
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto b
}
func Fn795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, i, r, s, d, j, t, u, v, k, w, x, e, l, y int64
	var z, A int64
	var B, b, C, D, E, F, G int32
	var H, n, o, g, p, q, h float64
	c = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		goto g
	}
	if f != 7 {
		goto d
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681827713453916160
h:
	m.G0 = b + 192
	return
d:
	if base.I32_wrap_i64(f) != 2 {
		goto i
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(i+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto a
	}
	g = float64(103208)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	j = 4681828263209730048
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn1168(m, b+176, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto h
i:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn2612(m, b+160, b+96, 91856, 1284776)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(k+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto c
	}
	h = float64(103208)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	l = 4681828263209730048
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn1168(m, b+176, b+64, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto k
a:
	g = float64(2752)
	goto e
j:
	if i == 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	C = Fn2487(m, b+32)
	a = m.M
	if C == 0 {
		goto a
	}
	g = float64(103208)
	goto e
b:
	return
c:
	h = float64(2752)
	goto f
l:
	if k == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	F = Fn2487(m, b+80)
	a = m.M
	if F == 0 {
		goto c
	}
	h = float64(103208)
	goto f
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, t, b, d, e, u, f, g, v, i, j, k, w, x, l, y int32
	var z, A, B, C int32
	var n, D, E, F, G, o, p, H, c, q, r, I, J, K, L, N int64
	var O, P, Q, R, S, s int64
	var T, U, V float64
	_ = z
	h = 0
	n = 0
	t = m.G0
	b = t - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D == 7 {
		goto c
	}
	e = h
d:
	if e == 0 {
		f = h
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = u
e:
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(g)>>16) != f {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + v
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	U = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = U
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn2612(m, b+304, b+144, 87840, 1288808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = d + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	V = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	z = Fn2579(m, y+136, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn778(m, b+176, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
h:
	m.G0 = b + 336
	return
c:
	e = base.I32_trunc_sat_f64_u(T)
	goto d
b:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn1525(m, b+288, b+160, 98544, 1288736)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto f
	}
a:
	return
g:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto h
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, h, i, B, C, D, j, k, E, F, l, d, e, c, n int32
	var G, H, o, I, p, J, q, r, s, K, L, N, O, P, Q, R int32
	var S, t, u, f, v, w, T, g, U int32
	var x, V, W, y, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, z int64
	var at float64
	_, _, _, _, _ = D, F, G, L, O
	A = m.G0
	b = A - 256
	m.G0 = b
	h = -1
	i = 0
f:
	if h == 1 {
		s = i
		goto c
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn2612(m, b+224, b+120, 87960, 1233080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	if base.I32_wrap_i64(y) != 7 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto b
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn2612(m, b+176, b+104, 87856, 1233152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	E = *(*int32)(unsafe.Add(a, _consts[42]))
	if j < E {
		p = k
		goto d
	}
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	if l <= d {
		n = d
		goto h
	}
	e = d
i:
	if e != 0 {
		goto j
	}
	c = 8
k:
	if c < l {
		e = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	n = c
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	o = Fn906(m, H, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = o
	if o != 0 {
		goto l
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
b:
	goto m
a:
	S = int32(m.ExcTag)
	as = int64(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if s != 0 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn827(m, b+160, b, b+24, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = N + -1
	goto b
d:
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	q = J + p*164 + -164
	r = b + 140
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto c
l:
	I = *(*int32)(unsafe.Add(a, _consts[41]))
	p = I
	goto d
j:
	c = e << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = P + -1
	ag = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn2612(m, b+192, b+88, 4488, 1233440)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn711(m, b+144, l1, b+72, b+56, b+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	t = int32(as)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 140
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto e
	}
	if v == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == v {
		goto r
	}
	g = 0
s:
	if g != 0 {
		goto t
	}
	Fn20(m, f, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = g
	i = u
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = w
	goto s
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, n, o, p, q, r, s, d, t, u, v, w, x, y, z, A int64
	var B, C, D, E, e, F, G, H, I, f, g, h int64
	var J, a, K, L, N, O, P, Q, R, S, T, U int32
	var V, i, j, k, l float64
	c = 0
	J = m.G0
	a = J - 240
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	Fn2612(m, a+192, a+144, 4488, 1242296)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
f:
	L = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if L != 7 {
		goto g
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto d
	}
g:
	r = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	Fn832(m, a+192, a+128)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn833(m, a+224, a+32)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(e+-1) {
		goto i
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+224))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 240
	return
a:
	return
e:
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn2612(m, a+176, a+96, 87856, 1242368)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	Fn2612(m, a+160, a+80, 87856, 1242440)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	Fn818(m, a+224, l1, a+64, a+48)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	O = Fn2487(m, a+112)
	b = m.M
	if O == 0 {
		goto c
	}
	goto e
b:
	H = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn2612(m, a+224, a, 4488, 1242512)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto f
i:
	if e == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	T = Fn2487(m, a+16)
	b = m.M
	if T != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, n, o, p, q, r, s, d, t, u, v, w, x, y, z, A int64
	var B, C, D, E, e, F, G, H, I, f, g, h int64
	var J, a, K, L, N, O, P, Q, R, S, T, U int32
	var V, i, j, k, l float64
	c = 0
	J = m.G0
	a = J - 240
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	Fn2612(m, a+192, a+144, 4488, 1151936)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
f:
	L = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if L != 7 {
		goto g
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto d
	}
g:
	r = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	Fn832(m, a+192, a+128)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn833(m, a+224, a+32)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(e+-1) {
		goto i
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+224))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 240
	return
a:
	return
e:
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn2612(m, a+176, a+96, 87856, 1153664)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	Fn2612(m, a+160, a+80, 87856, 1153736)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	Fn819(m, a+224, l1, a+64, a+48)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	O = Fn2487(m, a+112)
	b = m.M
	if O == 0 {
		goto c
	}
	goto e
b:
	H = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn2612(m, a+224, a, 4488, 1154024)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto f
i:
	if e == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	T = Fn2487(m, a+16)
	b = m.M
	if T != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, w, x, y, z, k, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, l, e, O, P, Q, R, S, n int64
	var T, b, o, p, q, h, f, U, V, W, X, c, Y, r, Z, s int32
	var aa, i, ab, t, ac, u, v, ad, ae, af, ag, ah, ai, aj, ak, g int32
	var al, am, an, ao, ap int32
	var aq, ar, as, at, au, av float64
	d = 0
	T = m.G0
	b = T - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[21]))))
	h = p * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if uint32(U) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = f + q
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	W = 37
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(f)>>4)))) = uint8(W)
	c = f
e:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = l1
	r = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Z + c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(r)
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa+c)+4)) = 1
	i = o + c
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aq
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t == ab {
		goto b
	}
	if uint32(c) < uint32(t) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	u = int32(uint32(c) >> 5)
	v = ac + u&134217472 + u&224
	w = *(*int64)(unsafe.Add(a, uint32(v)))
	x = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if w&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(x^-1) == 0 {
		goto b
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(c)>>9)))) = uint8(ae)
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn2612(m, b+240, b+128, 99432, 1244096)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	if base.I32_wrap_i64(k) != 1 {
		goto g
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
h:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	as = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_add(as, float64(-1))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn1531(m, b+208, b+96, 99432, b+80, 1244168, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn2612(m, b+240, b+64, 99432, 1244240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if K != 1 {
		goto c
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_ne(at, float64(0)) != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	g = o + ak
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2192)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	au = *(*float64)(unsafe.Add(a, uint32(g)+2184))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = au
	N = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	av = *(*float64)(unsafe.Add(a, uint32(g)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	am = Fn2579(m, al+323, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(am)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn1689(m, b+240, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 256
	return
d:
	X = Fn2503(m, q, 37)
	a = m.M
	c = X
	goto e
a:
	return
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn989(m, b+160, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
i:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn901(m *base.Module, l0 float64) float64 {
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
func Fn906(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, f, e, B, C, c, h, g, D, E, F, i, G, j, k int32
	var H, I, J, K, l, L int32
	var n, N, O, o, d, p, q, P, Q, R, S, T, r, s, U, V int64
	var W, X, Y, Z, aa, ab, t, ac, ad, ae, af, ag, ah, ai, aj, u int64
	var ak, al, am, v, w, x, y, z, an, ao float64
	A = m.G0
	b = A - 208
	m.G0 = b
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 7 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto a
	}
g:
	f = base.I32_wrap_i64(n)
	if f != 33 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	e = b + 192
	B = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(b+144)))
	g = h + base.I32_trunc_sat_f64_u(al)
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == B {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E != 0 {
		goto j
	}
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	i = base.I32_wrap_i64(q)
	if i == 33 {
		goto k
	}
	if i != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
f:
	m.G0 = c + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	G = Fn2593(m, b+128, 7576, 6)
	a = m.M
	v = base.F64_convert_i32_s(G)
m:
	if base.F64_eq(v, float64(0)) != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, _consts[52]))
	x = *(*float64)(unsafe.Add(a, _consts[53]))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto n
	}
	if r != 1 {
		goto c
	}
	if base.F64_eq(w, x) != 0 {
		goto a
	}
c:
	Y = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn1686(m, b+176, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(t+-1) {
		goto o
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+176))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto a
	}
e:
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn2612(m, b+160, b+32, 64256, 1050768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	l = base.I32_trunc_sat_f64_u(an) << 4
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))) = 6
	ao = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = ao
p:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 208
	return
a:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn910(m, b+160, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto p
h:
	v = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto m
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+F)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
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
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto f
k:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	am = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(am))
	goto f
n:
	j = base.I32_wrap_i64(r)
	k = base.I32_wrap_i64(s)
	if k&-129 != 67 {
		goto q
	}
	if j&-129 == 67 {
		goto r
	}
q:
	if k != j {
		goto c
	}
	if base.I32_trunc_sat_f64_u(w) != base.I32_trunc_sat_f64_u(x) {
		goto c
	}
	goto a
r:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	H = Fn2594(m, b+112, b+96)
	a = m.M
	if H != 0 {
		goto a
	}
	goto c
d:
	return
o:
	if t == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	J = Fn2487(m, b+48)
	a = m.M
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, H, l, n, o, I, J, K, L, N, O, P, Q, R, S, p int64
	var d, q, r, T, U, V, W, X, Y, Z, s, aa, ab int64
	var ac, b, ad, ae, af, ag, t, e, u, ah, ai, c, v, i, aj, ak int32
	var al, w, am, an, ao, j int32
	var x, f, y, ap, z, A, g, B, aq, ar, C, h, D, E, F, G float64
	k = 0
	ac = m.G0
	b = ac - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = H & 4294967167
	if l == 67 {
		goto e
	}
	if l == 67 {
		goto f
	}
	x = float64(0)
g:
	f = x
h:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		g = f
		goto i
	}
	N = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1121(m, l0, b+80, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ap) != 1 {
		goto j
	}
	z = float64(0)
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 2 {
		goto l
	}
	A = float64(1)
m:
	g = A
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 33 {
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	e = b + 144
	u = 48
	ah = 0
	ai = m.G0
	c = ai - u
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b+u)))
	i = v + base.I32_trunc_sat_f64_u(aq)
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == ah {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak != 0 {
		goto q
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	w = base.I32_wrap_i64(r)
	if w == 33 {
		goto r
	}
	if w != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
c:
	m.G0 = c + 48
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	am = Fn2593(m, b+32, 64280, 8)
	a = m.M
	h = base.F64_convert_i32_s(am)
t:
	D = float64(0)
	if base.F64_gt(h, D)|base.F64_lt(h, D) != 0 {
		G = h
		goto u
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn918(m, b+192, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(s+-1) {
		goto v
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+192))
	F = float64(0)
	j = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
d:
	G = base.F64_convert_i32_u(j)
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
n:
	m.G0 = b + 208
	return
e:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1683(m, b+176, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	ae = Fn2593(m, b+96, 64088, 1)
	a = m.M
	f = base.F64_convert_i32_s(ae)
	goto h
f:
	x = float64(1)
	goto g
b:
	return
j:
	z = float64(1)
	goto k
l:
	A = z
	goto m
o:
	if t == 6 {
		goto w
	}
	C = float64(0)
x:
	h = C
	goto t
q:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+al)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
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
s:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto c
r:
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ar = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ar))
	goto c
w:
	C = float64(1)
	goto x
v:
	if base.B2i32(s == 0) != 0 {
		j = 1
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ao = Fn2487(m, b)
	a = m.M
	j = base.B2i32(ao == 0)
	goto d
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, c, w, d, x int32
	var e, y, z, A, B, C, D, E, F, G, H, f, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, g, h int64
	var i, j, X, Y, Z float64
	_ = u
	k = m.G0
	b = k - 272
	m.G0 = b
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e != 5 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn1041(m, b+240, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1229(m, b+256, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 272
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn921(m, b+256, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(f+-1) {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+256))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1121(m, b+256, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, _consts[56])) = 6
	X = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, _consts[57])) = X
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = v + base.I32_trunc_sat_f64_u(Y)
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[62])) = w
	if e == 195 {
		goto g
	}
	d = 5
h:
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(c + 4)
	Z = *(*float64)(unsafe.Add(a, _consts[65]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(Z), int32(2))
	a = m.M
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn916(m, b+256, b+48)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn1041(m, b+224, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1229(m, b+256, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn919(m, b+256, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	if f == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	p = Fn2487(m, b+160)
	a = m.M
	if p == 0 {
		goto d
	}
	goto c
g:
	d = 4
	goto h
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, b, h, i, o, p, q, r, s, t, e, f, g int32
	var c, u, j, k, v, w, x, y, z, A, B, C, D, E, d, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X int64
	var Y, Z, aa float64
	l = 0
	c = 0
	n = m.G0
	b = n - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Y = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(Z))+12))
	if o == l {
		goto c
	}
	j = 4679141056791445504
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn1139(m, b+240, b+192, b+176, -2005222134)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	D = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1682(m, b+272, b+160, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1543(m, b+256, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		g = e
		goto f
	}
b:
	g = b
f:
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
g:
	m.G0 = b + 304
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn1226(m, b+272, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto g
}
func Fn989(m *base.Module, l0 int32, l1 int32) {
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
	Fn2501(m, 42, 32)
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
	Fn1114(m, b+128, b+32)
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
	Fn1127(m, b+112, b+96, b+80)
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
	aH = Fn2503(m, S, 195)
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
	Fn2501(m, 42, 80)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[68]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[21]))))
	A = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if !(uint32(aI) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22]))) = p + U
		aJ = *(*int32)(unsafe.Add(a, _consts[24]))
		aK = 195
		*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
		q = p
		goto i
	}
	aL = Fn2503(m, U, 195)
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
	aP = Fn2490(m, u)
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
	aY = Fn2601(m, b, 1)
	a = m.M
	al = aY
	goto y
z:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn989(m, l0, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1007(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[72]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[71])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[69])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = H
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
	ac = *(*int64)(unsafe.Add(a, _consts[73]))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[73])) = ad
	Fn2486(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = ac
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[71])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[69])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	as = *(*float64)(unsafe.Add(a, _consts[74]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn1231(m, b+144, b+64)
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
	am = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, _consts[77]))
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
	Fn1689(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	au = *(*float64)(unsafe.Add(a, _consts[74]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))))
	if Z != 0 {
		goto k
	}
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn1414(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ag = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn1227(m, b+112, b+80)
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
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, k, l, n, x, y, z, A, B, C, D, E, o, p, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, b, V, W, q, r, f, d, X, Y, Z, aa, c, ab, s, e int32
	var t, ac, ad, ae, af, ag, g, ah, h, u, v, w, ai, aj, ak int32
	var al float64
	i = 0
	U = m.G0
	b = U - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 6 {
		goto b
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) != 57656 {
		goto b
	}
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	k = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1368(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[21]))))
	f = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	if uint32(X) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = d + r
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(d)>>4)))) = uint8(Z)
	c = d
e:
	ab = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = s + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	Fn2586(m, b+320, c, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn2586(m, b+320, c, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 7
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	g = Fn2481(m, ag, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = ae + g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	u = g + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto f
	}
	w = v
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 7
	o = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(g)
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn1139(m, b+288, b+176, b+160, 132808088)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1148(m, b+224, b+144, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn2446(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto c
	}
a:
	return
d:
	aa = Fn2503(m, r, 72)
	a = m.M
	c = aa
	goto e
f:
	w = u
	goto g
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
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
	h = 17000032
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
	ag = Fn2607(m, b+16, b)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == 2 {
		goto m
	}
	ak = 27924
n:
	if l1 == 1 {
		goto o
	}
	al = ak
p:
	if l1 != 0 {
		goto q
	}
	z = 25532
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
	*(*int32)(unsafe.Add(a, _consts[80])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	if bi != 0 {
		goto u
	}
	Fn2505(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 17000048
		goto c
	case 1:
		goto v
	default:
	}
	h = 17000080
	goto c
v:
	h = 17000064
	goto c
a:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 64
	return
m:
	ak = 27020
	goto n
o:
	al = 26340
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
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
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
	*(*int32)(unsafe.Add(a, _consts[80])) = S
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
	*(*int32)(unsafe.Add(a, _consts[80])) = W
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
	*(*int32)(unsafe.Add(a, _consts[80])) = aJ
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
	*(*int64)(unsafe.Add(a, _consts[81])) = 195
	*(*float64)(unsafe.Add(a, _consts[82])) = y
	u = 17000916
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[68]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[21]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[85]))
	bu = Fn2475(m, bt, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bQ = *(*int64)(unsafe.Add(a, _consts[86]))
	bR = *(*int64)(unsafe.Add(a, _consts[87]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	bS = *(*int64)(unsafe.Add(a, _consts[89]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[90]))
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
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2524(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn2525(m, j, 0)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[68]))))
	bl = Fn2523(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[21]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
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
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	if bA != 0 {
		goto Y
	}
	Fn2505(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[85]))
	bM = Fn2475(m, bL, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bV = *(*int64)(unsafe.Add(a, _consts[86]))
	bW = *(*int64)(unsafe.Add(a, _consts[87]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	bX = *(*int64)(unsafe.Add(a, _consts[89]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[90]))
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
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2524(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn2525(m, k, 0)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[68]))))
	bD = Fn2523(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[21]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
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
	bO = Fn2490(m, n)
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 195
	*(*float64)(unsafe.Add(a, _consts[92])) = y
	u = 17000928
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	*(*float64)(unsafe.Add(a, _consts[94])) = y
	u = 17000924
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[95])) = 195
	*(*float64)(unsafe.Add(a, _consts[96])) = y
	u = 17000920
	goto d
}
func Fn1062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, l, I, c, J, g, K, n, o, L, h, N, p int32
	var q, r, O, i, s, j, t, P, Q int32
	var k, u, v, w, x, y, z, A float64
	var B, C, d, R, S, D, e, T, U, V, E, f, W, X, Y int64
	_, _, _ = J, L, O
	F = m.G0
	b = F - 224
	m.G0 = b
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	l = Fn2481(m, H, 195)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		return
	}
	c = G + l
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	u = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	v = base.F64_floor(base.F64_div(k, float64(3.6e+06)))
	w = float64(24)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(v, base.F64_mul(base.F64_floor(base.F64_div(v, w)), w))
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	J = Fn1087(m, b+128, b+112, b+96)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	K = 58
	*(*uint8)(unsafe.Add(a, uint32(c+g)+4)) = uint8(K)
	n = -1
	if n < g {
		o = g
	} else {
		o = n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	x = base.F64_floor(base.F64_div(k, float64(60000)))
	y = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(x, base.F64_mul(base.F64_floor(base.F64_div(x, y)), y))
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	L = Fn1087(m, b+80, b+64, b+48)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 58
	*(*uint8)(unsafe.Add(a, uint32(c+h)+4)) = uint8(N)
	p = -1
	if p < h {
		q = h
	} else {
		q = p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	z = base.F64_floor(base.F64_div(k, float64(1000)))
	A = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(z, base.F64_mul(base.F64_floor(base.F64_div(z, A)), A))
	E = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	r = 32
	O = Fn1087(m, b+r, b+16, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(c+i)+4)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	s = -1
	if s < i {
		j = i
	} else {
		j = s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 4
	t = c + j
	P = 19783
	*(*uint16)(unsafe.Add(a, uint32(t+5))) = uint16(P)
	Q = 84
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(Q)
	m.G0 = b + 224
	return
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	W = Fn2503(m, y, 67)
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
	Fn982(m, b+96, b+48)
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
	Fn982(m, b+112, b+32)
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
	Fn1167(m, l0, b+16, b)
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
	Fn2501(m, 42, 37056)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 37056)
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
	Fn982(m, b+112, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[68]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[21]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if !(uint32(X) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = g + A
		Y = *(*int32)(unsafe.Add(a, _consts[24]))
		Z = 67
		*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
		f = g
		goto f
	}
	aa = Fn2503(m, A, 67)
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
func Fn1122(m *base.Module, l0 int32, l1 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[0]))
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1121(m, b+80, b+32, b+16)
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
	Fn989(m, b+80, b)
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
func Fn1144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, ac, c, ad, h, d, x, o, e, i, y, ae, z, A, af int32
	var B, p, C, D, E, ag, F, j, ah, q, r, G, s, H, I, J int32
	var k, t, ai, K, L, N, O, P, l, g, Q, R, u, f, n, S int32
	var aj, T, U, ak, V, v, W, X, Y, al, Z, aa, ab, am int32
	var an float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 6 {
		goto d
	}
	if w != 33 {
		goto e
	}
d:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	c = Fn2481(m, ac, 195)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = b + c
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if d < 1 {
		goto b
	}
	x = 2147483647
	if uint32(c) < uint32(x) {
		goto f
	}
	o = x
g:
	if d == 1 {
		D = o
		E = 32688
		goto h
	}
	e = o
	i = 0
i:
	y = b + i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(ae)
	z = e + 1
	if z < e {
		goto j
	}
	A = z
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(b+A)+4)) = uint8(af)
	B = e + 2
	if B < e {
		goto l
	}
	p = B
m:
	C = i + 2
	if d&2147483646 != C {
		e = p
		i = C
		goto i
	}
	if d&1 == 0 {
		goto b
	}
	D = p
	E = i + 32690
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+E)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+D)+4)) = uint8(ag)
b:
	F = 0
	if F < d {
		goto n
	}
	j = F
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(an))))
	q = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[102])))
	r = *(*int32)(unsafe.Add(a, uint32(b+q)))
	if r < 1 {
		goto p
	}
	G = 2147483647
	if uint32(q) < uint32(G) {
		goto q
	}
	s = G
r:
	H = j + c
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto s
	}
	J = I
t:
	k = J
	t = s
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+4+t))))
	*(*uint8)(unsafe.Add(a, uint32(b+k)+4)) = uint8(ai)
	K = k + 1
	if K < k {
		goto v
	}
	L = K
w:
	N = t + 1
	if N < s+r {
		k = L
		t = N
		goto u
	}
p:
	O = r + j
	P = 0
	if P < O {
		goto x
	}
	l = P
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if g < 1 {
		goto c
	}
	Q = l + c
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto z
	}
	u = R
A:
	if g == 1 {
		X = u
		Y = 32704
		goto B
	}
	f = u
	n = 0
C:
	S = b + n
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(aj)
	T = f + 1
	if T < f {
		goto D
	}
	U = T
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(b+U)+4)) = uint8(ak)
	V = f + 2
	if V < f {
		goto F
	}
	v = V
G:
	W = n + 2
	if g&2147483646 != W {
		f = v
		n = W
		goto C
	}
	if g&1 == 0 {
		goto c
	}
	X = v
	Y = n + 32706
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+X)+4)) = uint8(al)
c:
	Z = g + l
	aa = 0
	if aa < Z {
		goto H
	}
	ab = aa
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	return
e:
	Fn2501(m, 42, 32624)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	o = c
	goto g
j:
	A = 2147483647
	goto k
l:
	p = 2147483647
	goto m
n:
	j = d
	goto o
q:
	s = q
	goto r
s:
	J = H
	goto t
v:
	L = 2147483647
	goto w
x:
	l = O
	goto y
z:
	u = Q
	goto A
D:
	U = 2147483647
	goto E
F:
	v = 2147483647
	goto G
H:
	ab = Z
	goto I
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cc = *(*float64)(unsafe.Add(a, _consts[106]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[107]))
	ac = bb + 2
	H = *(*int32)(unsafe.Add(a, _consts[108]))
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
	bd = Fn2503(m, e, 0)
	a = m.M
	n = bd
a:
	af = 2147483647
	if uint32(n) < uint32(af) {
		goto v
	}
	J = af
w:
	aW = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto f
	}
	bl = 0
	ag = *(*int32)(unsafe.Add(a, _consts[107]))
	if ag == bl {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ah+J, ah+base.I32_trunc_sat_f64_u(aW), ag)
f:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	bm = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, _consts[108])) = e
p:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	o = ai + 2
	*(*int32)(unsafe.Add(a, _consts[107])) = o
	cd = *(*float64)(unsafe.Add(a, _consts[109]))
	*(*uint16)(unsafe.Add(a, uint32(ai+(c+base.I32_trunc_sat_f64_u(cd))))) = uint16(ab)
	bo = *(*int32)(unsafe.Add(a, _consts[107]))
	aj = bo + 32
	K = *(*int32)(unsafe.Add(a, _consts[108]))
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
	bq = Fn2503(m, f, 0)
	a = m.M
	p = bq
b:
	am = 2147483647
	if uint32(p) < uint32(am) {
		goto D
	}
	N = am
E:
	aX = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto h
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[107]))
	if an == by {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ao+N, ao+base.I32_trunc_sat_f64_u(aX), an)
h:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	bz = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, _consts[108])) = f
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	bA = 0
	ce = *(*float64)(unsafe.Add(a, _consts[109]))
	A = c + base.I32_trunc_sat_f64_u(ce) + o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(A))) = F
	bB = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = bB + 32
	if l2 < 1 {
		goto F
	}
	B = l1
G:
	cf = *(*float64)(unsafe.Add(a, _consts[106]))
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
	cg = *(*float64)(unsafe.Add(a, _consts[109]))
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
	ch = *(*float64)(unsafe.Add(a, _consts[109]))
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
	ci = *(*float64)(unsafe.Add(a, _consts[109]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[107]))
	aG = bJ + 4
	P = *(*int32)(unsafe.Add(a, _consts[108]))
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
	bL = Fn2503(m, g, 0)
	a = m.M
	s = bL
c:
	aJ = 2147483647
	if uint32(s) < uint32(aJ) {
		goto Y
	}
	R = aJ
Z:
	aY = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto k
	}
	bT = 0
	aK = *(*int32)(unsafe.Add(a, _consts[107]))
	if aK == bT {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aL+R, aL+base.I32_trunc_sat_f64_u(aY), aK)
k:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(R)
	*(*int32)(unsafe.Add(a, _consts[108])) = g
S:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	bV = 0
	cj = *(*float64)(unsafe.Add(a, _consts[109]))
	bW = *(*int32)(unsafe.Add(a, _consts[107]))
	aM = 256
	if aM < d {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj)+bW))) = aN
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aO + 4
	aP = aO + 8
	S = *(*int32)(unsafe.Add(a, _consts[108]))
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
	bZ = Fn2503(m, h, 0)
	a = m.M
	t = bZ
d:
	aS = 2147483647
	if uint32(t) < uint32(aS) {
		goto ai
	}
	U = aS
aj:
	aZ = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto m
	}
	b7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[107]))
	if aT == b7 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aU+U, aU+base.I32_trunc_sat_f64_u(aZ), aT)
m:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	b8 = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[108])) = h
ac:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	b9 = 0
	ck = *(*float64)(unsafe.Add(a, _consts[109]))
	ca = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck)+ca))) = C
	cb = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = cb + 4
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
	bc = Fn2490(m, u)
	a = m.M
	ad = bc
	goto s
q:
	u = base.F64_convert_i32_s(H)
	goto r
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[68]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[21]))))
	I = ae * 12
	i = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	if uint32(be) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22]))) = i + y
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bk = Fn2503(m, y, 0)
	a = m.M
	n = bk
	goto a
v:
	J = n
	goto w
g:
	bp = Fn2490(m, v)
	a = m.M
	ak = bp
	goto A
y:
	v = base.F64_convert_i32_s(K)
	goto z
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[68]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[21]))))
	L = al * 12
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	if uint32(br) <= uint32(j) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22]))) = j + z
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bx = Fn2503(m, z, 0)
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
	bK = Fn2490(m, w)
	a = m.M
	aH = bK
	goto V
T:
	w = base.F64_convert_i32_s(P)
	goto U
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[68]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[21]))))
	Q = aI * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	if uint32(bM) <= uint32(k) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22]))) = k + D
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bS = Fn2503(m, D, 0)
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
	bY = Fn2490(m, x)
	a = m.M
	aQ = bY
	goto af
ad:
	x = base.F64_convert_i32_s(S)
	goto ae
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[68]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[21]))))
	T = aR * 12
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	if uint32(b0) <= uint32(l) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))) = l + E
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	b6 = Fn2503(m, E, 0)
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
func Fn1198(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1 <= j {
		goto c
	}
	J = float64(0)
	E = 0
d:
	*(*int64)(unsafe.Add(a, _consts[112])) = 2
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[113])) = J
	*(*int32)(unsafe.Add(a, _consts[114])) = E
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	m.G0 = i + 32
	return
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, _consts[115]))
	e = P + base.I32_trunc_sat_f64_u(aa)
	ab = *(*float64)(unsafe.Add(a, _consts[116]))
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
	L = 4665368574141923328
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = L
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	Fn1174(m, u, i)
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
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1121(m, b+128, b+16, b)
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
	Fn1086(m, b+128, b+80, b+64)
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
	Fn1121(m, b+128, b+112, b+96)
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
	Fn1121(m, b+128, b+48, b+32)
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
	Fn2501(m, 42, 7376)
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
func Fn1310(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[117]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[117])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675964567698800640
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
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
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
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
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
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[118]))
	if E != 0 {
		goto e
	}
	F = Fn1309(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678141600721797120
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
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[117]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1318(m *base.Module) int32 {
	b := m.M
	var x, a, e, y, z, c, A, d, f, g, h, B, C, D, E, F int32
	var G, H, I, i int32
	var j, k, l, n, o, J, p, q, r, s, K, L, t, u, N, O int64
	var P, Q, v, w, R, S, T, U int64
	_ = F
	x = m.G0
	a = x - 336
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[119]))
	if e != 0 {
		i = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	c = Fn2481(m, z, 7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = y + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474979856384
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[119])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(c)
	j = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	k = 4678214168489230336
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	Fn1312(m, a+272, a+176, a+160, a+144, 10)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	r = 4678215268000858112
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	Fn1312(m, a+272, a+128, a+112, a+96, 10)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	N = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	P = *(*int64)(unsafe.Add(b, _consts[121]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Q = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Q
	Fn1312(m, a+272, a+80, a+64, a+48, 2)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[123]))
	if E != 0 {
		goto e
	}
	F = Fn1317(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = v
	w = 4678144899256680448
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = w
	R = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn1312(m, a+272, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[119]))
	i = I
b:
	m.G0 = a + 336
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1332(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[124]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[124])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675975562815078400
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
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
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
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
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
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[125]))
	if E != 0 {
		goto e
	}
	F = Fn1331(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678154794861330432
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
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[124]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1334(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[126]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[126])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675970065256939520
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
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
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
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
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
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[127]))
	if E != 0 {
		goto e
	}
	F = Fn1333(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678155894372958208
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
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[126]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1345(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[128]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[128])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675973363791822848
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
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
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
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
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
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[129]))
	if E != 0 {
		goto e
	}
	F = Fn1344(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678161391931097088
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
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[128]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1347(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[130]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[130])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675967866233683968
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
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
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
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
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
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[131]))
	if E != 0 {
		goto e
	}
	F = Fn1346(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678162491442724864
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
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[130]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, x, y, z, A, B, h, n, o, p, C, e, i, q, D, E int64
	var r, s, F, G, H, I, J, K int64
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var j, t, ab int32
	var u, c, d, f, g, k, v, w, ac, ad float64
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
	P = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	Q = Fn2481(m, P, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	f = u
	e = 0
	g = float64(0)
c:
	k = f
	i = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
e:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(k)))) = i
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
b:
	m.G0 = b + 144
	return
f:
	Fn2501(m, 42, 2504)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	U = Fn2481(m, T, 5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	d = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	n = h + -1
	if 3 < uint64(n) {
		f = d
		e = h
		g = c
		goto c
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		f = d
		e = h
		g = c
		goto c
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
a:
	return
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn982(m, b+128, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		f = d
		e = 4
		g = c
		goto c
	}
n:
	C = Fn2603(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = d
	i = C
	goto e
l:
	p = 9221120237041090560
	goto m
d:
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ac) == 57680 {
		goto b
	}
	r = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1139(m, b+128, b+48, b+32, 132808088)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j&-129 == 67 {
		goto b
	}
	if j < 6 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != t) == t {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1148(m, b+96, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	if q == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Z = Fn2487(m, b+64)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	au = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(au^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn987(m, b+112, b+96, b+80, b+64)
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
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(c) >> 5)
	x = aa + w&134217472 + w&224
	aI = *(*int64)(unsafe.Add(a, uint32(x)))
	aJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(aJ^-1) == 0 {
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
p:
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn2501(m, 42, 3768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 3712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[134]))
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
	U = Fn1376(m, b+48)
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
	s = Fn1377(m, b+32, b+16, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[134]))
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
func Fn1437(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = *(*int64)(unsafe.Add(a, _consts[136]))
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
	T = Fn1376(m, b+176)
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
	i = Fn1377(m, b+160, b+144, b+128)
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
	z = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn1395(m, l0, b+112, b+96)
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
	Fn982(m, b+272, b+192)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return
g:
	Fn2501(m, 42, 7704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 3984)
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
	Fn1371(m, b+240, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[135]))
	if Z != 12 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn987(m, b+272, b+32, b+16, b)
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
func Fn1448(m *base.Module, l0 float64) float64 {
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
func Fn1509(m *base.Module, l0 int32) int32 {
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
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	if aL != 0 {
		goto j
	}
	Fn2505(m)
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[68]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[21]))))
	N = af * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	if uint32(aY) <= uint32(i) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22]))) = i + x
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bt = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bt) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[85]))
	aX = Fn2475(m, aW, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22]))) = h + w
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bp = *(*int64)(unsafe.Add(a, _consts[86]))
	bq = *(*int64)(unsafe.Add(a, _consts[87]))
	ar = bp + bq
	V = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	br = *(*int64)(unsafe.Add(a, _consts[89]))
	if br < 51 {
		X = V
		goto E
	}
	bs = *(*int64)(unsafe.Add(a, _consts[90]))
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
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2524(m, ar)
	a = m.M
P:
	if uint32(n) < 8193 {
		goto Q
	}
	aN = Fn2525(m, n, 0)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[68]))))
	aO = Fn2523(m, J)
	a = m.M
	if aO == 0 {
		goto C
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[21]))))
	K = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a3 != 0 {
		goto R
	}
	Fn2505(m)
	a = m.M
	goto g
S:
	p = Q
	goto a
T:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	by = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(by) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[85]))
	bf = Fn2475(m, be, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22]))) = k + y
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bu = *(*int64)(unsafe.Add(a, _consts[86]))
	bv = *(*int64)(unsafe.Add(a, _consts[87]))
	aA = bu + bv
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	bw = *(*int64)(unsafe.Add(a, _consts[89]))
	if bw < 51 {
		aa = Y
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, _consts[90]))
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
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2524(m, aA)
	a = m.M
ag:
	if uint32(o) < 8193 {
		goto ah
	}
	a5 = Fn2525(m, o, 0)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[68]))))
	a6 = Fn2523(m, O)
	a = m.M
	if a6 == 0 {
		goto T
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[21]))))
	P = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	if uint32(a7) <= uint32(k) {
		o = y
		goto g
	}
	goto U
v:
	q = p
	goto w
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1526(m, l0, b+16, b, l3)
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
	C = *(*int32)(unsafe.Add(a, _consts[137]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[138]))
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
	af = *(*int32)(unsafe.Add(a, _consts[138]))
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
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1121(m, b+64, b+16, b)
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
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, i, j, n, k, l, e, K, L, N, r, O, P, Q, s int32
	var t, R, S, u, v, w, x, y, T, z, A int32
	var U, V, B, C, o, p, D, q, f float64
	var W, c, E, X, Y, d, F, g, G, Z, h, H, I int64
	_, _ = R, S
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = Fn2607(m, b+16, b)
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
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn2607(m, b+80, b+64)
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
	Fn1590(m, b+112, b+16, b)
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
	Fn1121(m, b+128, b+48, b+32)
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
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, s, f, k, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, g int64
	var L, b, N, l, n, d, o, p, h, O, P, Q, q, R, S, T int32
	var U, V int32
	var e, W, X, r, Y, i float64
	j = 0
	L = m.G0
	b = L - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if l == 195 {
		goto d
	}
i:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1121(m, b+160, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = Y
	g = K
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 176
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn1086(m, b+160, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn1121(m, b+160, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_u(e)
k:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(W)
	h = o + p
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(O) <= uint32(d) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(P) <= uint32(d) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int64)(unsafe.Add(a, uint32(o+Q+d<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	i = base.F64_reinterpret_i64(c)
	g = 1
	goto e
f:
	if base.F64_gt(e, float64(0)) != 0 {
		goto m
	}
	n = 0
n:
	d = n
	goto k
m:
	n = -1
	goto n
g:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1121(m, b+160, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn1583(m, b+160, b+32, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	if c&4398046511104 == 0 {
		goto o
	}
	q = b + 160
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = X
	f = s
p:
	if base.I32_wrap_i64(f) != 0 {
		i = r
		g = f
		goto e
	}
	goto c
o:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	f = int64(uint64(c)>>43) & 255
	goto p
a:
	return
}
func Fn1684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, h, l, n, o, p, q, r, i, j, s, t, u, d, v int32
	var w int32
	var e, f, x, y, z, A, g, B, C, D, E, F, G, H, I, J int64
	var K, L, N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	k = m.G0
	b = k - 352
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto d
	}
	if h != 67 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1110(m, l0, b+176, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 352
	return
f:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	w = Fn2475(m, v, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, b+288, b+128, 119728, 1482416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if p == 6 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1681(m, b+240, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1073(m, l0, b+224, b+208, b+192)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(U)
	j = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if 1843 <= uint32(j) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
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
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[139])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, f, g, t, u int32
	var v, d, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, c, P, Q, R, S int64
	var T float64
	_ = x
	h = m.G0
	b = h - 304
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -51 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn2612(m, b+224, b+112, 4208, 1482848)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if q == 6 {
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn1692(m, b+208, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 304
	return
j:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	x = Fn2475(m, w, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	Fn1500(m, l0, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn1499(m, l0, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn1498(m, l0, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	Fn1487(m, l0, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn1494(m, l0, b+128)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(T)
	g = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if 1843 <= uint32(g) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[139])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, f, j, k, l, n, o, p, g, h, q, r, s, d, t int32
	var u int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, Z int64
	var aa float64
	_ = u
	i = m.G0
	b = i - 320
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	Fn1624(m, l0, b+192, b+176, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn2612(m, b+272, b+144, 119744, 1482920)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if n == 6 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1688(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn1461(m, l0, b+240, b+224, b+208)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(aa)
	h = *(*int32)(unsafe.Add(a, uint32(p+g)))
	if 1843 <= uint32(h) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[139])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, h, l, n, o, p, q, r, i, j, s, t, u, d, v int32
	var w int32
	var e, f, x, y, z, A, g, B, C, D, E, F, G, H, I, J int64
	var K, L, N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	k = m.G0
	b = k - 352
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto d
	}
	if h != 67 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1035(m, l0, b+176, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 352
	return
f:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	w = Fn2475(m, v, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, b+288, b+128, 119872, 1483784)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if p == 6 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1681(m, b+240, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn994(m, l0, b+224, b+208, b+192)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(U)
	j = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if 1843 <= uint32(j) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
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
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[139])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, h, l, n, o, p, q, r, i, j, s, t, u, d, v int32
	var w int32
	var e, f, x, y, z, A, g, B, C, D, E, F, G, H, I, J int64
	var K, L, N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	k = m.G0
	b = k - 352
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto d
	}
	if h != 67 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1104(m, l0, b+176, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 352
	return
f:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	w = Fn2475(m, v, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, b+288, b+128, 119920, 1484144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if p == 6 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1681(m, b+240, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1070(m, l0, b+224, b+208, b+192)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(U)
	j = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if 1843 <= uint32(j) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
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
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[139])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1717(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E, F, G, H, I int32
	var c, d, e, f float64
	var l, n, o, p, J, h, q, r, s, t, K, i, u, v, w, x int64
	var L, j, y, z, A, B, N, k, C, g, O, P, Q int64
	D = m.G0
	b = D - 112
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = l + -1
	if 3 < uint64(n) {
		goto b
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto k
	}
	p = o
l:
	h = p
f:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto c
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto m
	}
	s = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(s) {
		goto n
	}
	t = s
o:
	i = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto d
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto p
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto q
	}
	x = w
r:
	j = x
h:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto e
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto s
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	B = A
u:
	k = B
i:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn1718(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = b + 112
	return
b:
	h = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
j:
	if base.F64_ge(c, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	J = Fn2603(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = J
	goto f
k:
	p = 9221120237041090560
	goto l
a:
	return
c:
	i = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
m:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	K = Fn2603(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = K
	goto g
n:
	t = 9221120237041090560
	goto o
d:
	j = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
p:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	L = Fn2603(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = L
	goto h
q:
	x = 9221120237041090560
	goto r
e:
	k = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
y:
	N = Fn2603(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = N
	goto i
t:
	B = 9221120237041090560
	goto u
}
func Fn2301(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn141(m, l0, f, a+240, a+224, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 432
	return
}
func Fn2303(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 368
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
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
	Fn87(m, l0, f, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 368
	return
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J int32
	var c, d, e, f float64
	var l, n, o, p, K, h, q, r, s, t, L, i, u, v, w, x int64
	var N, j, y, z, A, B, O, k, g, P, Q, R, S int64
	C = m.G0
	b = C - 96
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 33 {
		goto j
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = l + -1
	if 3 < uint64(n) {
		goto b
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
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
	h = p
f:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto c
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	s = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(s) {
		goto o
	}
	t = s
p:
	i = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto d
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto r
	}
	x = w
s:
	j = x
h:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto e
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto t
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto u
	}
	B = A
v:
	k = B
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1718(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = b + 96
	return
j:
	Fn2501(m, 42, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	K = Fn2603(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = K
	goto f
l:
	p = 9221120237041090560
	goto m
a:
	return
c:
	i = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
n:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	L = Fn2603(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = L
	goto g
o:
	t = 9221120237041090560
	goto p
d:
	j = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	N = Fn2603(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = N
	goto h
r:
	x = 9221120237041090560
	goto s
e:
	k = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
z:
	O = Fn2603(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = O
	goto i
u:
	B = 9221120237041090560
	goto v
}
func Fn2495(m *base.Module, l0 float64, l1 int32) float64 {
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
	bu = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_ge(l0, bu) == aC {
		goto h
	}
	aE = 0
	bv = *(*float64)(unsafe.Add(a, _consts[142]))
	if base.F64_lt(l0, bv) == aE {
		goto h
	}
	if l1 == 0 {
		goto j
	}
	aF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
j:
	bw = *(*float64)(unsafe.Add(a, _consts[147]))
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
	S = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < S {
		h = S
		goto b
	}
	z = 1
	o = Fn2451(m, 16784526)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = z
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
	A = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aI == 47 {
		goto l
	}
	U = 16784293
m:
	if A != 0 {
		goto n
	}
	W = 16784301
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = c + 16
	aK = Fn2466(m, X, 1024, U, c)
	a = m.M
	p = Fn1653(m, X, 16784503)
	a = m.M
	if p == 0 {
		goto e
	}
	Y = 4
	aL = Fn2467(m, c+12, 1, Y, p)
	a = m.M
	if aL != Y {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 1718180436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
p:
	aQ = Fn1672(m, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, P, Z, b+72, b+76, Z, b+80)
	a = m.M
	bB = int64(*(*int32)(unsafe.Add(a, uint32(C)+36)))
	aS = Fn2469(m, P+bB, C)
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
	ae = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < ae {
		j = ae
		goto c
	}
	E = 1
	s = Fn2451(m, 16784526)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = E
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
	F = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aZ == 47 {
		goto w
	}
	ag = 16784293
x:
	if F != 0 {
		goto y
	}
	ai = 16784301
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a1 = Fn2466(m, aj, 1024, ag, d)
	a = m.M
	t = Fn1653(m, aj, 16784503)
	a = m.M
	if t == 0 {
		goto f
	}
	ak = 4
	a2 = Fn2467(m, d+12, 1, ak, t)
	a = m.M
	if a2 != ak {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
A:
	a7 = Fn1672(m, t)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, Q, al, b+72, b+76, al, b+80)
	a = m.M
	bC = int64(*(*int32)(unsafe.Add(a, uint32(H)+36)))
	a9 = Fn2469(m, Q+bC, H)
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
	*(*float64)(unsafe.Add(a, _consts[140])) = y
	*(*float64)(unsafe.Add(a, _consts[147])) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[146])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[145])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[144])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[143])) = bG
	*(*float64)(unsafe.Add(a, _consts[142])) = base.F64_add(y, float64(3.6e+06))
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
	D = 16784919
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
	U = 16784277
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aJ != 0 {
		goto K
	}
	V = 16784301
L:
	W = V
	goto o
K:
	V = A
	goto L
e:
	aN = Fn884(m, g, 44)
	a = m.M
	if aN != 0 {
		B = 0
		goto M
	}
	aO = Fn884(m, g, 47)
	a = m.M
	B = base.B2i32(aO == 0)
M:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = B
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
	ag = 16784277
	goto x
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a0 != 0 {
		goto N
	}
	ah = 16784301
O:
	ai = ah
	goto z
N:
	ah = F
	goto O
f:
	a4 = Fn884(m, i, 44)
	a = m.M
	if a4 != 0 {
		G = 0
		goto P
	}
	a5 = Fn884(m, i, 47)
	a = m.M
	G = base.B2i32(a5 == 0)
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = G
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
	an = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < an {
		l = an
		goto d
	}
	I = 1
	u = Fn2451(m, 16784526)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = I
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
	J = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf == 47 {
		goto R
	}
	ap = 16784293
S:
	if J != 0 {
		goto T
	}
	ar = 16784301
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bh = Fn2466(m, as, 1024, ap, e)
	a = m.M
	v = Fn1653(m, as, 16784503)
	a = m.M
	if v == 0 {
		goto g
	}
	at = 4
	bi = Fn2467(m, e+12, 1, at, v)
	a = m.M
	if bi != at {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bj != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
V:
	bn = Fn1672(m, v)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, R, au, b+72, b+76, au, b+80)
	a = m.M
	bL = int64(*(*int32)(unsafe.Add(a, uint32(L)+36)))
	bp = Fn2469(m, R+bL, L)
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
	N = 16784919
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
	ap = 16784277
	goto S
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bg != 0 {
		goto ah
	}
	aq = 16784301
ai:
	ar = aq
	goto U
ah:
	aq = J
	goto ai
g:
	bk = Fn884(m, k, 44)
	a = m.M
	if bk != 0 {
		K = 0
		goto aj
	}
	bl = Fn884(m, k, 47)
	a = m.M
	K = base.B2i32(bl == 0)
aj:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = K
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
func Fn2496(m *base.Module, l0 float64, l1 int32) float64 {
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
	b3 = Fn2495(m, l0, 0)
	a = m.M
	i = b3
a:
	m.G0 = b + 64
	return i
o:
	aU = 0
	b4 = *(*float64)(unsafe.Add(a, _consts[148]))
	if base.F64_ge(l0, b4) == aU {
		goto p
	}
	aV = 0
	b5 = *(*float64)(unsafe.Add(a, _consts[149]))
	if base.F64_lt(l0, b5) != aV {
		b6 = *(*float64)(unsafe.Add(a, _consts[150]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < ae {
		n = ae
		goto b
	}
	D = 1
	v = Fn2451(m, 16784526)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = D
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
	E = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 47 {
		goto r
	}
	ag = 16784293
s:
	if E != 0 {
		goto t
	}
	ai = 16784301
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a0 = Fn2466(m, aj, 1024, ag, d)
	a = m.M
	w = Fn1653(m, aj, 16784503)
	a = m.M
	if w == 0 {
		goto f
	}
	ak = 4
	a1 = Fn2467(m, d+12, 1, ak, w)
	a = m.M
	if a1 != ak {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
v:
	a6 = Fn1672(m, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, aa, al, b+40, b+44, al, b+48)
	a = m.M
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(G)+36)))
	a8 = Fn2469(m, aa+b7, G)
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
	an = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < an {
		p = an
		goto c
	}
	H = 1
	x = Fn2451(m, 16784526)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = H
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
	I = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd == 47 {
		goto z
	}
	ap = 16784293
A:
	if I != 0 {
		goto B
	}
	ar = 16784301
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bf = Fn2466(m, as, 1024, ap, e)
	a = m.M
	y = Fn1653(m, as, 16784503)
	a = m.M
	if y == 0 {
		goto g
	}
	at = 4
	bg = Fn2467(m, e+12, 1, at, y)
	a = m.M
	if bg != at {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bh != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
D:
	bl = Fn1672(m, y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, ab, au, b+40, b+44, au, b+48)
	a = m.M
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(K)+36)))
	bn = Fn2469(m, ab+b8, K)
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
	*(*float64)(unsafe.Add(a, _consts[149])) = aP
	*(*float64)(unsafe.Add(a, _consts[148])) = U
	*(*float64)(unsafe.Add(a, _consts[150])) = u
	i = u
	goto a
r:
	ag = 16784277
	goto s
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 0 {
		goto H
	}
	ah = 16784301
I:
	ai = ah
	goto u
H:
	ah = E
	goto I
f:
	a3 = Fn884(m, l, 44)
	a = m.M
	if a3 != 0 {
		F = 0
		goto J
	}
	a4 = Fn884(m, l, 47)
	a = m.M
	F = base.B2i32(a4 == 0)
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = F
	if w == a5 {
		n = F
		goto b
	}
	goto v
z:
	ap = 16784277
	goto A
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		goto K
	}
	aq = 16784301
L:
	ar = aq
	goto C
K:
	aq = I
	goto L
g:
	bi = Fn884(m, o, 44)
	a = m.M
	if bi != 0 {
		J = 0
		goto M
	}
	bj = Fn884(m, o, 47)
	a = m.M
	J = base.B2i32(bj == 0)
M:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = J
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
	aw = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < aw {
		r = aw
		goto d
	}
	L = 1
	z = Fn2451(m, 16784526)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = L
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
	N = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bt == 47 {
		goto O
	}
	ay = 16784293
P:
	if N != 0 {
		goto Q
	}
	aA = 16784301
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = f + 16
	bv = Fn2466(m, aB, 1024, ay, f)
	a = m.M
	A = Fn1653(m, aB, 16784503)
	a = m.M
	if A == 0 {
		goto h
	}
	aC = 4
	bw = Fn2467(m, f+12, 1, aC, A)
	a = m.M
	if bw != aC {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bx != 1718180436 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
S:
	bB = Fn1672(m, A)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, ac, aD, b+40, b+44, aD, b+48)
	a = m.M
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(P)+36)))
	bD = Fn2469(m, ac+b9, P)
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
	aF = *(*int32)(unsafe.Add(a, _consts[141]))
	if -1 < aF {
		t = aF
		goto e
	}
	Q = 1
	B = Fn2451(m, 16784526)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = Q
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
	R = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bI == 47 {
		goto W
	}
	aH = 16784293
X:
	if R != 0 {
		goto Y
	}
	aJ = 16784301
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	aK = g + 16
	bK = Fn2466(m, aK, 1024, aH, g)
	a = m.M
	C = Fn1653(m, aK, 16784503)
	a = m.M
	if C == 0 {
		goto i
	}
	aL = 4
	bL = Fn2467(m, g+12, 1, aL, C)
	a = m.M
	if bL != aL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bM != 1718180436 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 1
aa:
	bQ = Fn1672(m, C)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn2468(m, ad, aM, b+40, b+44, aM, b+48)
	a = m.M
	ca = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	bS = Fn2469(m, ad+ca, T)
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
	bW = Fn2493(m)
	a = m.M
	if bW == 0 {
		goto ad
	}
	bX = Fn2470(m, j+56, j+8)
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
	b0 = Fn2493(m)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	b1 = Fn2470(m, k+56, k+8)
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
	ay = 16784277
	goto P
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bu != 0 {
		goto al
	}
	az = 16784301
am:
	aA = az
	goto R
al:
	az = N
	goto am
h:
	by = Fn884(m, q, 44)
	a = m.M
	if by != 0 {
		O = 0
		goto an
	}
	bz = Fn884(m, q, 47)
	a = m.M
	O = base.B2i32(bz == 0)
an:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = O
	if A == bA {
		r = O
		goto d
	}
	goto S
W:
	aH = 16784277
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ao
	}
	aI = 16784301
ap:
	aJ = aI
	goto Z
ao:
	aI = R
	goto ap
i:
	bN = Fn884(m, s, 44)
	a = m.M
	if bN != 0 {
		S = 0
		goto aq
	}
	bO = Fn884(m, s, 47)
	a = m.M
	S = base.B2i32(bO == 0)
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = S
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
func Fn2525(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2510(m, e)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 0
	al = *(*int64)(unsafe.Add(a, _consts[86]))
	l = j & -8192
	*(*int64)(unsafe.Add(a, _consts[86])) = al + base.I64_extend_i32_u(l)
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I+b))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[134]))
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
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(N+b+f+1))) = uint8(t)
	O = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(O+h+-12))) = b
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(P+b+f+u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, _consts[134]))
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
	S = *(*int32)(unsafe.Add(a, _consts[133]))
	x = w + b
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(S+x))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(U+x*12)+8)) = b
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	d = W + b<<8&134217472
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = am | G
	an = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | G
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao & -2
	X = *(*int32)(unsafe.Add(a, _consts[24]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	B = aa + b*12
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if C&1 != 0 {
		goto m
	}
	ab = C | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(ab)
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	i = *(*int32)(unsafe.Add(a, _consts[152]))
	ad = *(*int32)(unsafe.Add(a, _consts[153]))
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
	*(*int32)(unsafe.Add(a, _consts[153])) = o
	ae = 0
	p = Fn906(m, D, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[151])) = p
	if p == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[152]))
	E = p
	q = af
n:
	*(*int32)(unsafe.Add(a, _consts[152])) = q + 1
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
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	aj = m.G0
	F = 16
	r = aj - F
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ak = Fn2460(m, ai, 16784818, c)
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
func Fn2607(m *base.Module, l0 int32, l1 int32) int32 {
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
		L = Fn2594(m, f+16, f)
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
func Fn2642(m *base.Module, l0 float64) float64 {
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
			t = Fn2641(m, l0, g)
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
