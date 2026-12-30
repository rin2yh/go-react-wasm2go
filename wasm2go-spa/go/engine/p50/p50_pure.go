package p50

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p49"
	"math"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var f, o, p, q, r, s, t, u, v, w, x, y, z, e, A, B int64
	var C, g, h, c, d, D, E, F, G, i, j, H, I, J, K, L int64
	var N, k int64
	var O, b, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var l, n, aa float64
	f = 0
	O = m.G0
	b = O - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if P == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	Fn1531(m, b+224, b+208, 4392, b+192, 1265192, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1531(m, b+288, b+176, 100040, b+160, 1265264, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn576(m, b+288, l1, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	if 1 < uint64(e+-1) {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 304
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	g = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Fn367(m, b+256, l1, b+112, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn681(m, b+256, l1, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if W != 7 {
		goto h
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto b
	}
h:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	j = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn696(m, b+272, l1, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	if e == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	T = Fn2487(m, b+128)
	a = m.M
	if T == 0 {
		goto b
	}
	goto c
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto g
}
func Fn39(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, A, B, C, i, D, E, F, G, H, j, k, l, n, o, p int64
	var I, J, q, r, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y int64
	var Z, b, s, aa, t, u, g, d, ab, ac, ad, ae, e, af, ag, f int32
	var v, w, x, y, c, ah, ai, z, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw int32
	var ax, ay float64
	h = 0
	Z = m.G0
	b = Z - 336
	m.G0 = b
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	s = b + 240
	aa = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[1]))))
	g = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if uint32(ab) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))) = d + u
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(d)>>4)))) = uint8(ad)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(e)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	f = ag + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	v = e + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto d
	}
	x = w
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = y + base.I32_trunc_sat_f64_u(ax)
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682133377686437888
	ay = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ay
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ai)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if z != 0 {
		goto f
	}
	aj = Fn2581(m, 110120)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aj)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn1456(m, b+320, b+192, 1072016, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn2612(m, b+224, b+160, 88000, 1410776)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	k = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn755(m, b+256, l1, b+144, b+128, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ao == 0 {
		goto h
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1531(m, b+288, b+80, 88040, b+64, 1409552, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1531(m, l0, b+48, 4488, b+32, 1410848, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn1531(m, b+320, b+16, 87840, b, 1410920, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 336
	return
b:
	ae = Fn2503(m, u, 7)
	a = m.M
	e = ae
	goto c
d:
	x = v
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto g
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn90(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, i, j, C, D, E, F, G, H, I, J, k, K, L, N, O int64
	var P, f, Q, l, n, R, S, T, U, o int64
	var V, b, W, X, Y, p, q, r, Z, s, t, u, aa, ab, ac, ad int32
	var ae int32
	var c, v, g, w, d, x, h, y, z, A, B, af float64
	e = 0
	V = m.G0
	b = V - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto c
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	j = 4681566579442319360
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn1139(m, b+272, b+144, b+128, 1191326280)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if E == 1 {
		p = b + 272
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn1001(m, b+192, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = b + 192
d:
	c = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H == 1 {
		s = l3
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn1001(m, b+176, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = b + 176
g:
	d = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(u & r)
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1531(m, b+224, b+80, 99392, b+64, 1243880, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	z = float64(0)
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(A, z) != 0 {
		goto j
	}
	B = z
k:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = B
	if base.F64_ne(A, float64(0)) != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn2612(m, b+256, b+48, 99416, 1243952)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto l
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto b
	}
l:
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn1531(m, b+224, b+32, 99416, b+16, 1244024, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn850(m, b+224, l1, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 288
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		q = 0
		goto m
	}
	v = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto n
	}
	w = g
o:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
m:
	r = q
	goto f
n:
	w = base.F64_add(g, v)
	goto o
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto p
	}
	x = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto q
	}
	y = h
r:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
p:
	u = t
	goto i
q:
	y = base.F64_add(h, x)
	goto r
j:
	B = float64(1)
	goto k
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, u, v, w, e, x, y, z, A, B, i, C, D, E, j, F int64
	var G, f, H, I, J, K, L, g, N, k, l, O, P, n int64
	var Q, b, R, S, c, T, U, V, W, X, o, Y, p, q, Z, aa int32
	var ab, d, ac, ad, ae, af int32
	var ag, r, ah, ai, aj, s, t float64
	h = 0
	Q = m.G0
	b = Q - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Fn2612(m, b+256, b+176, 87784, 1423304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if w != 1 {
		goto c
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(ag, float64(22)) != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	c = S + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	Fn2612(m, b+192, b+160, 69792, 1423376)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn96(m, b+224, l1, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ah
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn96(m, b+208, l1, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if W != 7 {
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = aj
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	X = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	if o == X {
		goto b
	}
	if uint32(l1) < uint32(o) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	p = int32(uint32(l1) >> 5)
	q = Y + p&134217472 + p&224
	F = *(*int64)(unsafe.Add(a, uint32(q)))
	G = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(G^-1) == 0 {
		goto b
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>9)))) = uint8(aa)
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 272
	return
a:
	return
c:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	d = ab + l1
	s = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn2612(m, b+224, b+80, 69792, 1408328)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn96(m, b+208, l1, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn2612(m, b+208, b+32, 69792, 1408400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn96(m, b+208, l1, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, u, v, w, i, d, j, k, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, l, K, L, N, O, P, Q, R, S, n int64
	var T, U, V, W, X, Y int64
	var Z, b, aa, o, e, ab, ac, c, p, g, ad, ae, af, q, ag, ah int32
	var ai, aj, ak, al, am, h int32
	var an, ao, r, s, ap, aq, ar, as float64
	f = 0
	Z = m.G0
	b = Z - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn2612(m, b+224, b+144, 98392, 1215584)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if o != 33 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	e = b + 176
	ab = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	an = *(*float64)(unsafe.Add(a, uint32(b+128)))
	g = p + base.I32_trunc_sat_f64_u(an)
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad == ab {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ae != 0 {
		goto g
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
b:
	k = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	q = base.I32_wrap_i64(k)
	if q == 33 {
		goto h
	}
	if q != 6 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
d:
	m.G0 = c + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	ag = Fn2593(m, b+112, 7560, 8)
	a = m.M
	s = base.F64_convert_i32_s(ag)
j:
	if base.F64_eq(s, float64(0)) != 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn2612(m, b+192, b+96, 98392, 1215656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn1693(m, b+208, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn2612(m, b+160, b+48, 72672, 1215728)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	if l != 1 {
		goto k
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(ap, float64(9)) != 0 {
		goto l
	}
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2612(m, b+160, b+32, 72672, 1215800)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if O != 1 {
		goto c
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(aq, float64(11)) != 0 {
		goto c
	}
l:
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
m:
	m.G0 = b + 240
	return
a:
	return
e:
	if o == 6 {
		goto n
	}
	r = float64(0)
o:
	s = r
	goto j
g:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+af)))
	if d == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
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
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto d
h:
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ao = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ao))
	goto d
n:
	r = float64(1)
	goto o
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn2612(m, b+160, b+16, 72672, 1215872)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	if n != 1 {
		goto p
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(ar, float64(9)) != 0 {
		h = l1
		goto q
	}
p:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn2612(m, b+160, b, 94816, 1215944)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	h = b + 192
q:
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	goto m
}
func Fn167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, f, r, g, s, t, u, v, w, h, x, y, i, z, A, j int64
	var k, B, C, l, D, E, n, F, G, o, H, I, p int64
	var J, a, K, L, q, N, O, P, Q, d, R, S, e, T, U, V int32
	var W, X, Y, Z float64
	c = 0
	J = m.G0
	a = J - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto d
	}
	if f != 7 {
		goto e
	}
	W = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto d
	}
e:
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[5]))
	q = L + l1
	r = int64(*(*uint8)(unsafe.Add(b, uint32(q)+928)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	X = *(*float64)(unsafe.Add(b, uint32(q)+920))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = X
	N = *(*int32)(unsafe.Add(b, _consts[10]))
	O = Fn2579(m, N+207, K)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(O)
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn1694(m, a+288, a+160, a+144, a+128)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if d < 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	i = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	Fn1127(m, a+272, a+112, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = 4681485215581863936
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	Fn1168(m, a+256, a+80, a+64)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if e < 6 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Z) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	n = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn1127(m, a+240, a+48, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	p = 4681486315093491712
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn1168(m, l0, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = a + 336
	return
d:
	Fn2501(m, 42, 68376)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = A
	goto f
c:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	goto g
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, i, d, j, k, l, n, o, p, q, r, e, s, t, u int64
	var v, w, x, y, z, A, B, f, C, D, E, F, G, H, I, J int64
	var g int64
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	c = 0
	K = m.G0
	b = K - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn2612(m, b+192, b+176, 72824, 1210040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		goto b
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	Fn2612(m, b+208, b+160, 72824, 1210112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn1531(m, b+192, b+144, 72824, b+128, 1210184, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn2612(m, b+192, b+112, 73192, 1210256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto g
	}
	if e != 7 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto c
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn2612(m, b+192, b+96, 73192, 1210328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	if R == 0 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn1531(m, b+192, b+80, 73192, b+64, 1210400, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn2612(m, b+192, b+48, 88136, 1210472)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto i
	}
	if f != 7 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto d
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn2612(m, b+192, b+32, 88136, 1210544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	if V == 0 {
		goto j
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1531(m, b+192, b+16, 88136, b, 1210616, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 224
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, f, r, g, s, t, u, v, w, h, x, y, i, z, A, j int64
	var k, B, C, l, D, E, n, F, G, o, H, I, p int64
	var J, a, K, L, q, N, O, P, Q, d, R, S, e, T, U, V int32
	var W, X, Y, Z float64
	c = 0
	J = m.G0
	a = J - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto d
	}
	if f != 7 {
		goto e
	}
	W = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto d
	}
e:
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[5]))
	q = L + l1
	r = int64(*(*uint8)(unsafe.Add(b, uint32(q)+928)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	X = *(*float64)(unsafe.Add(b, uint32(q)+920))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = X
	N = *(*int32)(unsafe.Add(b, _consts[10]))
	O = Fn2579(m, N+207, K)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(O)
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn1694(m, a+288, a+160, a+144, a+128)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if d < 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	i = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	Fn1127(m, a+272, a+112, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = 4681495111186513920
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	Fn1168(m, a+256, a+80, a+64)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if e < 6 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Z) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	n = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn1127(m, a+240, a+48, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	p = 4681472571198144512
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn1168(m, l0, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = a + 336
	return
d:
	Fn2501(m, 42, 68376)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = A
	goto f
c:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	goto g
}
func Fn248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, d, e, h, F, G, i, H, I int32
	var j, J, k, l, K, L int32
	var n, o, N, O, f, P, Q, R, S, p, q, r, T, U, V, W int64
	var X, Y int64
	var Z, s, t, u, g, v, w, x, c float64
	y = m.G0
	b = y - 176
	m.G0 = b
	n = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1510(m, b+144, b+96, -199021106)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn2612(m, b+128, b+80, 89272, 1142288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(f+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	i = G + l1
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = 0
	x = float64(0)
h:
	I = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == I {
		goto f
	}
	if uint32(l1) < uint32(j) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	k = int32(uint32(l1) >> 5)
	l = J + k&134217472 + k&224
	X = *(*int64)(unsafe.Add(a, uint32(l)))
	Y = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if X&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Y^-1) == 0 {
		goto f
	}
i:
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(l1)>>9)))) = uint8(L)
f:
	c = x
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 176
	return
c:
	return
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2612(m, b+160, b+48, 68448, 1142360)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	D = Fn2593(m, b+32, 89816, 8)
	a = m.M
	if D == 0 {
		goto d
	}
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	d = E + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	v = *(*float64)(unsafe.Add(a, uint32(b)+128))
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r != 1 {
		goto j
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(v, g) != 0 {
		goto a
	}
	c = float64(0)
	goto b
g:
	if f == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	B = Fn2487(m, b+64)
	a = m.M
	if B == 0 {
		goto d
	}
	goto e
a:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = Z
	w = float64(1)
	if uint32(base.I32_wrap_i64(f)) <= 2 {
		c = w
		goto b
	}
	x = w
	goto h
j:
	h = base.I32_wrap_i64(r)
	if h&-129 != 67 {
		goto k
	}
	if e&127 == 67 {
		goto l
	}
k:
	if h != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(g) {
		goto a
	}
	c = float64(0)
	goto b
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	F = Fn2594(m, b+16, b)
	a = m.M
	if F == 0 {
		goto a
	}
	c = float64(0)
	goto b
}
func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, o, N, O, p, P, Q, q, R, S, T, r, s, U, V, W int64
	var X, t, Y, Z, u, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, b, e, v, w, k, f, ak, al, am, an, c, ao, x, ap, y int32
	var aq, l, ar, z, as, A, B, at, au, av, aw, ax, C, ay, D, E int32
	var n, g, az, aA, aB, aC, h, aD, aE, i, F, G, H, j, aF, I int32
	var aG, aH, aI, aJ, aK, aL, J, aM, aN int32
	var aO, aP, aQ, K, L, aR float64
	d = 0
	aj = m.G0
	b = aj - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[1]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	if uint32(ak) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))) = f + w
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	am = 37
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(f)>>4)))) = uint8(am)
	c = f
f:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = l1
	x = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	y = ap + c + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(x)
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aq+c)+4)) = 1
	l = e + c
	aO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = aO
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto b
	}
	ar = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == ar {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	A = int32(uint32(c) >> 5)
	B = as + A&134217472 + A&224
	N = *(*int64)(unsafe.Add(a, uint32(B)))
	O = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(O^-1) == 0 {
		goto b
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(c)>>9)))) = uint8(au)
b:
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = Fn2579(m, av+889, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aw)
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = b + 224
	ay = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[1]))))
	n = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(az) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = g + E
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(g)>>4)))) = uint8(aB)
	h = g
i:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(h)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	i = aE + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	F = h + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto j
	}
	H = G
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = e + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = aP
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aF)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if I != 0 {
		goto l
	}
	aG = Fn2581(m, 106840)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aG)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn1456(m, b+176, b+144, 1069496, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	s = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1140(m, b+176, b+112, b+96, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
o:
	m.G0 = b + 256
	return
e:
	an = Fn2503(m, w, 37)
	a = m.M
	c = an
	goto f
a:
	return
h:
	aC = Fn2503(m, E, 7)
	a = m.M
	h = aC
	goto i
j:
	H = F
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(I)
	goto m
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	J = e + aL
	u = int64(*(*uint8)(unsafe.Add(a, uint32(J)+256)))
	aR = *(*float64)(unsafe.Add(a, uint32(J)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn2612(m, b+208, b+48, 70032, 1318544)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1682(m, l0, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto o
n:
	if t == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aK = Fn2487(m, b+64)
	a = m.M
	if aK == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, u, v, w, x, y, z, c, A, B, C, D, E, n int64
	var F, G, H, o, I, p, J, K, L, N, O, P, Q, R, S, T int64
	var U, V int64
	var W, b, X, Y, d, e, f, Z, aa, ab, ac, ad, ae, g, h, i int32
	var af, ag, q, r, ah, ai, s, t, aj float64
	j = 0
	W = m.G0
	b = W - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X != 7 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto j
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	d = b + 128
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 0 {
		f = d
		goto k
	}
e:
	f = b + 112
k:
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
c:
	m.G0 = b + 192
	return
a:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn2612(m, b+176, b+96, 4488, 1168928)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
	if 1 < uint64(c+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto f
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto o
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto i
	}
	if h&2147483519 == 67 {
		goto i
	}
	aj = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		i = g
		goto p
	}
i:
	i = b
p:
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	return
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2612(m, b+144, b+64, 87784, 1168784)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	if n != 1 {
		goto q
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(ah, float64(5)) != 0 {
		goto b
	}
q:
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn2612(m, b+144, b+48, 87784, 1168856)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	if o != 1 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(ai, float64(27)) != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aa = Fn2487(m, b+80)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto f
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	goto n
m:
	if p == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	ad = Fn2487(m, b+32)
	a = m.M
	if ad == 0 {
		goto h
	}
	goto g
o:
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, y, W, X, z, e, A, B, Y, Z, aa, ab, ac, C, r int64
	var ad, ae, D, af, ag, ah, ai, f, aj, ak, al, am, an, k, ao, ap int64
	var E, g, F, G, aq, ar, as, at, au, H, l int64
	var av, b, s, i, aw, ax, c, I, t, ay, az, aA, J, aB, aC, p int32
	var u, aD, aE, aF, aG, K, j, aH, aI, d, L, v, aJ, aK, aL, N int32
	var aM, O int32
	var aN, aO, aP, P, n, Q, aQ, aR, h, R, aS, q, aT, aU, S, T float64
	var U, V, o float64
	w = 0
	av = m.G0
	b = av - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 7
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if y != x {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
	l = x
	o = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 208
	return
e:
	s = base.I32_wrap_i64(y)
	if s != 33 {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	i = b + 160
	aw = 0
	ax = m.G0
	c = ax - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*float64)(unsafe.Add(a, uint32(b+128)))
	t = I + base.I32_trunc_sat_f64_u(aO)
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if ay == aw {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if az != 0 {
		goto n
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	J = base.I32_wrap_i64(B)
	if J == 33 {
		goto o
	}
	if J != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
f:
	m.G0 = c + 48
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	aB = Fn2593(m, b+112, 7576, 6)
	a = m.M
	if aB == 0 {
		l = 7
		o = float64(0)
		goto a
	}
q:
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	p = aC + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = n
	r = base.I64_extend_i32_u(u) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	if 1 < uint32((u+-1)&255) {
		goto r
	}
	Q = float64(0)
	if base.F64_gt(n, Q)|base.F64_lt(n, Q) == 1 {
		goto g
	}
	f = r
	h = n
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	if 1 < uint64(f+-1) {
		goto s
	}
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto c
	}
	k = f
	q = h
i:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l2))) = q
	K = base.I32_wrap_i64(k)
	if K != 33 {
		goto t
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	j = b + 144
	aH = 0
	aI = m.G0
	d = aI - 48
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*float64)(unsafe.Add(a, uint32(b+16)))
	v = L + base.I32_trunc_sat_f64_u(aT)
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ == aH {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aK != 0 {
		goto v
	}
u:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = E
d:
	G = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	N = base.I32_wrap_i64(G)
	if N == 33 {
		goto w
	}
	if N != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
j:
	m.G0 = d + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	aM = Fn2593(m, b, 7560, 8)
	a = m.M
	T = base.F64_convert_i32_s(aM)
y:
	U = float64(0)
	O = base.F64_ne(T, U)
	if O != 0 {
		goto z
	}
	V = U
A:
	if O != 0 {
		goto B
	}
	H = 7
C:
	l = H
	o = V
	goto a
l:
	C = 7
	P = float64(0)
	if uint32(s&-5) < 3 {
		l = C
		o = P
		goto a
	}
	if s&-129 == 67 {
		l = C
		o = P
		goto a
	}
	goto q
n:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(I+aA)))
	if e == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto f
o:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aP = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aP))
	goto f
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn2612(m, b+176, b+32, 68520, 1078064)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = an
	q = aS
	goto i
g:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	aQ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aQ
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn1683(m, b+192, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = ai
	h = aR
	goto h
r:
	if u&255 == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	aD = Fn2487(m, b+96)
	a = m.M
	if aD == 0 {
		f = r
		h = n
		goto h
	}
	goto g
k:
	return
s:
	if f == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	aF = Fn2487(m, b+48)
	a = m.M
	if aF != 0 {
		k = f
		q = h
		goto i
	}
	goto c
t:
	if K == 6 {
		goto D
	}
	S = float64(0)
E:
	T = S
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(L+aL)))
	if g == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = F
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto j
w:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	aU = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	goto j
D:
	S = float64(1)
	goto E
z:
	V = q
	goto A
B:
	H = k
	goto C
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, w, x, U, V, y, W, X, z, Y, Z, aa, ab, ac, ad, ae int64
	var af, d, g, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av int64
	var aw, b, A, B, C, l, h, ax, ay, az, aA, c, aB, i, D, E int32
	var aC, F, aD, G, n, aE, aF, H, aG, e, aH, I, aI, J, K, aJ int32
	var aK, aL, L, aM, N, O, aN, aO, aP, o, p, q, P, Q, r, j int32
	var aQ, aR, aS, aT, f, aU, R, k, S, aV, aW, T, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, t, u int32
	var a4, a5, a6, a7, a8 float64
	_ = aZ
	v = 0
	aw = m.G0
	b = aw - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[1]))))
	l = B * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	if uint32(ax) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = h + C
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = 37
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(h)>>4)))) = uint8(az)
	c = h
i:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB+c))) = l1
	i = c + 32
	D = 0
j:
	E = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	F = aC + i
	*(*uint8)(unsafe.Add(a, uint32(F+-16))) = uint8(E)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(F+-24))) = w
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	G = aD + i
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(G+-8))) = w
	n = D + 2
	if 2 != n {
		i = i + 32
		D = n
		goto j
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	H = aF + c + n<<4
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(aE)
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aG+c)+4)) = 3
	e = A + c
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a4
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto a
	}
	aH = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if I == aH {
		goto a
	}
	if uint32(c) < uint32(I) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	J = int32(uint32(c) >> 5)
	K = aI + J&134217472 + J&224
	U = *(*int64)(unsafe.Add(a, uint32(K)))
	V = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(V^-1) == 0 {
		goto a
	}
k:
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(c)>>9)))) = uint8(aK)
a:
	a5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a5
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto b
	}
	aL = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == aL {
		goto b
	}
	if uint32(c) < uint32(L) {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	N = int32(uint32(c) >> 5)
	O = aM + N&134217472 + N&224
	W = *(*int64)(unsafe.Add(a, uint32(O)))
	X = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(X^-1) == 0 {
		goto b
	}
l:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(c)>>9)))) = uint8(aO)
b:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z == 0 {
		goto m
	}
	if z != 7 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto e
	}
m:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto n
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto f
	}
	if p&2147483519 == 67 {
		goto f
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0) != 0 {
		q = o
		goto o
	}
f:
	q = b
o:
	ac = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
c:
	m.G0 = b + 320
	return
h:
	aA = Fn2503(m, C, 37)
	a = m.M
	c = aA
	goto i
e:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[1]))))
	r = P * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	if uint32(aQ) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))) = j + Q
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = 72
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(j)>>4)))) = uint8(aS)
	f = j
q:
	aU = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	k = R + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	S = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(A+f))) = aV
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = Fn2579(m, T+31, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(aX)
	aZ = Fn2579(m, T+28, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn346(m, b+192, b+176, a1, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	s = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto g
	}
	if t&2147483519 == 67 {
		goto g
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0) != 0 {
		u = s
		goto s
	}
g:
	u = b + 32
s:
	as = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto c
p:
	aT = Fn2503(m, Q, 72)
	a = m.M
	f = aT
	goto q
d:
	return
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto c
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, e, f, P, t, u, Q, v, w, n, g, R, S, T, U int32
	var h, V, W, i, x, y, z, c, X, Y, Z, A, aa, ab, ac, ad int32
	var ae, B, af, C, D, o, j, ag, ah, ai, aj, k, ak, al, l, E int32
	var F, G, d, am, H, an, ao, ap, aq, ar, p, q, r int32
	var as, I, at, au, av, aw, ax float64
	var s, J, ay, az, aA, aB, aC, K, L, aD, aE, aF, aG, aH, N, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	O = m.G0
	b = O - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	f = e + l1
	as = *(*float64)(unsafe.Add(a, uint32(f)+296))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+304)))
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	u = b + 208
	Q = 6
	v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[1]))))
	n = v * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(R) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = g + w
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(g)>>4)))) = uint8(T)
	h = g
d:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(h)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	i = W + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	x = h + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto e
	}
	z = y
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = e + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(X)
	Y = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = as
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = I
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = s
	Z = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if A != 0 {
		goto g
	}
	aa = Fn2581(m, 69624)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aa)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	ay = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn1456(m, b+176, b+144, 1053296, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aC
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn1531(m, b+176, b+112, 69592, b+96, 1053368, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	au = *(*float64)(unsafe.Add(a, uint32(f)+312))
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	B = b + 176
	af = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[1]))))
	o = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if uint32(ag) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))) = j + D
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(j)>>4)))) = uint8(ai)
	k = j
j:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(k)
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	l = al + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(af)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	E = k + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto k
	}
	G = F
l:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aw = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = e + base.I32_trunc_sat_f64_u(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = au
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(am)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if H != 0 {
		goto m
	}
	an = Fn2581(m, 69704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(an)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn1456(m, b+176, b+80, 1053440, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn1531(m, b+176, b+48, 69608, b+32, 1053512, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto b
	}
	if q&2147483519 == 67 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ax) != 0) != 0 {
		r = p
		goto p
	}
b:
	r = b
p:
	aT = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
q:
	m.G0 = b + 240
	return
c:
	U = Fn2503(m, w, 7)
	a = m.M
	h = U
	goto d
e:
	z = x
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto h
a:
	return
i:
	aj = Fn2503(m, D, 7)
	a = m.M
	k = aj
	goto j
k:
	G = E
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(H)
	goto n
o:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto q
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, y, W, X, z, e, A, B, Y, Z, aa, ab, ac, C, r int64
	var ad, ae, D, af, ag, ah, ai, f, aj, ak, al, am, an, k, ao, ap int64
	var E, g, F, G, aq, ar, as, at, au, H, l int64
	var av, b, s, i, aw, ax, c, I, t, ay, az, aA, J, aB, aC, p int32
	var u, aD, aE, aF, aG, K, j, aH, aI, d, L, v, aJ, aK, aL, N int32
	var aM, O int32
	var aN, aO, aP, P, n, Q, aQ, aR, h, R, aS, q, aT, aU, S, T float64
	var U, V, o float64
	w = 0
	av = m.G0
	b = av - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 7
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if y != x {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
	l = x
	o = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 208
	return
e:
	s = base.I32_wrap_i64(y)
	if s != 33 {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	i = b + 160
	aw = 0
	ax = m.G0
	c = ax - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*float64)(unsafe.Add(a, uint32(b+128)))
	t = I + base.I32_trunc_sat_f64_u(aO)
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if ay == aw {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if az != 0 {
		goto n
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	J = base.I32_wrap_i64(B)
	if J == 33 {
		goto o
	}
	if J != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
f:
	m.G0 = c + 48
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	aB = Fn2593(m, b+112, 7576, 6)
	a = m.M
	if aB == 0 {
		l = 7
		o = float64(0)
		goto a
	}
q:
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	p = aC + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = n
	r = base.I64_extend_i32_u(u) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	if 1 < uint32((u+-1)&255) {
		goto r
	}
	Q = float64(0)
	if base.F64_gt(n, Q)|base.F64_lt(n, Q) == 1 {
		goto g
	}
	f = r
	h = n
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	if 1 < uint64(f+-1) {
		goto s
	}
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto c
	}
	k = f
	q = h
i:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l2))) = q
	K = base.I32_wrap_i64(k)
	if K != 33 {
		goto t
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	j = b + 144
	aH = 0
	aI = m.G0
	d = aI - 48
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*float64)(unsafe.Add(a, uint32(b+16)))
	v = L + base.I32_trunc_sat_f64_u(aT)
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ == aH {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aK != 0 {
		goto v
	}
u:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = E
d:
	G = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	N = base.I32_wrap_i64(G)
	if N == 33 {
		goto w
	}
	if N != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
j:
	m.G0 = d + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	aM = Fn2593(m, b, 7560, 8)
	a = m.M
	T = base.F64_convert_i32_s(aM)
y:
	U = float64(0)
	O = base.F64_ne(T, U)
	if O != 0 {
		goto z
	}
	V = U
A:
	if O != 0 {
		goto B
	}
	H = 7
C:
	l = H
	o = V
	goto a
l:
	C = 7
	P = float64(0)
	if uint32(s&-5) < 3 {
		l = C
		o = P
		goto a
	}
	if s&-129 == 67 {
		l = C
		o = P
		goto a
	}
	goto q
n:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(I+aA)))
	if e == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto f
o:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aP = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aP))
	goto f
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn2612(m, b+176, b+32, 68520, 1127600)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = an
	q = aS
	goto i
g:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	aQ = *(*float64)(unsafe.Add(a, uint32(p)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aQ
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn1683(m, b+192, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = ai
	h = aR
	goto h
r:
	if u&255 == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	aD = Fn2487(m, b+96)
	a = m.M
	if aD == 0 {
		f = r
		h = n
		goto h
	}
	goto g
k:
	return
s:
	if f == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	aF = Fn2487(m, b+48)
	a = m.M
	if aF != 0 {
		k = f
		q = h
		goto i
	}
	goto c
t:
	if K == 6 {
		goto D
	}
	S = float64(0)
E:
	T = S
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(L+aL)))
	if g == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = F
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto j
w:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	aU = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	goto j
D:
	S = float64(1)
	goto E
z:
	V = q
	goto A
B:
	H = k
	goto C
}
func Fn362(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, q, h, e, r, s, t, u, v, w, x, i, y, z, A int64
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, j int64
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var k, f, c, l, ad, ae, n, d, o float64
	g = 0
	Q = m.G0
	b = Q - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Fn2612(m, b+192, b+176, 93984, 1157408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	f = k
	e = h
	c = float64(0)
f:
	if 1 < uint64(e+-1) {
		goto g
	}
	l = float64(0)
	if base.F64_gt(f, l)|base.F64_lt(f, l) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 224
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn2612(m, b+192, b+144, 72672, 1157480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if v != 1 {
		d = c
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(ad, float64(8)) != 0 {
		d = c
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn2612(m, b+192, b+128, 73896, 1157552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	V = Fn2593(m, b+112, 68368, 1)
	a = m.M
	if V != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	W = Fn2593(m, b+96, 94008, 2)
	a = m.M
	if W != 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	X = Fn2593(m, b+80, 94016, 2)
	a = m.M
	if X != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Y = Fn2593(m, b+64, 94024, 2)
	a = m.M
	if Y != 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Z = Fn2593(m, b+48, 94032, 1)
	a = m.M
	if Z == 0 {
		goto i
	}
c:
	if base.F64_ne(c, float64(0)) != 0 {
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto h
g:
	if e == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	S = Fn2487(m, b+160)
	a = m.M
	if S == 0 {
		goto e
	}
	goto d
a:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn2612(m, b+192, b, 93984, 1157624)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	f = o
	e = j
	c = d
	goto f
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	aa = Fn2593(m, b+32, 94040, 2)
	a = m.M
	if aa == 0 {
		goto k
	}
	d = base.F64_add(c, float64(1))
	goto a
j:
	d = base.F64_add(c, float64(-1))
	goto a
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	ab = Fn2593(m, b+16, 94048, 2)
	a = m.M
	if ab != 0 {
		goto l
	}
	n = c
m:
	d = n
	goto a
l:
	n = base.F64_add(c, float64(1))
	goto m
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, n, o, p, q, r, s, t, f, g, u, v, w, x, y, z int64
	var h, A, B, C, D, E, i, F, G, H, I, J, K, L, N, O int64
	var P, Q, j, k, l, R, S, T, U, V int64
	var W, b, X, Y, e, Z, aa, ab, c, ac, ad, ae, af int32
	var ag, ah, ai, aj float64
	d = 0
	W = m.G0
	b = W - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	Fn2612(m, b+336, b+272, 72672, 1200608)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if r != 1 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(ag, float64(9)) != 0 {
		e = b + 320
		goto c
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	Fn2612(m, b+352, b+256, 94816, 1200680)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = b + 352
c:
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	Fn2612(m, b+288, b+240, 69736, 1200752)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn1682(m, l4, b+224, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ab + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	ah = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn1685(m, b+352, b+176, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	ai = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ai
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn1685(m, b+352, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn283(m, b+352, l1, b+80, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aj
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1685(m, b+320, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
		m.G0 = b + 368
		return
	}
a:
	return
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, p, q, B, C, D, E, F, G, H, I, J, K, r, s, e int64
	var L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, b, Z, t, c, f, aa, g, j, ab, u, v, w, ac, x, h int32
	var ad, i, k, ae, y, z, A, af, ag, ah, l, n, o int32
	var ai, aj, ak, al, am float64
	d = 0
	Y = m.G0
	b = Y - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	p = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	Fn1510(m, b+240, b+128, -1907177079)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == 7 {
		goto e
	}
	f = t
f:
	if f == 0 {
		g = t
		goto g
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aa
g:
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(j)>>16) != g {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + ab
	v = j & 65535
	w = v << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aj = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	x = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto i
	}
	h = x
j:
	if h == 0 {
		i = x
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ad
k:
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(k)>>16) != i {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + ae
	z = k & 65535
	A = z << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	al = *(*float64)(unsafe.Add(a, uint32(y+A+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn1689(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto m
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto d
	}
	if n&2147483519 == 67 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != 0) != 0 {
		o = l
		goto n
	}
d:
	o = b
n:
	U = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
o:
	m.G0 = b + 256
	return
a:
	return
e:
	f = base.I32_trunc_sat_f64_u(ai)
	goto f
b:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn1525(m, b+160, b+112, 99136, 1284128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
i:
	h = base.I32_trunc_sat_f64_u(ak)
	goto j
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn1525(m, b+160, b+96, 99152, 1284200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto o
}
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, x, y, k, z, A, B, C, D, E, F, G, H, I, l, n int64
	var J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, b, X, c, e, Y, Z, aa, o, ab, p, ac, ad, ae, q, af int32
	var f, g, h int32
	var i, r, ag, s, ah, ai, t, u, v, w, j, aj float64
	d = 0
	W = m.G0
	b = W - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	c = X + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto e
	}
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) != 1 {
		goto b
	}
	j = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto d
	}
	if g&2147483519 == 67 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		h = f
		goto g
	}
d:
	h = b
g:
	S = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
h:
	m.G0 = b + 304
	return
b:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn2612(m, b+224, b+128, 70936, 1091672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn1693(m, b+208, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(o) & 255
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if E == 1 {
		p = b + 208
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn1001(m, b+176, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = b + 176
i:
	ah = *(*float64)(unsafe.Add(a, uint32(p)))
	if o&255 == 1 {
		t = s
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn1001(m, b+160, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = ai
j:
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	v = base.F64_sub(ah, t)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	if l != n {
		goto k
	}
	q = base.F64_lt(v, u)
l:
	if q != 0 {
		goto m
	}
	w = float64(1)
n:
	j = w
	goto c
e:
	if e&255 == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Y = Fn2487(m, b+144)
	a = m.M
	if Y == 0 {
		goto b
	}
	j = float64(1)
	goto c
a:
	return
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	ad = Fn2606(m, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = base.B2i32(ad == -1)
	goto l
m:
	w = float64(0)
	goto n
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto h
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, i, d, j, k, l, n, o, p, q, r, e, s, t, u int64
	var v, w, x, y, z, A, B, f, C, D, E, F, G, H, I, J int64
	var g int64
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	c = 0
	K = m.G0
	b = K - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn2612(m, b+192, b+176, 72824, 1211552)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		goto b
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	Fn2612(m, b+208, b+160, 72824, 1211624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn1531(m, b+192, b+144, 72824, b+128, 1211696, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn2612(m, b+192, b+112, 73192, 1211768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto g
	}
	if e != 7 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto c
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn2612(m, b+192, b+96, 73192, 1211840)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	if R == 0 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn1531(m, b+192, b+80, 73192, b+64, 1211912, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn2612(m, b+192, b+48, 72912, 1211984)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto i
	}
	if f != 7 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto d
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn2612(m, b+192, b+32, 72912, 1212056)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	if V == 0 {
		goto j
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1531(m, b+192, b+16, 72912, b, 1212128, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 224
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, l, n, h, o, p, q, r, s, t, u, v, w, x, y int64
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U int64
	var V, b, W, i, X, Y, Z, aa, ab, ac, ad, d, e, f int32
	var ae, j, k, af float64
	c = 0
	V = m.G0
	b = V - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	i = W + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	ae = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	if g != 6 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	Fn1507(m, b+224, b+144)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(h+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto b
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn1693(m, b+272, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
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
		goto j
	}
d:
	f = b
j:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
k:
	m.G0 = b + 320
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	Fn2612(m, b+240, b+208, 67040, 1471688)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn1682(m, b+288, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn2612(m, b+256, b+112, 67040, 1201544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn1682(m, b+272, b+96, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	X = Fn2487(m, b+128)
	a = m.M
	if X == 0 {
		goto c
	}
	goto b
a:
	return
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto k
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, B, b, c, d, C, e, h, D, k, l, n, E, F, o, f int32
	var G, g, i, H, p, q, r, I, J, K int32
	var L, N, O, P float64
	var Q, R, S, T, s, t, u, v, U, V, W, X, Y, Z, aa, ab int64
	var w, x, y, z, ac, ad, ae, af, ag, ah, A int64
	j = 0
	B = m.G0
	b = B - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto d
	}
	d = j
e:
	if d == 0 {
		e = j
		goto f
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
f:
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(h)>>16) != e {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	N = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
g:
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1689(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto h
	}
	f = o
i:
	if f == 0 {
		g = o
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
j:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	P = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
k:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	y = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1689(m, b+192, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
m:
	m.G0 = b + 224
	return
d:
	d = base.I32_trunc_sat_f64_u(L)
	goto e
b:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn1525(m, b+192, b+144, 82112, 1347200)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto g
	}
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(O)
	goto i
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn1525(m, b+192, b+64, 82112, 1347272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
l:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto m
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, o, c, d, R, g, j, S, p, q, r, s, T, t, U int32
	var u, v, V, W, X, w, x, e, Y, h, k, Z, y, z, A, aa int32
	var ab, B, ac, C, D, ad, ae, af, E, f, ag, i, l, ah, F, G int32
	var H, ai, aj, I, ak, J, K, al, am, an, ao, ap int32
	var n, aq, L, ar, as, at, au, av, aw, N, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, O int64
	var aM, aN, P float64
	Q = m.G0
	b = Q - 144
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) == 0 {
		goto h
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto i
	}
	d = o
j:
	if d == 0 {
		g = o
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = R
k:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[24])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + S
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(r) {
		goto a
	}
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t == T {
		goto a
	}
	if uint32(d) < uint32(t) {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	u = int32(uint32(d) >> 5)
	v = U + u&134217472 + u&224
	ar = *(*int64)(unsafe.Add(a, uint32(v)))
	as = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(as^-1) == 0 {
		goto a
	}
l:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(d)>>9)))) = uint8(W)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	w = 0
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(P)
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == N {
		goto m
	}
	e = w
n:
	if e == 0 {
		h = w
		goto o
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = Y
o:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + Z
	z = k & 65535
	A = z << 3
	*(*int64)(unsafe.Add(a, uint32(y+A+k&65528)+8)) = 0
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))) = uint8(aa)
	ab = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B == ab {
		goto b
	}
	if uint32(e) < uint32(B) {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	C = int32(uint32(e) >> 5)
	D = ac + C&134217472 + C&224
	ay = *(*int64)(unsafe.Add(a, uint32(D)))
	az = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(az^-1) == 0 {
		goto b
	}
p:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(e)>>9)))) = uint8(ae)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = P
	E = 0
	if n == 7 {
		goto q
	}
	f = E
r:
	if f == 0 {
		i = E
		goto s
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	i = ag
s:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + ah
	G = l & 65535
	H = G << 3
	*(*int64)(unsafe.Add(a, uint32(F+H+l&65528)+8)) = 0
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))) = uint8(ai)
	aj = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if I == aj {
		goto c
	}
	if uint32(f) < uint32(I) {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	J = int32(uint32(f) >> 5)
	K = ak + J&134217472 + J&224
	aE = *(*int64)(unsafe.Add(a, uint32(K)))
	aF = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if aE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(aF^-1) == 0 {
		goto c
	}
t:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(f)>>9)))) = uint8(am)
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
v:
	m.G0 = b + 144
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(aM)
	goto j
e:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn1531(m, b+128, b+80, 98544, b+64, 1235312, 1)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto a
	}
d:
	return
m:
	e = x
	goto n
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn1531(m, b+128, b+48, 91784, b+32, 1235384, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto b
q:
	f = x
	goto r
g:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1531(m, b+128, b+16, 91928, b, 1235456, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	goto c
u:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto v
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, af, b, h, x, y, q, i, ag, ah, ai, aj, c, ak, j, z int32
	var A, al, B, am, C, r, an, ao, D, ap, f, aq, E, ar, F, G int32
	var as, at, H, I, s, k, au, av, aw, ax, g, ay, J, l, K, L int32
	var az, N, aA, O, P, aB, aC, t, aD, aE, Q, aF, R, S, u, n int32
	var aG, aH, aI, aJ, o, aK, aL, p, T, U, V, e, aM, W, aN, aO int32
	var aP, aQ, X, aR, Y, Z, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var d, aa, ab, a2, a3, a4, a5, ac, ad, a6, a7, a8, a9, v, ba, bb int64
	var w, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br int64
	var bs, bt, bu, bv float64
	ae = 0
	d = 0
	af = m.G0
	b = af - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[1]))))
	q = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	if uint32(ag) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))) = i + y
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(ai)
	c = i
h:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ak+c))) = ae
	j = c + 32
	z = 0
i:
	A = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	B = al + j
	*(*uint8)(unsafe.Add(a, uint32(B+-16))) = uint8(A)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(B+-24))) = aa
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	C = am + j
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(C+-8))) = aa
	r = z + 2
	if 2 != r {
		j = j + 32
		z = r
		goto i
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	D = ao + c + r<<4
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(an)
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ap+c)+4)) = 3
	f = h + c
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bs
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto b
	}
	aq = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if E == aq {
		goto b
	}
	if uint32(c) < uint32(E) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	F = int32(uint32(c) >> 5)
	G = ar + F&134217472 + F&224
	a2 = *(*int64)(unsafe.Add(a, uint32(G)))
	a3 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if a2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a3^-1) == 0 {
		goto b
	}
j:
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(c)>>9)))) = uint8(at)
b:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[1]))))
	s = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	if uint32(au) <= uint32(k) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = k + I
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(k)>>4)))) = uint8(aw)
	g = k
l:
	ay = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	l = J + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	K = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, J+K, int32(0), int32(32))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(h+g))) = L
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(g)
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(az)
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N == L {
		goto d
	}
	if uint32(c) < uint32(N) {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	O = int32(uint32(c) >> 5)
	P = aA + O&134217472 + O&224
	a4 = *(*int64)(unsafe.Add(a, uint32(P)))
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if a4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a5^-1) == 0 {
		goto d
	}
m:
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(c)>>9)))) = uint8(aC)
d:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = Fn2579(m, t+330, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = b + 224
	aF = 4
	R = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[1]))))
	u = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if uint32(aG) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = n + S
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(n)>>4)))) = uint8(aI)
	o = n
o:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(o)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	p = aL + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	T = o + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto p
	}
	V = U
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	bt = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = h + base.I32_trunc_sat_f64_u(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 101124035
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ac
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(aD)
	aM = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aM)
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if W != 0 {
		goto r
	}
	aN = Fn2581(m, 111912)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(aN)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn1456(m, b+160, b+144, 1074464, b+128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
s:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(v)
	bu = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bu
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto c
	}
	aQ = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	if X == aQ {
		goto c
	}
	if uint32(c) < uint32(X) {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = int32(uint32(c) >> 5)
	Z = aR + Y&134217472 + Y&224
	ba = *(*int64)(unsafe.Add(a, uint32(Z)))
	bb = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if ba&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bb^-1) == 0 {
		goto c
	}
t:
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(c)>>9)))) = uint8(aT)
c:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto u
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto e
	}
u:
	aU = Fn2579(m, t+331, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(aU)
	aW = Fn2579(m, t+332, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aW)
	if base.I32_wrap_i64(w) != 32 {
		goto v
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn1421(m, b+160, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	m.G0 = b + 240
	return
g:
	aj = Fn2503(m, y, 37)
	a = m.M
	c = aj
	goto h
k:
	ax = Fn2503(m, I, 72)
	a = m.M
	g = ax
	goto l
a:
	return
n:
	aJ = Fn2503(m, S, 7)
	a = m.M
	o = aJ
	goto o
p:
	V = T
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(W)
	goto s
e:
	Fn2501(m, 42, 68376)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	Fn2612(m, b+192, b+112, 31232, 1481120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn1689(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, k, l, H, I, J, n, o, K, L, p, f, g, c, q int32
	var N, O, r, P, s, Q, t, u, v, R, S, w, T, U, V, x int32
	var y, h, z, A, W, i, X, Y, Z, j, aa, ab int32
	var B, ac, ad, ae, af, ag, ah, d, ai, aj, e, C, ak, al, am, an int64
	var ao, D, ap, aq, ar int64
	var as, at, au, E, F float64
	_, _, _, _, _ = J, L, N, Y, aa
	G = m.G0
	b = G - 288
	m.G0 = b
	k = -1
	l = 0
g:
	if k == 1 {
		v = l
		goto c
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn2612(m, b+224, b+136, 100040, 1264904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn2612(m, b+208, b+120, 4392, 1264976)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ah
	*(*float64)(unsafe.Add(a, uint32(l2))) = at
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = o
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	if n < K {
		s = o
		goto d
	}
	L = 0
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if p <= f {
		q = f
		goto h
	}
	g = f
i:
	if g != 0 {
		goto j
	}
	c = 8
k:
	if c < p {
		g = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = c
	q = c
h:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	r = Fn906(m, O, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = r
	if r != 0 {
		goto l
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 288
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ab + -1
	goto e
m:
	j = base.B2i32(U == 0)
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = Z + -1
	goto e
a:
	V = int32(m.ExcTag)
	ar = int64(m.ExcVals[0])
	m.ExcPending = 0
	if V == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if v != 0 {
		goto n
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn1693(m, b+256, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	w = S + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	au = *(*float64)(unsafe.Add(a, uint32(w)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn1689(m, b+176, b+72, b+56, b+40, b+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+176))
	F = float64(0)
	j = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
	goto b
d:
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	t = Q + s*164 + -164
	u = b + 156
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
l:
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	s = P
	goto d
j:
	c = g << 1
	goto k
r:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.B2i32(D == 0) != 0 {
		j = 1
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	U = Fn2487(m, b+8)
	a = m.M
	goto m
o:
	x = int32(ar)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 156
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 0 {
		goto f
	}
	if z == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W == z {
		goto s
	}
	i = 0
t:
	if i != 0 {
		goto u
	}
	Fn20(m, h, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = i
	l = y
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = A
	goto t
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, s, t, h, u, v, w, x, i, j, y, z, A, B, C int64
	var D, E, F, k, l, G, H, I, J, K, L, n, o, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, b, ac, p, ad, ae, af, ag, ah, ai, aj, d, e, f int32
	var ak, q, r, al float64
	c = 0
	ab = m.G0
	b = ab - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	p = ac + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	ak = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ak
	if g != 6 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	Fn1507(m, b+320, b+176)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(h+-1) {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
c:
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn1565(m, b+368, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	al = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		f = d
		goto j
	}
d:
	f = b
j:
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
k:
	m.G0 = b + 416
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	Fn2612(m, b+336, b+256, 7544, 1467296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn1689(m, b+384, b+240, b+224, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
b:
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn2612(m, b+352, b+144, 7544, 1081448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn1689(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	ad = Fn2487(m, b+160)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto b
a:
	return
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto k
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, k, s, t, u, v, w, l, n, x, y, z, A, B, C int64
	var o, p, D, E, F, G, H, I, q, d, J, K, L, N, O, P int64
	var Q, R int64
	var S, b, T, U, V, W, X, Y, Z, aa, ab, e, f, g int32
	var ac, ad, ae, af, r, ag, ah, h, i, ai float64
	c = 0
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	j = 4680615501884293120
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn1090(m, b+256, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ac, float64(0)) != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2612(m, b+256, b+32, 85552, 1108448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = w
	i = ad
b:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	ai = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		g = e
		goto f
	}
c:
	g = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 320
	return
a:
	return
d:
	l = 4680616601395920896
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn1090(m, b+256, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2612(m, b+288, b+64, 85568, 1108520)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn1001(m, b+256, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = 1
	i = base.F64_neg(af)
	goto b
h:
	o = 4680617700907548672
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1090(m, b+256, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = float64(0)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ag, r) != 0 {
		h = r
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn2612(m, b+272, b+96, 85584, 1108592)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1001(m, b+256, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = base.F64_neg(ah)
i:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	d = q
	i = h
	goto b
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, o, H, I, J, K, L, p, q, N, O, P, Q, R, S int64
	var T, U, V, W, r, X, Y, Z int64
	var aa, b, s, ab, t, u, j, g, ac, ad, ae, af, h, ag, ah, i int32
	var v, w, x, k, d, ai, aj, y, ak, al, am, c, l, z, an, A int32
	var ao, B, C, ap, aq, ar, as, at, D, au, E, F, av, aw, ax, ay int32
	var az, G, n, aA, aB, aC, aD float64
	e = 0
	aa = m.G0
	b = aa - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	s = b + 160
	ab = 5
	t = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[1]))))
	j = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(ac) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = g + u
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>4)))) = uint8(ae)
	h = g
e:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(h)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	i = ah + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	v = h + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = k + base.I32_trunc_sat_f64_u(az)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901063
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f
	aj = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aj)
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if y != 0 {
		goto h
	}
	ak = Fn2581(m, 88832)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(ak)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn1456(m, b+96, b+80, 1058696, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	c = k + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	p = base.I64_extend_i32_u(l)
	if l != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1531(m, b+96, b+48, 4208, b+32, 1134872, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = aC
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto b
	}
	at = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == at {
		goto b
	}
	if uint32(l1) < uint32(D) {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	E = int32(uint32(l1) >> 5)
	F = au + E&134217472 + E&224
	X = *(*int64)(unsafe.Add(a, uint32(F)))
	Y = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if X&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Y^-1) == 0 {
		goto b
	}
m:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l1)>>9)))) = uint8(aw)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = G
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aD = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 192
	return
d:
	af = Fn2503(m, u, 7)
	a = m.M
	h = af
	goto e
f:
	x = v
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto i
a:
	return
n:
	Fn2501(m, 42, 67560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	if l == 0 {
		goto n
	}
	goto l
k:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = aA
	q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(q)
	aB = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aB
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(z) & 255
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	an = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A == an {
		goto c
	}
	if uint32(l1) < uint32(A) {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	B = int32(uint32(l1) >> 5)
	C = ao + B&134217472 + B&224
	N = *(*int64)(unsafe.Add(a, uint32(C)))
	O = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(O^-1) == 0 {
		goto c
	}
p:
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l1)>>9)))) = uint8(aq)
c:
	if z&255 == 0 {
		goto o
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1531(m, b+96, b+16, 87936, b, 1134800, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, h, l, n, e, o, p, i, j, q, r, s, t, u, v int64
	var w, x, y, z, A, B, C, D, E, F, G, H, c, k, I, J int64
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, f float64
	_ = N
	d = 0
	K = m.G0
	b = K - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == d {
		goto a
	}
	h = g
d:
	if h != 7 {
		goto e
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto a
	}
e:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	Fn2612(m, b+208, b+176, 72672, 1265768)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+208))
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	N = base.B2i32(e != 1)
	if e != 1 {
		goto f
	}
	if base.F64_ne(f, float64(1))&base.F64_ne(f, float64(3)) == 0 {
		goto a
	}
f:
	if e != 1 {
		goto c
	}
	if base.F64_ne(f, float64(8)) != 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	Fn2612(m, b+192, b+160, 73896, 1265840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	P = Fn2593(m, b+144, 68368, 1)
	a = m.M
	if P != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = Fn2593(m, b+128, 94008, 2)
	a = m.M
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	R = Fn2593(m, b+112, 94016, 2)
	a = m.M
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	S = Fn2593(m, b+96, 94024, 2)
	a = m.M
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	T = Fn2593(m, b+80, 94032, 1)
	a = m.M
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	U = Fn2593(m, b+64, 100176, 2)
	a = m.M
	if U != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	V = Fn2593(m, b+48, 100184, 1)
	a = m.M
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	W = Fn2593(m, b+32, 94040, 2)
	a = m.M
	if W != 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	X = Fn2593(m, b+16, 94048, 2)
	a = m.M
	if X == 0 {
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 224
	return
a:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto h
b:
	return
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2612(m, b+192, b, 97008, 1265696)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	k = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	if c != 0 {
		h = c
		goto d
	}
	goto a
	goto a
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, D, E, F, G, H, j, I, J, k, K, L, N, l int64
	var n, O, P, Q, R, o, p, S, T, q, r, U, V, s int64
	var W, b, X, Y, Z, t, u, v, aa, w, x, y, ab, ac, ad, ae int32
	var af int32
	var c, z, e, A, d, B, f, C, ag float64
	g = 0
	W = m.G0
	b = W - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 4680764485709856768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	Fn1139(m, b+320, b+176, b+160, 639743193)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if F == 1 {
		t = b + 320
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn1001(m, b+256, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = b + 256
c:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j == 1 {
		w = l2
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn1001(m, b+240, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = b + 240
f:
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(y | v)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Fn1531(m, b+288, b+112, 87720, b+96, 1141856, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j != 1 {
		goto i
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(ag, float64(2.68435456e+08)) != 0 {
		goto j
	}
i:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn1531(m, b+288, b+80, 90568, b+64, 1141928, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1531(m, b+288, b+48, 90592, b+32, 1142000, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn1531(m, b+288, b+16, 90696, b, 1142072, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 336
	return
b:
	Fn2501(m, 42, 67560)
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
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto k
	}
	z = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto l
	}
	A = e
m:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
k:
	v = u
	goto e
l:
	A = base.F64_add(e, z)
	goto m
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto n
	}
	B = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto o
	}
	C = f
p:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
n:
	y = x
	goto h
o:
	C = base.F64_add(f, B)
	goto p
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, W, q, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap int64
	var aq, b, ar, r, s, t, as, u, v, w, x, y, at, au, z, A int32
	var B, av, C, D, E, aw, F, G, H int32
	var c, I, j, J, K, h, L, k, N, d, O, l, P, e, Q, n float64
	var R, f, S, o, T, g, U, p, V float64
	i = 0
	aq = m.G0
	b = aq - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	if q == 1 {
		r = b + 176
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn1001(m, b+144, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = b + 144
b:
	c = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto c
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1001(m, b+128, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = base.F64_neg(K)
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
f:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	w = v & t
	d = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		y = w
		goto g
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto h
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), O)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto i
	}
	P = l
j:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
h:
	y = x
g:
	if y&42 == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn2612(m, b+160, b+48, 90568, 1413296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if af == 1 {
		z = b + 176
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1001(m, b+144, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = b + 144
m:
	e = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if ai == 1 {
		C = b + 160
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn1001(m, b+128, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = b + 128
p:
	f = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
r:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al == 1 {
		F = l3
		goto s
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn1001(m, b+112, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = b + 112
s:
	g = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if (H|E)&B == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
w:
	m.G0 = b + 208
	return
a:
	return
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto x
	}
	I = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), I)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto y
	}
	J = j
z:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
x:
	t = s
	goto d
y:
	J = base.F64_add(j, I)
	goto z
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		u = 0
		goto A
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), L)), h)
	if base.F64_lt(k, float64(0)) != 0 {
		goto B
	}
	N = k
C:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
A:
	v = u
	goto f
B:
	N = base.F64_add(k, L)
	goto C
i:
	P = base.F64_add(l, O)
	goto j
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn679(m, b+176, b+64)
	a = m.M
	goto l
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		A = 0
		goto D
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Q)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto E
	}
	R = n
F:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
D:
	B = A
	goto o
E:
	R = base.F64_add(n, Q)
	goto F
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto G
	}
	S = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto H
	}
	T = o
I:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
G:
	E = D
	goto r
H:
	T = base.F64_add(o, S)
	goto I
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		G = 0
		goto J
	}
	U = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto K
	}
	V = p
L:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
J:
	H = G
	goto u
K:
	V = base.F64_add(p, U)
	goto L
v:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto w
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, g, B, C, D, h, i, o, E int32
	var j, F, k int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, c, p int64
	var V, W, X, Y, Z, aa, q, e int64
	var ab, ac, d, l, r, n, s, t, f float64
	u = m.G0
	b = u - 160
	m.G0 = b
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	v = Fn2593(m, b+128, 90320, 14)
	a = m.M
	if v != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	w = Fn2593(m, b+96, 84744, 8)
	a = m.M
	if w != 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	x = Fn2593(m, b+64, 89992, 9)
	a = m.M
	if x != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 160
	return
g:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn2612(m, b+144, b+48, 73896, 1174544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	h = D + l1
	l = *(*float64)(unsafe.Add(a, uint32(h)+1288))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto h
	}
	if i != 1 {
		f = d
		e = c
		goto a
	}
	if base.F64_eq(r, l) != 0 {
		goto c
	}
	f = d
	e = c
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto b
f:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn2612(m, b+144, b+80, 84880, 1174472)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if R != 1 {
		goto i
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(ab, float64(32)) != 0 {
		goto j
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn742(m, l0, b+112)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
d:
	return
j:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	g = A + l1
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+1280)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(g)+1272)) = 4607182418800017408
	S = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1296)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	ac = *(*float64)(unsafe.Add(a, uint32(g)+1288))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	goto b
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1280)))
	n = *(*float64)(unsafe.Add(a, uint32(h)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto k
	}
	s = float64(0)
	k = base.F64_gt(n, s) | base.F64_lt(n, s) ^ 1
l:
	if k != 0 {
		goto m
	}
	q = 7
n:
	if k != 0 {
		goto o
	}
	t = float64(0)
p:
	f = t
	e = q
	goto a
h:
	o = base.I32_wrap_i64(p)
	if o&-129 != 67 {
		goto q
	}
	if i&127 == 67 {
		goto r
	}
q:
	if o != i {
		f = d
		e = c
		goto a
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(l) {
		goto c
	}
	f = d
	e = c
	goto a
r:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	E = Fn2594(m, b+32, b+16)
	a = m.M
	if E == 0 {
		f = d
		e = c
		goto a
	}
	goto c
k:
	if j&255 == 0 {
		f = d
		e = c
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	F = Fn2487(m, b)
	a = m.M
	k = base.B2i32(F == 0)
	goto l
m:
	q = c
	goto n
o:
	t = d
	goto p
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, x, y, z, A, B, C, D, E, F, G, H, I, k, J int64
	var K, L, l, N, n, O, P, Q, R, S int64
	var T, b, o, U, V, W, X, Y, Z, aa, p, ab, q, r, j, f int32
	var ac, ad, ae, af, g, ag, ah, h, s, t, u, v, e, ai, w, aj int32
	var ak, al, d int32
	var am, an, ao, ap, aq, ar float64
	c = 0
	T = m.G0
	b = T - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == c {
		d = l1
		goto b
	}
	if base.I32_wrap_i64(i) == 2 {
		d = l1
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != o) == o {
		d = l1
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn2612(m, l0, b+128, 91832, 1152440)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != 2 {
		goto c
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(an) == 1 {
		goto d
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn2612(m, b+208, b+112, 87536, 1152512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn2612(m, b+192, b+96, 91840, 1152584)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn1270(m, b+160, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ao, float64(0)) != 0 {
		d = l1
		goto b
	}
d:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn2612(m, b+160, b+48, 91856, 1152656)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	ap = *(*float64)(unsafe.Add(a, uint32(b)+208))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2612(m, b+160, b+32, 82072, 1152728)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	aq = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = b + 176
	ab = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[1]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(ac) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = f + r
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(f)>>4)))) = uint8(ae)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(g)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	h = ah + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	s = g + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto g
	}
	u = t
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = v + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aq
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ap
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ai)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	if w != 0 {
		goto i
	}
	aj = Fn2581(m, 91872)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aj)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn1456(m, b+160, b+16, 1060352, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = b + 176
b:
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 224
	return
a:
	return
e:
	af = Fn2503(m, r, 7)
	a = m.M
	g = af
	goto f
g:
	u = s
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	d = b + 176
	goto b
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, D, b, d, r, s, k, f, E, F, G, H, e, I, t, g int32
	var u, v, h, J, i, l, K, w, x, y, L, N, z, O, P, Q int32
	var R, S, n, o, p int32
	var j, T, U, V, W, A, B, X, c, C, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar float64
	_ = P
	q = 0
	j = 0
	D = m.G0
	b = D - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[1]))))
	k = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	if uint32(E) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))) = f + s
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(f)>>4)))) = uint8(G)
	e = f
e:
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	g = t + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	u = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	base.MemoryFill(m, t+u, int32(0), int32(32))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d+e))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(e)
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T == 7 {
		goto f
	}
	h = v
g:
	if h == 0 {
		i = q
		goto h
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = J
h:
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(l)>>16) != i {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + K
	x = l & 65535
	y = x << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	ap = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ap
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn2612(m, b+336, b+176, 87840, 1292408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = d + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	aq = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aq
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = Fn2579(m, O+136, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	Fn778(m, b+208, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto c
	}
	if o&2147483519 == 67 {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0) != 0 {
		p = n
		goto k
	}
c:
	p = b
k:
	ak = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
l:
	m.G0 = b + 384
	return
d:
	H = Fn2503(m, s, 72)
	a = m.M
	e = H
	goto e
f:
	h = base.I32_trunc_sat_f64_u(ao)
	goto g
b:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	Fn1525(m, b+320, b+192, 98544, 1292336)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto l
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, p, q, r, s, c, t, u, v, w, g, x, y, z, A int64
	var B, C, D, E, F, G, H, I, J, K, L, h int64
	var N, b, O, P, Q, R, i, j, S, T, U, V, W, X, Y int32
	var k, l, d, n, o, Z float64
	e = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1531(m, b+208, b+16, 92872, b, 1154528, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 224
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn2612(m, b+208, b+144, 93304, 1154240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(c+-1) {
		goto h
	}
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto a
	}
i:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn2612(m, b+176, b+112, 93320, 1154312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	o = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if c != 1 {
		goto j
	}
	if g != 1 {
		goto a
	}
	if base.F64_ne(d, o) != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn2612(m, b+208, b+64, 72672, 1154384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if D != 1 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(Z, float64(3)) != 0 {
		goto a
	}
	if base.I32_wrap_i64(c) == 0 {
		goto k
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1531(m, b+208, b+48, 93336, b+32, 1154456, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto g
e:
	if f == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	O = Fn2487(m, b+160)
	a = m.M
	if O == 0 {
		goto a
	}
	goto c
b:
	return
h:
	if c == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	Q = Fn2487(m, b+128)
	a = m.M
	if Q == 0 {
		goto a
	}
	goto i
j:
	i = base.I32_wrap_i64(g)
	j = base.I32_wrap_i64(c)
	if j&-129 != 67 {
		goto l
	}
	if i&-129 == 67 {
		goto m
	}
l:
	if j != i {
		goto a
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(o) {
		goto a
	}
	goto d
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	S = Fn2594(m, b+96, b+80)
	a = m.M
	if S == 0 {
		goto a
	}
	goto d
k:
	Fn2501(m, 42, 67560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, l, n, d, o, p, q, r, s, t, u, v, w, e, f, x int64
	var y, z, A, g, h, B, C, D, E, F, G, H, I, J, K, L int64
	var N, i int64
	var O, b, P, Q, R, S, T, U, V, W int32
	var j, k float64
	c = 0
	O = m.G0
	b = O - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	Fn2612(m, b+304, b+192, 94816, 1207520)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	if 1 < uint64(d+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn2612(m, b+224, b+160, 88264, 1207592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn2612(m, b+272, b+144, 97272, 1207664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	T = Fn2593(m, b+128, 88136, 5)
	a = m.M
	if T == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn2612(m, b+240, b+112, 97888, 1207736)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn1682(m, b+256, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1689(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 320
		return
	}
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	goto c
d:
	if d == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	Q = Fn2487(m, b+176)
	a = m.M
	if Q != 0 {
		goto c
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	goto f
}
func Fn893(m *base.Module, l0 float64) float64 {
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
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, h, i, j, e, k, l, n, o, p, q, r, s, t, u int64
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa int32
	var f, g float64
	c = 0
	Q = m.G0
	b = Q - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	R = Fn1328(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(R)
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	h = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	Fn2612(m, b+320, b+240, 64328, 1049760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if U != 6 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	Fn1507(m, b+256, b+144)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1682(m, b+304, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 352
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	Fn2612(m, b+272, b+224, 64160, 1052064)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn1689(m, l0, b+208, b+192, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	Fn2612(m, b+288, b+112, 64160, 1050840)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn1689(m, b+304, b+96, b+80, b+64, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
e:
	if e == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	V = Fn2487(m, b+128)
	a = m.M
	if V == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, y, z, A, B, k, C, D, E, F, G, H, I, h, J, K int64
	var L, i, l, N, O, P, Q, R, S, T, U, V, W, X, n int64
	var Y, b, Z, aa, ab, ac, o, ad, p, q, j, e, ae, af, ag, ah int32
	var f, ai, aj, g, r, s, t, u, c, ak, al, am, v, an, ao, ap int32
	var aq, ar int32
	var w, x, as, at, au float64
	d = 0
	Y = m.G0
	b = Y - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1141(m, b+240, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(k+-1) {
		goto e
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+240))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto c
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	if h == 0 {
		goto f
	}
	if h != 7 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto d
	}
f:
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o = b + 192
	ad = 4
	p = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[1]))))
	j = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(ae) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = e + q
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(e)>>4)))) = uint8(ag)
	f = e
h:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(f)
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	g = aj + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ad)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	r = f + 16
	s = 2147483647
	if uint32(r) < uint32(s) {
		goto i
	}
	t = s
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = u + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	al = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(al)
	i = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	if v != 0 {
		goto k
	}
	an = Fn2581(m, 64928)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(an)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn1456(m, b+160, b+64, 1050408, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1140(m, b+160, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 256
		return
	}
a:
	return
m:
	Fn2501(m, 42, 64120)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ab == 0 {
		goto m
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn1531(m, b+224, b+96, 4392, b+80, 1051128, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	if k == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	aa = Fn2487(m, b+112)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto c
g:
	ah = Fn2503(m, q, 7)
	a = m.M
	f = ah
	goto h
i:
	t = r
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto l
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, z, A, B, C, j, D, E, k, F, G, H, I, J, K int64
	var l, n, o, p, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, b, Z, h, aa, q, ab, ac, ad, ae, af, ag, r, ah, s, t int32
	var i, e, ai, aj, ak, al, f, am, an, g, u, v, w, ao, ap, aq int32
	var ar, as int32
	var at, au, x, y, av float64
	d = 0
	Y = m.G0
	b = Y - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(at)
	if uint32(Z) <= uint32(h) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[41]))
	c = *(*int64)(unsafe.Add(a, uint32(aa+h<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab != 0 {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(j+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	r = b + 256
	ah = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[1]))))
	i = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(ai) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = e + t
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>4)))) = uint8(ak)
	f = e
k:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(f)
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	g = an + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	u = f + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto l
	}
	w = v
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = av
	if base.I32_wrap_i64(k) != 0 {
		goto g
	}
	Fn2501(m, 42, 64120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if c&4398046511104 != 0 {
		q = b + 256
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
b:
	m.G0 = b + 272
	return
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1126(m, b+256, b+160, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 4678153695349702656
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn990(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn2629(m, h, b+48, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1687(m, b+256, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	af = Fn2579(m, ae+47, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(af)
	goto g
i:
	if j == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	ac = Fn2487(m, b+176)
	a = m.M
	if ac == 0 {
		goto f
	}
	goto e
a:
	return
j:
	al = Fn2503(m, t, 7)
	a = m.M
	f = al
	goto k
l:
	w = u
	goto m
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, e, l, g, P, n, Q, h, o, R, S, T, p, U int32
	var q, r, s, t, u, v, w, V, x, y, z, A, B, W, C, X int32
	var D, E, F, i int32
	var Y, c, G, j, H, d float64
	var Z, aa, I, J, ab, ac, ad, ae, K, af, ag, ah, k, ai, L, aj int64
	var ak, N int64
	O = m.G0
	b = O - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(Y)
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f+l)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn2586(m, b+208, l, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n != 0 {
		goto d
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1410(m, b+208, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = g
b:
	m.G0 = b + 224
	return i
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = h * 3
	if g<<2+4 <= o {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R == 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1584(m, b+208, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f+T)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(h << (uint(base.B2i32(o < p<<3)) % 32))
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn1410(m, b+192, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = p + -1
	goto b
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	ai = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	q = h + -1
	c = *(*float64)(unsafe.Add(a, uint32(b+208)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	t = f + n
	u = s & q
	v = 2
	w = t + u<<(uint(v)%32)
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(V+1) < uint32(v) {
		C = w
		goto i
	}
	x = u
j:
	y = 1
	z = (x + y) & q
	A = 2
	B = t + z<<(uint(A)%32)
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(A) <= uint32(W+y) {
		x = z
		goto j
	}
	C = B
i:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn2604(m, b+208, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(d)
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	i = g
	goto b
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto l
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	H = j
n:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
l:
	s = r
	goto h
m:
	H = base.F64_add(j, G)
	goto n
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto o
	}
	D = 2147483647
p:
	if base.F64_ne(d, d) != 0 {
		goto q
	}
	E = D
r:
	F = E
	goto k
o:
	D = -2147483648
	goto p
q:
	E = 0
	goto r
}
func Fn1057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, p, T, h, a7, e, U, a8, x, V, W, y, X, Y, a9 int32
	var ba, bb, f, c, bc, j, bd, g, be, Z, z, A, aa, B, ab, ac int32
	var ad, q, C, bf, ae, af, ag, ah, ai, D, bg, bh, aj, E, F, ak int32
	var G, al, am, an, r, H, bi, ao, ap, aq, ar, as, at, au, d, bj int32
	var k, I, av, bk, aw, ax, ay, az, aA, s, aB, t, bl, aC, aD, bm int32
	var bn, bo, bp, J, aE, l, aF, K, aG, i, bq, L, aH, br, aI, aJ int32
	var N, u, bs, bt, bu, bv, v, bw, bx, aK, aL, O, P, aM, Q, aN int32
	var aO, aP, w, R, by, aQ, aR, aS, aT, aU, aV, aW int32
	var bz, bA, aX, n, bB, bC, bD, aY, aZ, bE, a0, bF int64
	var a1, a2, o, a3, bG, S, bH, a4, bI, bJ, bK, bL, a5 float64
	_ = a8
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	p = b + 80
	T = 32
	h = b + T
	a7 = m.G0
	e = a7 - T
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if aX == 1 {
		goto g
	}
	a1 = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(p))) = a1
	if aX != 1 {
		goto i
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(h)))
	n = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	bB = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bD
	U = Fn2607(m, e+16, e)
	a = m.M
	if U != 2 {
		f = U
		goto a
	}
	a8 = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto j
	}
	o = a2
k:
	if base.I32_wrap_i64(n) == 2 {
		goto l
	}
	aY = n
m:
	x = base.I32_wrap_i64(aY)
	V = x & -129
	if V != 67 {
		goto c
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto n
	}
	f = 0
a:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	if f != 0 {
		goto o
	}
	a3 = float64(1)
p:
	*(*float64)(unsafe.Add(a, uint32(p))) = a3
i:
	m.G0 = e + 32
	bG = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(bG, float64(0)) != 0 {
		a5 = float64(30344)
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = Fn2496(m, S, 1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	j = Fn2481(m, bc, 195)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	g = c + j
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	a4 = base.F64_add(S, bH)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a4
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn1037(m, b+80, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+80))
	z = base.I32_trunc_sat_f64_u(bI)
	A = *(*int32)(unsafe.Add(a, uint32(c+z)))
	if A < 1 {
		goto r
	}
	aa = 2147483647
	if uint32(z) < uint32(aa) {
		goto s
	}
	B = aa
t:
	ab = Z + j
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto u
	}
	ad = ac
v:
	q = ad
	C = B
w:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+C))))
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(bf)
	ae = q + 1
	if ae < q {
		goto x
	}
	af = ae
y:
	ag = C + 1
	if ag < A+B {
		q = af
		C = ag
		goto w
	}
r:
	ah = A + Z
	ai = 0
	if ai < ah {
		goto z
	}
	D = ai
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	bg = 32
	*(*uint8)(unsafe.Add(a, uint32(g+D)+4)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a4
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn1062(m, b+80, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+80))
	E = base.I32_trunc_sat_f64_u(bJ)
	F = *(*int32)(unsafe.Add(a, uint32(c+E)))
	if F < 1 {
		goto B
	}
	ak = 2147483647
	if uint32(E) < uint32(ak) {
		goto C
	}
	G = ak
D:
	al = aj + j
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto E
	}
	an = am
F:
	r = an
	H = G
G:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+H))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bi)
	ao = r + 1
	if ao < r {
		goto H
	}
	ap = ao
I:
	aq = H + 1
	if aq < F+G {
		r = ap
		H = aq
		goto G
	}
B:
	ar = F + aj
	as = 0
	if as < ar {
		goto J
	}
	at = as
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = b + 64
	d = b + 80
	bj = m.G0
	k = bj - 32
	m.G0 = k
	bK = Fn2495(m, S, k)
	a = m.M
	I = base.I32_trunc_sat_f64_s(base.F64_div(bK, float64(60000)))
	if I < 0 {
		goto L
	}
	av = 43
M:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(av)
	bk = 10272
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(bk)
	aw = I >> 31
	ax = I ^ aw - aw
	ay = 60
	az = base.I32_div_u_s(ax, ay)
	aA = base.I32_rem_u_s(az, int32(100))
	s = 10
	aB = base.I32_div_u_s(aA, s)
	t = 48
	bl = aB | t
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bl)
	aC = ax - az*ay
	aD = base.I32_div_u_s(aC&255, s)
	bm = aD | t
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bm)
	bn = aA - aB*s | t
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bn)
	bo = aC - aD*s | t
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bp != 0 {
		goto N
	}
	J = 16784547
O:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != 0 {
		goto P
	}
	i = 7
d:
	bq = 41
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(bq)
	m.G0 = k + 32
	L = i + 1
	aH = i + 5
	if uint32(aH) < 8193 {
		goto Q
	}
	br = Fn2503(m, aH, 195)
	a = m.M
	v = br
e:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = bx + v
	*(*int32)(unsafe.Add(a, uint32(aK))) = L
	if L == bw {
		goto R
	}
	base.MemoryCopy(m, aK+4, d, L)
R:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(v)
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+64))
	O = base.I32_trunc_sat_f64_u(bL)
	P = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P < 1 {
		goto S
	}
	aM = 2147483647
	if uint32(O) < uint32(aM) {
		goto T
	}
	Q = aM
U:
	aN = aL + j
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto V
	}
	aP = aO
W:
	w = aP
	R = Q
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+R))))
	*(*uint8)(unsafe.Add(a, uint32(c+w)+4)) = uint8(by)
	aQ = w + 1
	if aQ < w {
		goto Y
	}
	aR = aQ
Z:
	aS = R + 1
	if aS < P+Q {
		w = aR
		R = aS
		goto X
	}
S:
	aT = P + aL
	aU = 0
	if aU < aT {
		goto aa
	}
	aV = aU
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	a5 = base.F64_convert_i32_u(j)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 128
	return
g:
	a1 = float64(1)
	goto h
j:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a2))
	goto k
f:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+Y)))
	f = base.B2i32(bb == a9)
	goto a
c:
	y = 0
	if x != 1 {
		f = y
		goto a
	}
	if V != 67 {
		f = y
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = y
		goto a
	}
	X = base.I32_trunc_sat_f64_u(o)
	if X != 0 {
		Y = X
		goto f
	}
	f = 1
	goto a
l:
	aY = 1
	goto m
n:
	W = base.I32_trunc_sat_f64_u(o)
	if W != 0 {
		Y = W
		goto f
	}
	f = 1
	goto a
o:
	a3 = float64(0)
	goto p
b:
	return
s:
	B = z
	goto t
u:
	ad = ab
	goto v
x:
	af = 2147483647
	goto y
z:
	D = ah
	goto A
C:
	G = E
	goto D
E:
	an = al
	goto F
H:
	ap = 2147483647
	goto I
J:
	at = ar
	goto K
L:
	av = 45
	goto M
P:
	l = 7
	aF = aE
ac:
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(aF)
	K = l + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J+l+-6))))
	if aG == 0 {
		i = K
		goto d
	}
	if uint32(l) < 45 {
		l = K
		aF = aG
		goto ac
	}
	i = K
	goto d
N:
	J = k
	goto O
Q:
	aW = 12
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+aW)>>3))+uint32(_consts[50]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[1]))))
	N = aI * aW
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if !(uint32(bs) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = u + aJ
		bt = *(*int32)(unsafe.Add(a, _consts[4]))
		bu = 195
		*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(u)>>4)))) = uint8(bu)
		v = u
		goto e
	}
	bv = Fn2503(m, aJ, 195)
	a = m.M
	v = bv
	goto e
T:
	Q = O
	goto U
V:
	aP = aN
	goto W
Y:
	aR = 2147483647
	goto Z
aa:
	aV = aT
	goto ab
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, O, P, f, Q, R, aQ, g, k, aR, aS, aT, w, aU int32
	var S, x, p, aV, aW, T, aX, aY, aZ, a0, U, V, y, q, a1, a2 int32
	var a3, W, a4, h, l, a5, a6, a7, z, a8, X, A, r, a9, ba, Y int32
	var bb, bc, bd, be, s, Z, aa, ab, B, ac, bf, ad, ae, C, af, ag int32
	var ah, ai, bg, t, i, bh, c, aj, bi, D, ak, al, E, am, an, bj int32
	var bk, bl, d, bm int32
	var bn, bo, bp, bq, br, ao, bs, bt, bu, ap, F, bv, bw, aq, ar, G int64
	var as, H, at, au, u, av, aw, ax, bx, by, bz, ay, I, bA, bB, az int64
	var aA, J, aB, K, aC, aD, v, aE, aF, aG, bC, aH, bD, bE, bF, bG int64
	var bH, L, bI, aI, n, bJ, bK, bL, aJ, bM, bN int64
	var bO, N, j, e, aK, aL, aM, o, aN, bP float64
	_, _, _, _, _, _, _ = aS, aX, a0, a6, bb, be, bi
	aO = m.G0
	b = aO - 176
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn&4294967167 != 67 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	if base.I32_wrap_i64(ao) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = base.I32_trunc_sat_f64_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(P+O)))
	Q = f + 4
	if uint32(Q) < 8193 {
		goto p
	}
	R = 195
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	k = Q
e:
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	if aR != 0 {
		goto q
	}
	Fn2505(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn982(m, b+144, b+80)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto o
	}
b:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn1064(m, b+96, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aK
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	t = b + 96
	i = b + 16
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if aI == L {
		goto r
	}
	aL = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(t))) = aL
	if aI != 1 {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	aj = Fn2607(m, c+16, c)
	a = m.M
	if aj != 2 {
		d = aj
		goto a
	}
	bi = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	o = aM
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aJ = n
x:
	D = base.I32_wrap_i64(aJ)
	ak = D & -129
	if ak != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto y
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	if d != 0 {
		goto z
	}
	aN = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(t))) = aN
t:
	m.G0 = c + 32
	bP = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bP, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
g:
	m.G0 = b + 176
	return
c:
	Z = P + s
	aa = 0
	if aa < f {
		goto C
	}
	ab = aa
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	if f < 1 {
		goto E
	}
	B = Z + 4
	ac = f
	N = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn1063(m, b+128, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
G:
	if 255 < C {
		goto H
	}
	e = base.F64_convert_i32_s(C)
I:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_s(e)
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ah)
	ai = ac + -1
	if ai != 0 {
		B = B + 1
		ac = ai
		N = base.F64_add(N, float64(1))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[50]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[1]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	a0 = Fn2475(m, aZ, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[54]))
	bu = *(*int64)(unsafe.Add(a, _consts[55]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bv = *(*int64)(unsafe.Add(a, _consts[57]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[58]))
	aq = bw << 1
	ar = 134217728
	if aq < ar {
		goto P
	}
	G = ar
Q:
	if F < G {
		goto R
	}
	as = F
S:
	H = as
O:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(au) < uint64(at) {
		goto T
	}
	u = 0
U:
	av = 1048576
	if uint64(av) < uint64(u) {
		goto V
	}
	aw = av
W:
	if uint64(u) < uint64(H) {
		goto X
	}
	ax = H
Y:
	if ap < ax {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn2525(m, k, R)
	a = m.M
	T = aT
	goto j
P:
	G = aq
	goto Q
R:
	as = G
	goto S
T:
	u = int64(uint64(at-au) >> 2)
	goto U
V:
	aw = u
	goto W
X:
	ax = aw
	goto Y
aa:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[50]))))
	aU = Fn2523(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[1]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if uint32(aV) <= uint32(p) {
		k = S
		goto e
	}
	goto N
K:
	W = 195
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	l = V
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a5 != 0 {
		goto ab
	}
	Fn2505(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	be = Fn2475(m, bd, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[54]))
	bz = *(*int64)(unsafe.Add(a, _consts[55]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bA = *(*int64)(unsafe.Add(a, _consts[57]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[58]))
	az = bB << 1
	aA = 134217728
	if az < aA {
		goto ag
	}
	J = aA
ah:
	if I < J {
		goto ai
	}
	aB = I
aj:
	K = aB
af:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(aD) < uint64(aC) {
		goto ak
	}
	v = 0
al:
	aE = 1048576
	if uint64(aE) < uint64(v) {
		goto am
	}
	aF = aE
an:
	if uint64(v) < uint64(K) {
		goto ao
	}
	aG = K
ap:
	if ay < aG {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn2525(m, l, W)
	a = m.M
	Y = a7
	goto l
ag:
	J = az
	goto ah
ai:
	aB = J
	goto aj
ak:
	v = int64(uint64(aC-aD) >> 2)
	goto al
am:
	aF = v
	goto an
ao:
	aG = aF
	goto ap
ar:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[50]))))
	a8 = Fn2523(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[1]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	if uint32(a9) <= uint32(r) {
		l = X
		goto k
	}
	goto ae
C:
	ab = f
	goto D
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(j, j) != 0 {
		goto au
	}
	ae = ad
av:
	C = ae
	goto G
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aw
	}
	af = 2147483647
ax:
	if base.F64_ne(e, e) != 0 {
		goto ay
	}
	ag = af
az:
	ah = ag
	goto J
H:
	e = float64(32)
	goto I
aw:
	af = -2147483648
	goto ax
ay:
	ag = 0
	goto az
r:
	aL = float64(1)
	goto s
u:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto v
m:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+an)))
	d = base.B2i32(bl == bj)
	goto a
f:
	E = 0
	if D != 1 {
		d = E
		goto a
	}
	if ak != 67 {
		d = E
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		d = E
		goto a
	}
	am = base.I32_trunc_sat_f64_u(o)
	if am != 0 {
		an = am
		goto m
	}
	d = 1
	goto a
w:
	aJ = 1
	goto x
y:
	al = base.I32_trunc_sat_f64_u(o)
	if al != 0 {
		an = al
		goto m
	}
	d = 1
	goto a
z:
	aN = float64(0)
	goto A
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1065(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a3 = Fn2503(m, af, 67)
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
	Fn1418(m, b+64, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	t = *(*int32)(unsafe.Add(a, _consts[5]))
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
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	at = j << 1
	au = at + 6
	if uint32(au) < 8193 {
		goto B
	}
	bh = Fn2503(m, au, 67)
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
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2501(m, 42, 38480)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 38480)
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
	Fn982(m, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[50]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[1]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if !(uint32(a4) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))) = p + ah
		a5 = *(*int32)(unsafe.Add(a, _consts[4]))
		a6 = 67
		*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(p)>>4)))) = uint8(a6)
		h = p
		goto h
	}
	a7 = Fn2503(m, ah, 67)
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
	Fn989(m, b+64, b+16)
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+13)>>3))+uint32(_consts[50]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[1]))))
	R = av * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	bi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	if !(uint32(bi) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))) = u + aw
		bj = *(*int32)(unsafe.Add(a, _consts[4]))
		bk = 67
		*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(u)>>4)))) = uint8(bk)
		k = u
		goto j
	}
	bl = Fn2503(m, aw, 67)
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
	bt = Fn2490(m, D)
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
	bu = Fn2490(m, d)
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
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(c+t)))
	F = d << 1
	G = F + 6
	if uint32(G) < 8193 {
		goto n
	}
	ag = Fn2503(m, G, 67)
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
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1540(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
k:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto d
	}
	Fn2501(m, 42, 33592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 33592)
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
	Fn982(m, b+128, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+13)>>3))+uint32(_consts[50]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[1]))))
	u = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if !(uint32(ah) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = k + I
		ai = *(*int32)(unsafe.Add(a, _consts[4]))
		aj = 67
		*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(k)>>4)))) = uint8(aj)
		e = k
		goto f
	}
	ak = Fn2503(m, I, 67)
	a = m.M
	e = ak
	goto f
s:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn989(m, b+128, b+64)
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
	Fn989(m, b+128, b+48)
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
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, ad, aW, aX, aY, aZ, F, f, g, ae, af, a0, ag, ah, G int32
	var p, a1, a2, a3, a4, h, ai, aj, H, I, q, r, s, a5, ak, a6 int32
	var al, a7, a8, J, K, am, L, N, an, a9, ao, ba, bb, O, t, ap int32
	var P, bc, bd, aq, ar, e, be, Q, i, j, as, at, bf, au, av, R int32
	var u, bg, bh, bi, bj, k, aw, ax, S, T, v, w, x, bk, ay, bl int32
	var az, bm, bn, U, V, aA, W, X, aB, bo, aC, Y, aD, bp, aE, y int32
	var bq, z, A, aF, n, aG, aH, o, Z, br, aa, ab, bs, aI, ac, aJ int32
	var aK, aL, aM, aN, aO, aP, B, bt, bu, aQ int32
	var bv, bw, bx, by, bz, l, aR, aS, c, bA, bB, C, bC, D, d, aT float64
	var E float64
	var bD, bE, bF, bG, bH, bI, bJ, aU, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	aV = m.G0
	b = aV - 80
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
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bw)
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn2503(m, af, 67)
	a = m.M
	h = a0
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a5)
	ak = 6
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a6)
	al = 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(a8)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a9)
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
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 0 {
		goto x
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l3))) = aU
x:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1418(m, b+64, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bx)
	P = *(*int32)(unsafe.Add(a, uint32(t+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto y
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = by
z:
	aR = float64(0)
	if base.F64_gt(l, aR)|base.F64_lt(l, aR) != 1 {
		e = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto A
	}
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, float64(0)) != 0 {
		e = O
		goto b
	}
	c = aS
A:
	if base.F64_le(c, float64(0)) != 0 {
		e = O
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(P)) != 0 {
		e = P
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(c)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 195 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bA)
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn2503(m, at, 67)
	a = m.M
	k = bf
k:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto l
	}
	aw = j & 3
	if uint32(j) < 4 {
		V = 0
		goto D
	}
	ax = 0
	S = k
	T = Q
E:
	v = i + S
	w = 4
	x = i + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bk)
	ay = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+ay))) = uint16(bl)
	az = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+ay))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bn)
	U = ax + w
	if j&-4 != U {
		ax = U
		S = S + az
		T = T + w
		goto E
	}
	if aw == 0 {
		goto l
	}
	V = U
D:
	aA = 4
	W = V + Q + i + aA
	X = k + V<<1 + i + aA
	aB = aw
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bo)
	aC = aB + -1
	if aC != 0 {
		W = W + 1
		X = X + 2
		aB = aC
		goto F
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
B:
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bB)
	aD = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aD != -1 {
		ac = aD
		goto G
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	C = float64(0)
	bp = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aE + base.I32_trunc_sat_f64_u(bC)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aE+(bq-z)+-4)))
	if A < bp {
		d = C
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aF {
		ab = aF
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bS)
	if 83 <= n {
		goto H
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto I
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aa = base.I32_trunc_sat_f64_s(D)
J:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
m:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aI = base.I32_trunc_sat_f64_s(d)
K:
	ac = aI
G:
	aT = float64(0)
	if P-e < ac {
		E = aT
		goto e
	}
	aJ = 1
	aK = ac << (uint(aJ) % 32)
	if aJ <= aK {
		goto L
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto f
	}
	Fn2501(m, 42, 5344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 5344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn982(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[50]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[1]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[4]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn2503(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn989(m, b+64, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bz
	goto z
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	aq = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ar = aq
P:
	e = ar
	goto b
M:
	aq = -2147483648
	goto N
O:
	ar = 0
	goto P
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[50]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[1]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[4]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn2503(m, av, 67)
	a = m.M
	k = bj
	goto k
H:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto Q
	}
	aG = 8
R:
	if n == 89 {
		goto S
	}
	aH = aG
T:
	o = aH
	goto d
Q:
	aG = 4
	goto R
S:
	aH = 2
	goto T
n:
	br = Fn2490(m, D)
	a = m.M
	aa = br
	goto J
I:
	if Z*o+z <= A {
		ab = Z
		goto m
	}
	d = C
	goto c
o:
	bs = Fn2490(m, d)
	a = m.M
	aI = bs
	goto K
L:
	aL = e<<1 + ap
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto U
	}
	aN = aM
V:
	aO = 2147483647
	if uint32(Y) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	B = 0
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t+4+B))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	if bt != bu {
		E = aT
		goto e
	}
	aQ = B + 2
	if aQ < aK {
		B = aQ
		goto Y
	}
	E = float64(1)
	goto e
U:
	aN = aL
	goto V
W:
	aP = Y
	goto X
}
func Fn1114(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(g+E)))
	af = h << 1
	ag = af + 6
	if uint32(ag) < 8193 {
		goto t
	}
	a5 = Fn2503(m, ag, 67)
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
	u = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	if bh != 0 {
		goto C
	}
	Fn2505(m)
	a = m.M
	goto l
q:
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto f
	}
	Fn2501(m, 42, 37224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 37224)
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
	Fn982(m, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	goto s
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+13)>>3))+uint32(_consts[50]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[1]))))
	F = ah * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	if !(uint32(a6) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = q + ai
		a7 = *(*int32)(unsafe.Add(a, _consts[4]))
		a8 = 67
		*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(q)>>4)))) = uint8(a8)
		i = q
		goto h
	}
	a9 = Fn2503(m, ai, 67)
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[50]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[1]))))
	V = ay * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if uint32(br) <= uint32(z) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))) = z + az
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = 67
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(z)>>4)))) = uint8(bt)
	B = z
	goto e
J:
	B = ax
	goto e
K:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bo
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	bT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bT) >> 20)
	bp = *(*int32)(unsafe.Add(a, _consts[53]))
	bq = Fn2475(m, bp, 16784746, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = l + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = y + aw
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(y)>>4)))) = uint8(av)
	ax = y
	goto m
C:
	bi = 0
	bP = *(*int64)(unsafe.Add(a, _consts[54]))
	bQ = *(*int64)(unsafe.Add(a, _consts[55]))
	aI = bP + bQ
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bR = *(*int64)(unsafe.Add(a, _consts[57]))
	if bR < 51 {
		aa = Y
		goto M
	}
	bS = *(*int64)(unsafe.Add(a, _consts[58]))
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
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, aI)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bj = Fn2525(m, o, av)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[50]))))
	bk = Fn2523(m, T)
	a = m.M
	if bk == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[1]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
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
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	if bv != 0 {
		goto Z
	}
	Fn2505(m)
	a = m.M
	goto n
aa:
	B = aC
	goto e
ab:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bC
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	bY = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(bY) >> 20)
	bD = *(*int32)(unsafe.Add(a, _consts[53]))
	bE = Fn2475(m, bD, 16784746, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = A + aB
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(A)>>4)))) = uint8(aA)
	aC = A
	goto o
Z:
	bw = 0
	bU = *(*int64)(unsafe.Add(a, _consts[54]))
	bV = *(*int64)(unsafe.Add(a, _consts[55]))
	aR = bU + bV
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bW = *(*int64)(unsafe.Add(a, _consts[57]))
	if bW < 51 {
		ad = ab
		goto ad
	}
	bX = *(*int64)(unsafe.Add(a, _consts[58]))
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
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, aR)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bx = Fn2525(m, p, aA)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[50]))))
	by = Fn2523(m, W)
	a = m.M
	if by == 0 {
		goto ab
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[1]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if uint32(bz) <= uint32(A) {
		p = aB
		goto n
	}
	goto ac
G:
	aG = S
	goto H
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, af, ag, z, A, ah, ai, B, aj, ak, al, am, an, ao int64
	var ap, b, C, d, c, D, aq, ar, i, E, F, G, H, p, q, I int32
	var as, J, at, au, K, L, N, r, av, O, aw, ax, s, P, ay, Q int32
	var az, aA, R, aB, aC, j, S, t, u, T, U, aD, V, aE, aF, W int32
	var X, Y, aG, aH, aI, aJ, Z, aa, ab, f, ac, k, v, w, x, ad int32
	var ae, aK, aL, y int32
	var l, aM, g, h, n, e, aN float64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn1507(m, b+112, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z == o {
		e = l
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = base.I32_trunc_sat_f64_u(aM)
	if z != 7 {
		goto g
	}
	if C == 0 {
		e = l
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	c = d + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aq
i:
	E = i + -1
	if E < 0 {
		n = l
		R = D
		goto j
	}
	F = 12
	G = c + F
	H = i
	g = l
	p = i*F + d + -4
	q = E
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if I != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	J = d + as + q*20
	L = J
	N = J + 18
m:
	r = H + -1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(av)
	if A == 5 {
		h = g
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	O = Fn1083(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[59]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if s != 0 {
		goto n
	}
	P = G
o:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		goto p
	}
	Q = 20
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay+Q*r+16))))
	if az&2 != 0 {
		h = g
		goto b
	}
	h = base.F64_convert_i32_s(O + 1)
b:
	if 0 < r {
		H = r
		g = h
		p = p + -12
		q = q + -1
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	n = h
	R = aA
j:
	if R&65535 != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aB
s:
	S = j + -1
	if S < 0 {
		e = n
		goto a
	}
	t = j*12 + d + -4
	u = S
	T = j
t:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if U != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = d + aD + u*20
	X = V
	Y = V + 18
v:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(aG)
	if B == 5 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aH = Fn1083(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if base.F64_le(n, base.F64_convert_i32_s(aH)) == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1135(m, b+80, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
d:
	Z = -1
	aa = T + Z
	if 0 < aa {
		t = t + -12
		u = u + Z
		T = aa
		goto t
	}
	e = n
a:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_u(e)
w:
	ac = base.I32_trunc_sat_f64_u(aN)
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	v = k + ac
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(f) {
		y = k
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(f) {
		y = k
		goto f
	}
	if uint32(w) < uint32(x) {
		goto x
	}
	ad = x
y:
	ae = (ad - f) << 3
	if ae == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, k+aK+f<<3, int32(0), ae)
z:
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	y = aL
f:
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
h:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = ar
	goto i
l:
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	au = *(*int32)(unsafe.Add(a, uint32(d+at+I*24)+8))
	K = p + au
	L = K
	N = K + 9
	goto m
c:
	return
n:
	P = d + ax + s*24 + 8
	goto o
p:
	Q = 12
	goto q
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = aC
	goto s
u:
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+aE+U*24)+8))
	W = t + aF
	X = W
	Y = W + 9
	goto v
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	ab = 0
B:
	f = ab
	goto w
A:
	ab = -1
	goto B
x:
	ad = w
	goto y
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1142(m, l0, b+112, b+96, b+80, l4)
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
	c = *(*int32)(unsafe.Add(a, _consts[5]))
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
	am = *(*int32)(unsafe.Add(a, _consts[59]))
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
	af = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1274(m, l0, b+64, b+48, b+32, l4)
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
	av = *(*int32)(unsafe.Add(a, _consts[59]))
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
	B = *(*int32)(unsafe.Add(a, _consts[59]))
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
	au = Fn2594(m, b+16, b)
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
	G = Fn1585(m, D, g, l4)
	a = m.M
	if G == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[59]))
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
func Fn1203(m *base.Module) int32 {
	a := m.M
	var F, G, b, c, h, H, o, I, J, p, K, q, i, f, r, L int32
	var N, s, O, P, Q, R, j, S, T, U, V, W, X, k, Y, g int32
	var t, Z, aa, ab, ac, ad, ae, d, af, ag, l, ah, ai, aj, ak, al int32
	var am, n, e, an, ao, ap, u, aq int32
	var v, w, x, y, ar, as, at, au, av, aw, ax, ay, az float64
	var z, A, B, C, D, E int64
	_, _, _, _, _, _, _, _, _, _, _ = F, H, J, S, V, Y, Z, ac, ah, ak, an
	F = 0
	G = m.G0
	b = G - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if h <= c {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto e
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*float64)(unsafe.Add(a, _consts[63]))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(w)+c<<1)+4)))
	q = o
	y = w
	i = I
f:
	switch i + -33 {
	case 0, 2, 3, 4, 5, 9, 10, 11, 13, 25, 26, 27, 28, 29, 30, 31, 61, 63, 93:
		goto g
	default:
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto h
	case 59:
		goto i
	}
c:
	Y = 0
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	if t <= g {
		d = -1
		goto d
	}
	au = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(au, float64(0)) != 0 {
		goto j
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	av = *(*float64)(unsafe.Add(a, _consts[63]))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(av)+g<<1)+4)))
	d = ab
d:
	*(*int32)(unsafe.Add(a, _consts[64])) = 1
	if d&-1024 != 55296 {
		e = d
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	if ag&144 == af {
		e = d
		goto a
	}
	l = g + 1
	if t <= l {
		e = d
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto k
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = *(*float64)(unsafe.Add(a, _consts[63]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(ay)+l<<1)+4)))
	n = aj
l:
	if n&64512 != 56320 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 2
	e = d<<10 + n + -56613888
a:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ao + ap
	u = e
m:
	m.G0 = b + 96
	return u
n:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = 4677990967628791808
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1174(m, k, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*float64)(unsafe.Add(a, _consts[63]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(x)+c)+4)))
	q = p
	y = x
	i = K
	goto f
g:
	j = c + 1
	if h <= j {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(ar, float64(0)) != 0 {
		goto o
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*float64)(unsafe.Add(a, _consts[63]))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(as)+j<<1)+4)))
	k = U
p:
	if k == i {
		goto n
	}
	goto c
h:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = 4677985470070652928
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1174(m, c, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = c + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	if h <= f {
		goto q
	}
	r = q + base.I32_trunc_sat_f64_u(y)
	if base.F64_eq(v, float64(0)) != 0 {
		goto r
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1)+4)))
	s = L
s:
	switch s&65535 + -68 {
	case 0, 12, 15, 19, 32, 44, 45, 47, 51:
		goto t
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	P = Fn1202(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	u = P
	goto m
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r+f)+4)))
	s = N
	goto s
t:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = 4677978873000886272
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1174(m, c, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
o:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	at = *(*float64)(unsafe.Add(a, _consts[63]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(at)+j)+4)))
	k = X
	goto p
j:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*float64)(unsafe.Add(a, _consts[63]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(aw)+g)+4)))
	d = ae
	goto d
k:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*float64)(unsafe.Add(a, _consts[63]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(az)+l)+4)))
	n = am
	goto l
}
func Fn1209(m *base.Module, l0 int32) {
	a := m.M
	var T, U, e, b, A, c, B, C, D, f, E, k, r, s, F, l int32
	var V, W, t, G, n, H, d, h, X, Y, I, u, J, o, v, K int32
	var i, Z, aa, w, p, L, N, x, O, P, Q, g, j, ab, ac, y int32
	var ad, ae int32
	var q, af, z float64
	var R, S int64
	_, _ = T, ad
	T = 0
	U = m.G0
	e = U - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	A = b + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = A
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	if c <= A {
		goto d
	}
	B = 0
	q = *(*float64)(unsafe.Add(a, _consts[62]))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*float64)(unsafe.Add(a, _consts[63]))
	D = base.I32_trunc_sat_f64_u(af)
	f = C + D
	E = 1
	k = B
	r = f + b<<(uint(E)%32) + 6
	s = f + 5
	F = -1
	l = B
e:
	if base.F64_eq(q, float64(0)) != 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	t = V
g:
	if uint32(t+-58) < 4294967286 {
		goto h
	}
	G = 2
	*(*int32)(unsafe.Add(a, _consts[60])) = b + l + G
	if k < 214748364 {
		goto i
	}
	n = k
j:
	H = l + 1
	if b-c+E+H != 0 {
		k = n
		r = r + G
		s = s + 1
		F = n
		l = H
		goto e
	}
	d = c
	h = n
k:
	if -1 < h {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	z = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = e + 32
	return
m:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = R
	S = 4673724862513020928
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	Fn1174(m, y, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if c <= d {
		goto b
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1)+4)))
	I = X
p:
	if I != 44 {
		goto b
	}
	u = d + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = u
	if c <= u {
		g = u
		j = -1
		goto c
	}
	J = 0
	o = J
	v = D + d<<1 + C + 6
	K = -1
	i = d + 2
q:
	if base.F64_eq(q, float64(0)) != 0 {
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = Z
s:
	if uint32(w+-58) < 4294967286 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = i
	if o < 214748364 {
		goto u
	}
	p = o
v:
	L = 1
	N = i + L
	if J-c+N != L {
		o = p
		v = v + 2
		K = p
		i = N
		goto q
	}
	x = p
	O = c
w:
	P = -1
	if P < x {
		goto x
	}
	Q = P
y:
	g = O
	j = Q
c:
	if c <= g {
		goto z
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto A
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1)+4)))
	y = ab
B:
	if y == 125 {
		goto C
	}
z:
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	z = float64(0)
	goto a
h:
	d = b + l + 1
	h = F
	goto k
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	t = W
	goto g
i:
	n = k*10 + t + -48
	goto j
b:
	g = d
	j = h
	goto c
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+d)+4)))
	I = Y
	goto p
t:
	x = K
	O = i + -1
	goto w
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+i+3))))
	w = aa
	goto s
u:
	p = o*10 + w + -48
	goto v
x:
	Q = x
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[60])) = g + 1
	if j == -1 {
		goto D
	}
	if j < h {
		goto m
	}
D:
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = j
	*(*int32)(unsafe.Add(a, _consts[67])) = h
	z = float64(1)
	goto a
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+4)))
	y = ac
	goto B
n:
	return
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, g, h, l, n, o, p, q, r, s, t, u, i, j, v, w int64
	var k, x, y, z, A, B, C, D, d, e, E, F, G, H, I, J int64
	var K, L int64
	var N, a, f, O, P, Q, R, S int32
	var T float64
	c = 0
	N = m.G0
	a = N - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == 0) != 0 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	h = 4674738612233830400
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn1164(m, a+304, a+176, a+160)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if o&4294967167 != 67 {
		goto d
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
e:
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	i = 4674740811257085952
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn1164(m, a+240, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	if k&4294967167 != 67 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	d = 4674743010280341504
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn1167(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn1167(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn1167(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn2501(m, 42, 32728)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	Fn982(m, a+240, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn982(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, o, p, q, r, s, h, i, t, u, v, d, w, x int64
	var j, y, z, k, A, B, C, D, l, n, E, F int64
	var G, b, g, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V int32
	var W, X, Y float64
	e = 0
	G = m.G0
	b = G - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == e {
		goto d
	}
	if f != 7 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto d
	}
f:
	g = base.I32_wrap_i64(f)
	if uint32(g+-1) < 2 {
		goto e
	}
	if g == 195 {
		goto e
	}
	if g != 67 {
		goto g
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn1365(m, b+240, b+176, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	if base.I32_wrap_i64(h) != 72 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(X))+12))
	if J != 0 {
		goto c
	}
	Fn1412(m, b+224, 72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn1328(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	O = Fn2607(m, b+128, b+112)
	a = m.M
	switch O {
	case 0, 2:
		goto c
	default:
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1069(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
d:
	Fn2501(m, 42, 5200)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	goto h
a:
	return
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	k = 4674792488303591424
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1121(m, b+256, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if R != 6 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1693(m, b+304, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if T != 0 {
		goto j
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4674551695257108480
		goto b
	}
j:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1169(m, l0, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1316(m *base.Module) int32 {
	b := m.M
	var y, a, e, z, A, c, B, d, f, g, h, C, D, E, F, G int32
	var H, I, J, K, i int32
	var j, k, l, n, o, L, p, q, r, s, N, O, t, u, v, P int64
	var Q, R, S, T, w, x, U, V, W, X int64
	y = m.G0
	a = y - 400
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[68]))
	if e != 0 {
		i = e
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[5]))
	A = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	c = Fn2481(m, A, 7)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = z + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[68])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	j = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 4678189979233419264
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	Fn1312(m, a+384, a+192, a+176, a+160, 10)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	r = 4678191078745047040
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	Fn1312(m, a+384, a+144, a+128, a+112, 10)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[69]))
	if E != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[69])) = 1
	t = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	Fn1129(m, a+384, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 4644477853214179328
	G = Fn1316(m)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(G)
	v = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	Fn1516(m, a+320, a+80, a+64, a+48, 0)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	x = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = x
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn1312(m, a+384, a+32, a+16, a, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, _consts[68]))
	i = K
b:
	m.G0 = a + 400
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, c, d, H, l, n, I, J, K, L, N, O, o, p, q int32
	var r, s, P, Q, t, u, v, w, R, e, x, y, S, z, h, i int32
	var j, A, k int32
	var T, U, f, V, g, W float64
	var X, Y, B, Z, aa, ab, ac, ad, C, ae, af, ag, ah, D, E, ai int64
	var aj, ak, al, F int64
	G = m.G0
	b = G - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = c + base.I32_trunc_sat_f64_u(T)
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c + H
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	J = Fn1376(m, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(J)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	L = Fn1377(m, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+I+L<<2))) = -1
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 1 {
		o = l3
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn1001(m, b+144, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 144
f:
	U = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.F64_add(base.F64_mul(U, float64(8)), base.F64_convert_i32_s(n))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	r = base.I32_trunc_sat_f64_s(f)
g:
	*(*int64)(unsafe.Add(a, uint32(c+r))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	if C == 1 {
		t = l3
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1001(m, b+144, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = b + 144
i:
	V = *(*float64)(unsafe.Add(a, uint32(t)))
	g = base.F64_add(base.F64_mul(V, float64(8)), base.F64_convert_i32_s(P))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto d
	}
	w = base.I32_trunc_sat_f64_s(g)
j:
	*(*int64)(unsafe.Add(a, uint32(c+w))) = -2251799813685248
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R + 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(e)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	x = Fn2607(m, b+16, b)
	a = m.M
	if x != 2 {
		z = x
		goto k
	}
	if E == 2 {
		goto b
	}
	if E&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	y = base.I32_trunc_sat_f64_u(W)
	if y == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y)))
	z = base.B2i32(S == 0)
k:
	if z == 0 {
		goto b
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h <= e {
		k = e
		goto e
	}
	i = e
	j = c + (n + e<<3)
m:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	if al != -1 {
		k = i
		goto e
	}
	A = i + 1
	if h != A {
		i = A
		j = j + 8
		goto m
	}
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 160
	return
a:
	return
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	p = 2147483647
o:
	if base.F64_ne(f, f) != 0 {
		goto p
	}
	q = p
q:
	r = q
	goto g
n:
	p = -2147483648
	goto o
p:
	q = 0
	goto q
d:
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	u = 2147483647
s:
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	v = u
u:
	w = v
	goto j
r:
	u = -2147483648
	goto s
t:
	v = 0
	goto u
}
func Fn1412(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn1316(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	ad = Fn1326(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
b:
	b = Fn1341(m)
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
	ab = Fn1328(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	return
B:
	Z = Fn1359(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
A:
	X = Fn1358(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
z:
	V = Fn1357(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
y:
	T = Fn1355(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
x:
	R = Fn1356(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
w:
	P = Fn1349(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
v:
	N = Fn1332(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
u:
	K = Fn1345(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
t:
	I = Fn1334(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
s:
	G = Fn1347(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
r:
	E = Fn1310(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
q:
	C = Fn1313(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
p:
	A = Fn1330(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
o:
	y = Fn1351(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn1354(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn1352(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn1323(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn1339(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
j:
	o = Fn1318(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
i:
	l = Fn1337(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
C:
	j = Fn1315(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn1319(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
g:
	f = Fn1343(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, w, x, o, y, z, A, B, C, p, D, E, F, G, H, q int64
	var I, J, K, d, r, s, L, N, O, P int64
	var Q, b, e, c, l, R, f, S, g, t, T, U, V, W, h, X int32
	var i, u, Y, Z, aa, j, ab, k, v, ac, ad, ae int32
	var af, ag, ah float64
	n = 0
	Q = m.G0
	b = Q - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	c = e + l1
	af = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = af
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(l)
	switch l + -67 {
	case 0:
		goto c
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	default:
	}
	if l == 195 {
		goto f
	}
d:
	Fn2501(m, 42, 33456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ah
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 336
	return
f:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	j = Fn2481(m, aa, 72)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	Fn2575(m, j, v, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(j)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1166(m, b+304, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	h = Fn2481(m, W, 72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn2575(m, h, u, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1103(m, b+304, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	f = Fn2481(m, R, 72)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn2575(m, f, t, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(f)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn1120(m, b+304, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, h, v, i, w, x, k, l, j, d, y, z, A, B, c int32
	var C, n, e, o, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R float64
	var p, q, r, S, T, U, V, W, X, s, t, Y, Z, aa, ab, ac int64
	var ad, ae, af, f, g, ag, ah int64
	u = m.G0
	b = u - 288
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(P) == 0) != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	if i&-129 == 67 {
		goto c
	}
	if i < 6 {
		goto c
	}
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Q) == 0) != 0 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn1139(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn1465(m, b+240, b+128, b+112, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4678328517698519040
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(R))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[1]))))
	j = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(y) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = d + l
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(d)>>4)))) = uint8(A)
	c = d
f:
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	e = n + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	o = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, n+o, int32(0), int32(56))
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn2578(m, c, 0, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn2578(m, c, 1, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn2578(m, c, 2, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn2578(m, c, 3, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn2578(m, c, 4, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2578(m, c, 5, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2578(m, c, 6, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 288
	return
c:
	Fn2501(m, 42, 41048)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn1466(m, b+272, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2501(m, 42, 41000)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 40960)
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
e:
	B = Fn2503(m, l, 72)
	a = m.M
	c = B
	goto f
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, h, v, i, w, x, k, l, j, d, y, z, A, B, c int32
	var C, n, e, o, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R float64
	var p, q, r, S, T, U, V, W, X, s, t, Y, Z, aa, ab, ac int64
	var ad, ae, af, f, g, ag, ah int64
	u = m.G0
	b = u - 288
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(P) == 0) != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	if i&-129 == 67 {
		goto c
	}
	if i < 6 {
		goto c
	}
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Q) == 0) != 0 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn1139(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn1465(m, b+240, b+128, b+112, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4678329617210146816
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(R))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[1]))))
	j = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(y) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = d + l
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(d)>>4)))) = uint8(A)
	c = d
f:
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	e = n + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	o = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, n+o, int32(0), int32(56))
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn2578(m, c, 0, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn2578(m, c, 1, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn2578(m, c, 2, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn2578(m, c, 3, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn2578(m, c, 4, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2578(m, c, 5, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2578(m, c, 6, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 288
	return
c:
	Fn2501(m, 42, 41048)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn1466(m, b+272, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2501(m, 42, 41000)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 40960)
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
e:
	B = Fn2503(m, l, 72)
	a = m.M
	c = B
	goto f
}
func Fn1508(m *base.Module, l0 int32) {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[1]))))
	j = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(B) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = f + n
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = 7
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(f)>>4)))) = uint8(D)
	g = f
c:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(g)
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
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
	d = *(*int32)(unsafe.Add(a, _consts[5]))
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if t != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = -536561674311328
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = -536561674311344
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = -536561674311360
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = -536561674311376
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = -536561674311384
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = -536561674311616
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = -536561674311400
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = -536561674311408
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = -536561674311432
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = -536561674311448
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = -536561674311464
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = -536561674311472
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = -536561674311480
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = -536561674311496
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = -536561674311512
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = -536561674311520
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 4507585357021200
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
	Fn1456(m, b+80, b+48, 1049416, b+32)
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
	Fn1148(m, b+80, b+16, b)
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
	E = Fn2503(m, n, 7)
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
func Fn1512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, g, q, r, s, t, u, v, w, x, h, e, i, j, y int64
	var z, k, A, B, C, D, E, F, G, l, n, H, I int64
	var J, b, d, o, K, L, N, c, O, P, Q, R, S, T, U int32
	var V, W, X, Y float64
	f = 0
	J = m.G0
	b = J - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	d = base.I32_wrap_i64(g)
	if 4294967283 < uint32(d+-92) {
		goto b
	}
	o = d + -11
	if 27 < uint32(o) {
		goto e
	}
	if int32(1)<<(uint(o)%32)&134217731 != 0 {
		goto b
	}
e:
	switch d + -67 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto f
	default:
	}
	if d == 195 {
		goto b
	}
f:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn1121(m, b+224, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if L != 6 {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn1693(m, b+208, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	c = base.I32_wrap_i64(e)
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(V) == 0) != 0 {
		goto c
	}
	i = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1139(m, b+208, b+96, b+80, 1083501751)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	if base.B2i32(uint32(c+-92) < 4294967284)&(base.B2i32(c != 72)&base.B2i32(c != 38)&base.B2i32(uint32(c+-13) < 4294967294)) != 0 {
		goto h
	}
	if k&4294967295 != 6 {
		goto b
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1465(m, b+208, b+16, b, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	W = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
d:
	m.G0 = b + 256
	return
c:
	Fn2501(m, 42, 4176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 4072)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(Q+-11) {
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn1458(m, b+208, b+32, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		X = *(*float64)(unsafe.Add(a, uint32(b)+208))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(X))
		goto d
	}
a:
	return
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn1465(m, b+208, b+64, b+48, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	Y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Y))
	goto d
}
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, d, c, e, n, J, s, K, L, N, O, aU int32
	var P, Q, aV, R, S, aW, aX, aY, T, aZ, a0, t, a1, a2, a3, u int32
	var a4, a5, U, a6, a7, a8, a9, v, w, ba, bb, V, bc, h, bd, W int32
	var X, be, Y, Z, aa, bf, bg, bh, bi, ab, bj, ac, ad, bk, bl, bm int32
	var ae, af, bn, x, bo, bp, bq, y, br, bs, ag, bt, bu, f, ah, ai int32
	var i, aj, ak, al, z, am, g, A, an, ao, ap, aq, ar, B, j, C int32
	var as, at, au, av, D, o, k, aw, ax, ay, E, F, az, aA, aB, aC int32
	var aD, G, p, aE, aF, bv, aG, q, H, bw, aH, I, aI, aJ, l, aK int32
	var aL, r, aM, aN, bx int32
	var by, bz, bA, bB float64
	var aO, bC, bD, bE, bF, aP, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR int64
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	f = aS
c:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(l2)
	ah = *(*int32)(unsafe.Add(a, uint32(f+l4)+64))
	if ah != 0 {
		aN = ah
		goto j
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	ai = b + 48
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = i + l4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if ak != 0 {
		aM = ak
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if al == 5 {
		r = 0
		goto e
	}
	bB = *(*float64)(unsafe.Add(a, uint32(ai)))
	z = base.I32_trunc_sat_f64_u(bB)
	am = 2147483647
	if uint32(z) < uint32(am) {
		goto l
	}
	g = am
m:
	A = *(*int32)(unsafe.Add(a, uint32(i+z)))
	if al != 67 {
		goto n
	}
	an = 1
	ao = A << (uint(an) % 32)
	if an <= ao {
		goto o
	}
	l = 374761393
d:
	aK = (int32(uint32(l)>>15) ^ l) * -2048144777
	aL = (int32(uint32(aK)>>13) ^ aK) * -1028477379
	r = int32(uint32(aL)>>16) ^ aL
e:
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = r
	aM = r
k:
	aN = aM
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn1162(m, l0, b+32, b+16, b, aN, l4, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto p
	}
f:
	m.G0 = b + 80
	return
i:
	aT = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(by)
	if c == aT {
		f = d
		goto c
	}
	e = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if n == 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d+l4+n<<2&28)))
	if int32(uint32(s)>>16) != n {
		goto q
	}
	K = d + J
	L = s & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(K+O+s&65528+8))) = bz
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(N) {
		goto b
	}
	aU = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P == aU {
		goto b
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	R = int32(uint32(c) >> 5)
	S = aV + R&134217472 + R&224
	bC = *(*int64)(unsafe.Add(a, uint32(S)))
	bD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(bD^-1) == 0 {
		goto s
	}
r:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
s:
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aY+Q))))
	if T == 7 {
		goto b
	}
	if T == 246 {
		goto b
	}
	aZ = 7
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	t = int32(uint32(c) >> 13)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+t))))
	switch a1 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto f
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[94]))
	v = l4 + 20
v:
	w = d + v
	ba = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ba != n {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if bb == a9 {
		goto x
	}
w:
	V = v + 12
	if l4+44 <= V {
		f = d
		goto c
	}
	v = V
	goto v
g:
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>4)))) = uint8(aZ)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto g
t:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[95]))
	u = a3 + t*12
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if a4&8 == a2 {
		U = t
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	U = a5
y:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a7 = base.I32_rem_u_s(c-U<<13, a6)
	if a7 == 0 {
		goto g
	}
	goto b
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc != 0 {
		f = d
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(bd&65535) <= uint32(h) {
		f = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+W)+4)))
	if base.B2i32(W == X)|int32(uint32(be&16)>>4) == X {
		f = d
		goto c
	}
	Y = d + J
	Z = 3
	aa = h << (uint(Z) % 32)
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(Y+aa+h&65528+8))) = bA
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+h+aa&524224))) = uint8(aP)
	bf = h + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bg)
	if uint32(base.I32_wrap_i64(aP)) < uint32(Z) {
		goto a
	}
	bh = 7
	if c == 0 {
		goto a
	}
	bi = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == bi {
		goto a
	}
	if uint32(c) < uint32(ab) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = int32(uint32(c) >> 5)
	ad = bj + ac&134217472 + ac&224
	bG = *(*int64)(unsafe.Add(a, uint32(ad)))
	bH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
A:
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = bm + int32(uint32(c)>>4)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 7 {
		goto a
	}
	if af == 246 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[93]))
	x = int32(uint32(c) >> 13)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+x))))
	switch bo + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
a:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bh)
	goto a
C:
	if c&8191 != 0 {
		goto a
	}
	goto h
B:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[95]))
	y = bq + x*12
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if br&8 == bp {
		ag = x
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ag = bs
D:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bu = base.I32_rem_u_s(c-ag<<13, bt)
	if bu == 0 {
		goto h
	}
	goto a
l:
	g = z
	goto m
n:
	G = g + A
	if A < 4 {
		q = g
		H = 374761393
		goto E
	}
	p = g
	aE = 374761393
F:
	aF = p + 4
	bv = *(*int32)(unsafe.Add(a, uint32(i+4+p)))
	aG = base.I32_rotl(bv*-1028477379+aE, int32(17)) * 668265263
	if p+8 <= G {
		p = aF
		aE = aG
		goto F
	}
	q = aF
	H = aG
E:
	if G == q {
		I = H
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+q)+4))
	aH = -1
	I = base.I32_rotl(bw&int32(int64(aH<<(uint((G-q)<<3)%32))^int64(aH))*-1028477379+H, int32(17)) * 668265263
G:
	aI = (int32(uint32(I)>>15) ^ I) * -2048144777
	aJ = (int32(uint32(aI)>>13) ^ aI) * -1028477379
	r = int32(uint32(aJ)>>16) ^ aJ
	goto e
o:
	ap = g + ao
	aq = 0
	ar = aq
	B = aq
	j = g + 2
	C = 374761393
H:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i+j+2))))
	at = int32(int64(as&255<<(uint(B)%32)) | int64(ar))
	au = B + 8
	if au != 32 {
		D = at
		o = au
		k = C
		goto I
	}
	av = 0
	D = av
	o = av
	k = base.I32_rotl(at*-1028477379+C, int32(17)) * 668265263
I:
	aw = int32(uint32(as) >> 8)
	if aw == 0 {
		E = D
		F = o
		goto J
	}
	ax = int32(int64(aw<<(uint(o)%32)) | int64(D))
	ay = o + 8
	if ay == 32 {
		goto K
	}
	E = ax
	F = ay
J:
	if ap <= j {
		goto L
	}
	aB = E
	aC = F
	aD = k
M:
	ar = aB
	B = aC
	j = j + 2
	C = aD
	goto H
L:
	if F == 0 {
		l = k
		goto d
	}
	l = base.I32_rotl(E*-1028477379+k, int32(17)) * 668265263
	goto d
K:
	az = base.I32_rotl(ax*-1028477379+k, int32(17)) * 668265263
	aA = 0
	if j < ap {
		aB = aA
		aC = aA
		aD = az
		goto M
	}
	l = az
	goto d
p:
	return
}
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, bw, bx, aj, F, by, bz, ak, al, G, am, H, an, ao, s, ap int64
	var aq, ar, bA, bB, bC, as, I, bD, bE, at, au, J, av, K, aw, ax int64
	var t, ay, az, aA, bF, bG, bH, aB, L, bI, bJ, aC, aD, N, aE, O int64
	var aF, aG, u, aH, aI, aJ, bK, bL, bM, aK, P, bN, bO, aL, aM, Q int64
	var aN, R, aO, aP, v, aQ, aR, aS, bP int64
	var S, T, c, bQ, aT, d, aU, e float64
	var aV, aW, b, U, aX, aY, aZ, a0, f, a1, a2, g, bR, w, V, bS int32
	var a3, x, a4, a5, bT, h, n, bU, bV, bW, W, bX, a6, X, y, bY int32
	var bZ, a7, b0, b1, b2, b3, a8, a9, b4, i, o, b5, b6, b7, Y, b8 int32
	var ba, Z, z, b9, ca, bb, cb, cc, cd, ce, bc, bd, aa, A, cf, cg int32
	var ch, be, ci, j, p, cj, ck, cl, ab, cm, bf, ac, B, cn, co, bg int32
	var cp, cq, cr, cs, k, ad, bh, bi, C, ae, ct, bj, bk, bl, bm, bn int32
	var bo, bp, af, D, cu, cv, cw, bq, cx, l, q, cy, cz, cA, ag, cB int32
	var br, ah, E, cC, cD, bs, cE, cF, cG, cH, r, bt, bu, bv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bV, b0, b3, b6, cb, ce, ck, cp, cs, cz, cE, cH
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.F64_sub(S, T)
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	b = base.I32_trunc_sat_f64_s(c)
p:
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(bQ)
	aX = 2147483647
	if uint32(U) < uint32(aX) {
		goto q
	}
	aY = aX
r:
	aT = base.F64_convert_i32_u(aY)
	d = base.F64_add(base.F64_add(S, S), aT)
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	f = base.I32_trunc_sat_f64_s(d)
s:
	aU = base.F64_add(T, T)
	e = base.F64_add(aU, aT)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	g = base.I32_trunc_sat_f64_s(e)
t:
	bR = base.B2i32(f <= g)
	if f <= g {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	V = g
u:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(w+4+V))))
	if 255 < uint32(bS) {
		goto v
	}
	a3 = V + 2
	if f <= a3 {
		goto f
	}
	V = a3
	goto u
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	aV = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	aW = aV
z:
	b = aW
	goto p
w:
	aV = -2147483648
	goto x
y:
	aW = 0
	goto z
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	aZ = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	a0 = aZ
D:
	f = a0
	goto s
q:
	aY = U
	goto r
A:
	aZ = -2147483648
	goto B
C:
	a0 = 0
	goto D
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	a1 = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	a2 = a1
H:
	g = a2
	goto t
E:
	a1 = -2147483648
	goto F
G:
	a2 = 0
	goto H
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	if b < 1 {
		goto g
	}
	if x == 0 {
		goto g
	}
	bt = 4
	base.MemoryCopy(m, w+r+bt, w+base.I32_trunc_sat_f64_u(base.F64_add(aU, base.F64_convert_i32_u(U+bt))), x)
g:
	bu = 0
	if bu < b {
		goto I
	}
	bv = bu
J:
	*(*int32)(unsafe.Add(a, uint32(w+r))) = bv
	return
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[50]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[1]))))
	af = bo * 12
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	if uint32(cu) <= uint32(D) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2]))) = D + bp
	cv = *(*int32)(unsafe.Add(a, _consts[4]))
	cw = 67
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(D)>>4)))) = uint8(cw)
	r = D
	goto a
f:
	a8 = b + 6
	if uint32(a8) < 8193 {
		goto M
	}
	a9 = 195
	b4 = m.G0
	i = b4 - 32
	m.G0 = i
	o = a8
h:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b5 != 0 {
		goto N
	}
	Fn2505(m)
	a = m.M
	goto h
v:
	x = b << 1
	a4 = x + 6
	if uint32(a4) < 8193 {
		goto K
	}
	a5 = 67
	bT = m.G0
	h = bT - 32
	m.G0 = h
	n = a4
i:
	bU = *(*int32)(unsafe.Add(a, _consts[7]))
	if bU != 0 {
		goto O
	}
	Fn2505(m)
	a = m.M
	goto i
P:
	r = a7
	goto a
Q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bA = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
	b3 = Fn2475(m, b2, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = y + a6
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(y)>>4)))) = uint8(a5)
	a7 = y
	goto j
O:
	bV = 0
	bw = *(*int64)(unsafe.Add(a, _consts[54]))
	bx = *(*int64)(unsafe.Add(a, _consts[55]))
	aj = bw + bx
	F = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	by = *(*int64)(unsafe.Add(a, _consts[57]))
	if by < 51 {
		H = F
		goto S
	}
	bz = *(*int64)(unsafe.Add(a, _consts[58]))
	ak = bz << 1
	al = 134217728
	if ak < al {
		goto T
	}
	G = al
U:
	if F < G {
		goto V
	}
	am = F
W:
	H = am
S:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(ao) < uint64(an) {
		goto X
	}
	s = 0
Y:
	ap = 1048576
	if uint64(ap) < uint64(s) {
		goto Z
	}
	aq = ap
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ar = H
ac:
	if aj < ar {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, aj)
	a = m.M
ad:
	if uint32(n) < 8193 {
		goto ae
	}
	bW = Fn2525(m, n, a5)
	a = m.M
	a7 = bW
	goto j
T:
	G = ak
	goto U
V:
	am = G
	goto W
X:
	s = int64(uint64(an-ao) >> 2)
	goto Y
Z:
	aq = s
	goto aa
ab:
	ar = aq
	goto ac
ae:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[50]))))
	bX = Fn2523(m, W)
	a = m.M
	if bX == 0 {
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[1]))))
	X = W * 12
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if uint32(bY) <= uint32(y) {
		n = a6
		goto i
	}
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if f <= g {
		goto af
	}
	bh = 2147483647
	if uint32(k) < uint32(bh) {
		goto ag
	}
	bi = bh
ah:
	C = bi
	ae = g
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ad+4+ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad+C)+4)) = uint8(ct)
	bj = C + 1
	if bj < C {
		goto aj
	}
	bk = bj
ak:
	bl = ae + 2
	if bl < f {
		C = bk
		ae = bl
		goto ai
	}
af:
	bm = 0
	if bm < b {
		goto al
	}
	bn = bm
am:
	*(*int32)(unsafe.Add(a, uint32(ad+k))) = bn
	return
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[50]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[1]))))
	aa = bc * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if uint32(cf) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))) = A + bd
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(A)>>4)))) = uint8(ch)
	k = A
	goto b
ao:
	k = bb
	goto b
ap:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bF = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bF) >> 20)
	cd = *(*int32)(unsafe.Add(a, _consts[53]))
	ce = Fn2475(m, cd, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2]))) = z + ba
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(z)>>4)))) = uint8(a9)
	bb = z
	goto k
N:
	b6 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[54]))
	bC = *(*int64)(unsafe.Add(a, _consts[55]))
	as = bB + bC
	I = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bD = *(*int64)(unsafe.Add(a, _consts[57]))
	if bD < 51 {
		K = I
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, _consts[58]))
	at = bE << 1
	au = 134217728
	if at < au {
		goto as
	}
	J = au
at:
	if I < J {
		goto au
	}
	av = I
av:
	K = av
ar:
	aw = 134217728
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(ax) < uint64(aw) {
		goto aw
	}
	t = 0
ax:
	ay = 1048576
	if uint64(ay) < uint64(t) {
		goto ay
	}
	az = ay
az:
	if uint64(t) < uint64(K) {
		goto aA
	}
	aA = K
aB:
	if as < aA {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, as)
	a = m.M
aC:
	if uint32(o) < 8193 {
		goto aD
	}
	b7 = Fn2525(m, o, a9)
	a = m.M
	bb = b7
	goto k
as:
	J = at
	goto at
au:
	av = J
	goto av
aw:
	t = int64(uint64(aw-ax) >> 2)
	goto ax
ay:
	az = t
	goto az
aA:
	aA = az
	goto aB
aD:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[50]))))
	b8 = Fn2523(m, Y)
	a = m.M
	if b8 == 0 {
		goto ap
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[1]))))
	Z = Y * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	if uint32(b9) <= uint32(z) {
		o = ba
		goto h
	}
	goto aq
an:
	be = 195
	ci = m.G0
	j = ci - 32
	m.G0 = j
	p = bd
l:
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	if cj != 0 {
		goto aE
	}
	Fn2505(m)
	a = m.M
	goto l
aF:
	k = bg
	goto b
aG:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	bK = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bK) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[53]))
	cs = Fn2475(m, cr, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))) = B + bf
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(B)>>4)))) = uint8(be)
	bg = B
	goto m
aE:
	ck = 0
	bG = *(*int64)(unsafe.Add(a, _consts[54]))
	bH = *(*int64)(unsafe.Add(a, _consts[55]))
	aB = bG + bH
	L = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bI = *(*int64)(unsafe.Add(a, _consts[57]))
	if bI < 51 {
		O = L
		goto aI
	}
	bJ = *(*int64)(unsafe.Add(a, _consts[58]))
	aC = bJ << 1
	aD = 134217728
	if aC < aD {
		goto aJ
	}
	N = aD
aK:
	if L < N {
		goto aL
	}
	aE = L
aM:
	O = aE
aI:
	aF = 134217728
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(aG) < uint64(aF) {
		goto aN
	}
	u = 0
aO:
	aH = 1048576
	if uint64(aH) < uint64(u) {
		goto aP
	}
	aI = aH
aQ:
	if uint64(u) < uint64(O) {
		goto aR
	}
	aJ = O
aS:
	if aB < aJ {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, aB)
	a = m.M
aT:
	if uint32(p) < 8193 {
		goto aU
	}
	cl = Fn2525(m, p, be)
	a = m.M
	bg = cl
	goto m
aJ:
	N = aC
	goto aK
aL:
	aE = N
	goto aM
aN:
	u = int64(uint64(aF-aG) >> 2)
	goto aO
aP:
	aI = u
	goto aQ
aR:
	aJ = aI
	goto aS
aU:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[50]))))
	cm = Fn2523(m, ab)
	a = m.M
	if cm == 0 {
		goto aG
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[1]))))
	ac = ab * 12
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	if uint32(cn) <= uint32(B) {
		p = bf
		goto l
	}
	goto aH
ag:
	bi = k
	goto ah
aj:
	bk = 2147483647
	goto ak
al:
	bn = b
	goto am
L:
	bq = 67
	cx = m.G0
	l = cx - 32
	m.G0 = l
	q = bp
n:
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	if cy != 0 {
		goto aV
	}
	Fn2505(m)
	a = m.M
	goto n
aW:
	r = bs
	goto a
aX:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	bP = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bP) >> 20)
	cG = *(*int32)(unsafe.Add(a, _consts[53]))
	cH = Fn2475(m, cG, 16784746, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))) = E + br
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(E)>>4)))) = uint8(bq)
	bs = E
	goto o
aV:
	cz = 0
	bL = *(*int64)(unsafe.Add(a, _consts[54]))
	bM = *(*int64)(unsafe.Add(a, _consts[55]))
	aK = bL + bM
	P = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	bN = *(*int64)(unsafe.Add(a, _consts[57]))
	if bN < 51 {
		R = P
		goto aZ
	}
	bO = *(*int64)(unsafe.Add(a, _consts[58]))
	aL = bO << 1
	aM = 134217728
	if aL < aM {
		goto a0
	}
	Q = aM
a1:
	if P < Q {
		goto a2
	}
	aN = P
a3:
	R = aN
aZ:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(aP) < uint64(aO) {
		goto a4
	}
	v = 0
a5:
	aQ = 1048576
	if uint64(aQ) < uint64(v) {
		goto a6
	}
	aR = aQ
a7:
	if uint64(v) < uint64(R) {
		goto a8
	}
	aS = R
a9:
	if aK < aS {
		goto ba
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, aK)
	a = m.M
ba:
	if uint32(q) < 8193 {
		goto bb
	}
	cA = Fn2525(m, q, bq)
	a = m.M
	bs = cA
	goto o
a0:
	Q = aL
	goto a1
a2:
	aN = Q
	goto a3
a4:
	v = int64(uint64(aO-aP) >> 2)
	goto a5
a6:
	aR = v
	goto a7
a8:
	aS = aR
	goto a9
bb:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[50]))))
	cB = Fn2523(m, ag)
	a = m.M
	if cB == 0 {
		goto aX
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[1]))))
	ah = ag * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if uint32(cC) <= uint32(E) {
		q = br
		goto n
	}
	goto aY
I:
	bv = b
	goto J
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, c, u, f, v, w, x, y, g, z, d, h, A, B, i int32
	var j, k, l, C, D, E, F int32
	var e, n, G, H, I, J, K, L, N, O, P, Q, o, R, S, p int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var q, af, ag, ah, ai, r, s float64
	t = m.G0
	b = t - 240
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	n = e & 4294967295
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G&4294967167 == 67 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
e:
	if c != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	if n != 9 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1507(m, b+224, b+128)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(af)
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+f))))
	if w != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	p = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1164(m, b+208, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 6 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ag) != 62872 {
		goto a
	}
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = z + base.I32_trunc_sat_f64_u(ah)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if A == g {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1193(m, l0, b+48, b+32, 1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	m.G0 = b + 240
	return
c:
	Fn2501(m, 42, 30696)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn982(m, b+224, b+144)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
b:
	return
a:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1536(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto j
	}
	r = float64(0)
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if E == 7 {
		goto l
	}
	s = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
i:
	if h&33 == 0 {
		l = g
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if j < i {
		goto o
	}
	k = j
p:
	l = k
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1014(m, l0, b+16, b, 1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto d
o:
	k = i
	goto p
j:
	r = float64(1)
	goto k
l:
	s = r
	goto m
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, j, v, w, k, l, p, q, h, e, i int32
	var x, y, z, A, B, C, D, E, F, G, r, n int64
	var d, f, H, I, J, g, K, o, c float64
	s = m.G0
	b = s - 48
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 1 {
		j = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	j = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 1 {
		k = l2
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	k = b + 32
c:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if base.F64_eq(f, f)&base.F64_eq(d, d) != 0 {
		goto g
	}
	c = base.F64_add(d, f)
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn989(m, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = b + 32
		goto b
	}
h:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn989(m, b+32, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	k = b + 32
	goto c
g:
	r = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(r) >> 32))
	p = base.I32_wrap_i64(r)
	if l+-1072693248|p == 0 {
		H = Fn899(m, d)
		a = m.M
		c = H
		goto a
	}
	q = int32(uint32(l)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	h = q | base.I32_wrap_i64(int64(uint64(n)>>63))
	e = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if e|base.I32_wrap_i64(n) != 0 {
		goto i
	}
	switch h {
	default:
		o = d
	case 2:
		goto j
	case 3:
		goto k
	}
d:
	c = o
	goto a
i:
	i = l & 2147483647
	if i|p != 0 {
		goto l
	}
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
k:
	c = float64(-3.141592653589793)
	goto a
j:
	c = float64(3.141592653589793)
	goto a
l:
	if i != 2146435072 {
		goto m
	}
	if e == 2146435072 {
		I = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[96])))
		c = I
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[97])))
	o = K
	goto d
m:
	if e == 2146435072 {
		goto n
	}
	if uint32(e) <= uint32(i+67108864) {
		goto o
	}
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
o:
	if q == 0 {
		goto p
	}
	if uint32(e+67108864) < uint32(i) {
		g = float64(0)
		goto q
	}
p:
	J = Fn899(m, base.F64_abs(base.F64_div(d, f)))
	a = m.M
	g = J
q:
	switch h {
	default:
		o = g
		goto d
	case 1:
		goto r
	case 2:
		goto s
	case 3:
	}
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
s:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
r:
	c = base.F64_neg(g)
	goto a
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, i, n, o, p, q, r, s, j, k, t, u, v, d, w int32
	var x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V, h, W, X, Y, Z int64
	var aa float64
	_ = x
	l = m.G0
	b = l - 416
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if i == 195 {
		goto g
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2612(m, b+352, b+128, 119760, 1483136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1681(m, b+288, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
b:
	m.G0 = b + 416
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1072(m, l0, b+272, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1225(m, l0, b+224, b+208, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1106(m, l0, b+176, b+160, b+144)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
i:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	x = Fn2475(m, w, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(aa)
	k = *(*int32)(unsafe.Add(a, uint32(s+j)))
	if 1843 <= uint32(k) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[98])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, i, n, o, p, q, r, s, j, k, t, u, v, d, w int32
	var x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V, h, W, X, Y, Z int64
	var aa float64
	_ = x
	l = m.G0
	b = l - 416
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if i == 195 {
		goto g
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2612(m, b+352, b+128, 119784, 1483280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1681(m, b+288, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
b:
	m.G0 = b + 416
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1561(m, l0, b+272, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1232(m, l0, b+224, b+208, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1109(m, l0, b+176, b+160, b+144)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
i:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	x = Fn2475(m, w, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(aa)
	k = *(*int32)(unsafe.Add(a, uint32(s+j)))
	if 1843 <= uint32(k) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[98])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, f, g, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, c, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	h = m.G0
	b = h - 352
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -11 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 19:
		goto f
	case 20:
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn2612(m, b+288, b+128, 119816, 1483496)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if p == 6 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn1681(m, b+272, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
b:
	m.G0 = b + 352
	return
i:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = Fn2475(m, v, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn1439(m, l0, b+256, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn1442(m, l0, b+224, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn1393(m, l0, b+192, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn1434(m, l0, b+160, b+144)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
h:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = base.I32_trunc_sat_f64_u(ac)
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if 1843 <= uint32(g) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[98])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, i, n, o, p, q, r, s, j, k, t, u, v, d, w int32
	var x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V, h, W, X, Y, Z int64
	var aa float64
	_ = x
	l = m.G0
	b = l - 416
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if i == 195 {
		goto g
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2612(m, b+352, b+128, 119888, 1483856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1681(m, b+288, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
b:
	m.G0 = b + 416
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1071(m, l0, b+272, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1224(m, l0, b+224, b+208, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1105(m, l0, b+176, b+160, b+144)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
i:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	x = Fn2475(m, w, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(aa)
	k = *(*int32)(unsafe.Add(a, uint32(s+j)))
	if 1843 <= uint32(k) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[98])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, f, j, k, l, n, o, p, g, h, q, r, s, d, t int32
	var u, v int32
	var e, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag int64
	var ah float64
	_ = u
	i = m.G0
	b = i - 368
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if f == 195 {
		goto g
	}
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn2612(m, b+320, b+144, 119784, 1484072)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if n == 6 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1688(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
b:
	m.G0 = b + 368
	return
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	Fn1561(m, l0, b+288, b+272, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn1232(m, l0, b+240, b+224, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn1109(m, l0, b+192, b+176, b+160)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
i:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = base.I32_trunc_sat_f64_u(ah)
	h = *(*int32)(unsafe.Add(a, uint32(p+g)))
	if 1843 <= uint32(h) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[98])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+304, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, i, n, o, p, q, r, s, j, k, t, u, v, g, w int32
	var x, y int32
	var h, d, z, A, e, B, C, D, E, F, G, H, I, c, J, K int64
	var L, N, f, O, P int64
	var Q float64
	_ = x
	l = m.G0
	b = l - 464
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if i == 195 {
		goto g
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn2612(m, b+384, b+112, 119784, 1484216)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if q == 6 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1692(m, b+272, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
b:
	m.G0 = b + 464
	return
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn1561(m, l0, b+256, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn1232(m, l0, b+208, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Fn1109(m, l0, b+160, b+144, b+128)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
i:
	v = m.G0
	g = v - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(g))) = 16784570
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	x = Fn2475(m, w, 16784588, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = base.I32_trunc_sat_f64_u(Q)
	k = *(*int32)(unsafe.Add(a, uint32(s+j)))
	if 1843 <= uint32(k) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[98])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(j), b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2509(m *base.Module, l0 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[51]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 17001408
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
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	d = int32(uint32(aq) >> 13)
	if uint32(d) < uint32(r) {
		goto m
	}
	N = d
n:
	ar = *(*int32)(unsafe.Add(a, _consts[51]))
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
func Fn2519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, o, b, g, c, p, q, r, X, s, e, t, u, v, h, w int32
	var Y, x, y, z, A, B, C, D, E, Z, j, F, G, f, i, aa int32
	var ab, ac, ad, k, H, I, l, ae, af, J, n, ag, d, K, ah, ai int32
	var L, aj, ak, N, al, am, O, P, an, ao int32
	var Q, ap, R, S, aq, T, U, V, ar, as int64
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	b = o + l0*12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))))
	p = c << 3
	q = 1
	if uint32(q) < uint32(p) {
		goto d
	}
	r = q
e:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = W
	e = X + l0<<8
	t = r
f:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	u = e + 16
	R = *(*int64)(unsafe.Add(a, uint32(u)))
	v = e + 8
	S = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_popcnt(R&S)*Q + aq
	T = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = T
	if l1 != 0 {
		goto g
	}
	U = T
h:
	V = ap & (S | U)
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	h = s + base.I32_wrap_i64(base.I64_popcnt(V))
	w = t + -1
	if w != 0 {
		s = h
		e = e + 32
		t = w
		goto f
	}
	if h != 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y&4 == 0 {
		goto b
	}
	x = g << 2
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	if y == 0 {
		goto b
	}
	z = y + -1
	if z != l0 {
		goto j
	}
	E = x + 17068208
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(j)
	F = 3
	G = c & F
	if uint32((c+-1)&255) < uint32(F) {
		H = j
		goto l
	}
	f = 0
m:
	i = 0
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+f))) = uint8(i)
	ab = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(ab+l0+f+1))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(ac+l0+f+2))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(ad+l0+f+3))) = uint8(i)
	k = f + 4
	if c&252 != k {
		f = k
		goto m
	}
	if G == 0 {
		goto n
	}
	H = k
l:
	I = G
	l = H + l0
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(af+l))) = uint8(ae)
	J = I + -1
	if J != 0 {
		I = J
		l = l + 1
		goto o
	}
n:
	if 15 <= uint32((c+-2)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if 7 < uint32(n) {
		goto c
	}
	ag = n + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c<<5+n<<2)+uint32(_consts[102]))) = l0
	return
d:
	r = p
	goto e
g:
	U = R ^ -1
	goto h
a:
	return
i:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = as + base.I64_extend_i32_u(h)*Q
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[107]))))
	if uint32(am) <= uint32(h) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O&4 != 0 {
		goto a
	}
	P = g << 2
	an = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106]))) = l0 + 1
	goto a
j:
	A = z
p:
	B = o + A*12
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	D = C + -1
	if D != l0 {
		A = D
		goto p
	}
	E = B + 8
	goto k
c:
	d = l0
	K = c
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(ah)
	L = int32(uint32(d)>>3) & 536870904
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[104]))) = int64(1)<<(uint(base.I64_extend_i32_u(d))%64) | ar
	aj = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aj + 1
	ak = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(ak) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = d
r:
	N = K + -1
	if N != 0 {
		d = d + 1
		K = N
		goto q
	}
	goto a
	goto a
}
func Fn2565(m *base.Module) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[108]))
	if ag < 1 {
		goto h
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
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
	an = *(*int32)(unsafe.Add(a, _consts[110]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(O) < uint32(ap) {
		P = N
		goto r
	}
d:
	aq = Fn2540(m, q, L)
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
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(T) < uint32(ar) {
		U = S
		goto v
	}
f:
	as = Fn2540(m, r, R)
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
	aA = *(*int32)(unsafe.Add(a, _consts[108]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	l = ak + int32(uint32(c)>>5)&67108832
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if aB&p == 0 {
		d = f
		g = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	if am == al {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aC&p == 0 {
		d = f
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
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
	X = *(*int32)(unsafe.Add(a, _consts[112]))
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	au = *(*int32)(unsafe.Add(a, _consts[114]))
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
	*(*int32)(unsafe.Add(a, _consts[114])) = z
	av = 0
	A = Fn906(m, X, z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[112])) = A
	if A == av {
		goto x
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = *(*int32)(unsafe.Add(a, _consts[113]))
	az = *(*int32)(unsafe.Add(a, _consts[109]))
	Y = ax
	Z = az
	aa = A
	B = ay
C:
	*(*int32)(unsafe.Add(a, _consts[113])) = B + 1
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
func Fn2598(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var S, b, T, c, j, p, U, z, i, q, r, V, k, s, A, f int32
	var t, l, B, W, C, D, X, Y, Z, E, F, G, d, g, e, H int32
	var I, aa, J, u, ab, K, v, L, ac, ad, N, w, x, ae, O, y int32
	var af, n, P int32
	var h float64
	var o, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	h = l1
	c = l0
e:
	if base.F64_lt(h, float64(9.007199254740992e+15)) == 0 {
		goto b
	}
	if base.F64_ne(h, base.F64_trunc(h)) != 0 {
		goto b
	}
	o = base.I64_trunc_sat_f64_u(h)
	j = 0
	p = 1
f:
	Q = 10
	R = base.I64_div_u_s(o, Q)
	U = base.I32_wrap_i64(o-R*Q) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+j))) = uint8(U)
	z = 1
	i = j + z
	if 9 < uint64(o) {
		o = R
		j = i
		p = p + z
		goto f
	}
	if i&3 == 0 {
		s = c
		A = i
		goto g
	}
	q = 0
	r = b + 15
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(V)
	k = q + 1
	if p&3 != k {
		q = k
		r = r + -1
		goto h
	}
	s = c + k
	A = i - k
g:
	if uint32(j) < 3 {
		G = s
		goto i
	}
	f = s
	t = A
j:
	l = b + 12 + t
	B = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+B))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	C = 1
	D = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	E = f + 4
	F = t + -4
	if F != 0 {
		f = E
		t = F
		goto j
	}
	G = E
i:
	P = G - l0
k:
	m.G0 = b + 48
	return P
d:
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	h = base.F64_neg(l1)
	c = l0 + 1
	goto e
b:
	d = Fn2597(m, h, b+16, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = g + 1
	if 20 < g {
		goto c
	}
	if e < d {
		goto c
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, c, b+16, d)
l:
	H = e - d
	if H == 0 {
		goto m
	}
	base.MemoryFill(m, c+d, int32(48), H)
m:
	n = c + e
a:
	P = n - l0
	goto k
c:
	if 20 < uint32(g) {
		goto n
	}
	if e == 0 {
		goto o
	}
	base.MemoryCopy(m, c, b+16, e)
o:
	I = c + e
	aa = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aa)
	J = I + 1
	u = d - e
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, J, b+16+e, u)
p:
	n = J + u
	goto a
n:
	if uint32(g) < 4294967290 {
		goto q
	}
	ab = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ab)
	K = c + 2
	v = g ^ -1
	if v == 0 {
		goto r
	}
	base.MemoryFill(m, K, int32(48), v)
r:
	L = K + v
	if d == 0 {
		goto s
	}
	base.MemoryCopy(m, L, b+16, d)
s:
	n = L + d
	goto a
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	if 2 <= d {
		goto t
	}
	x = c + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = m.G0
	O = 16
	y = ae - O
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	af = Fn2477(m, x, 16784498, b)
	a = m.M
	m.G0 = y + O
	n = x + af
	goto a
t:
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ad)
	N = c + 2
	w = d + -1
	if w == 0 {
		goto v
	}
	base.MemoryCopy(m, N, b+16|1, w)
v:
	x = N + w
	goto u
}
func Fn2600(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bV, b, bW, bX, y, T, bY, z, U, ay, az, aA, bZ, aB, A, aC int32
	var V, b0, aD, B, aE, C, W, aF, aG, aH, D, aI, aJ, aK, aL, X int32
	var E, F, aM, aN, Y, aO, aP, G, b1, Z, b2, aa, p, aQ, aR, b3 int32
	var j, q, b4, b5, b6, ab, b7, aS, ac, H, b8, b9, aT, ca, cb, cc int32
	var cd, aU, aV, ad, I, ce, cf, cg, aW, ch, k, r, ci, cj, ck, ae int32
	var cl, aX, af, J, cm, cn, aY, co, cp, cq, cr, K, cs, ct, aZ int32
	var e, s, a0, g, a1, a2, L, h, N, i, a3, a4, c, a5, a6, a7 float64
	var O, t, a8, a9, ba, P, l, d, u, bb, ag, bc, bd, f, be, bf float64
	var n, bg float64
	var v, ah, bh, bi, bj, w, ai, bk, bl, bm, bn, x, aj, o, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, ak, al, am, an, bz, bA, ao int64
	var ap, Q, aq, bB, ar, bC, cu, cv, bD, as, cw, cx, bE, bF, at, bG int64
	var au, bH, bI, R, bJ, bK, bL, cy, cz, cA, bM, av, cB, cC, bN, bO int64
	var aw, bP, ax, bQ, bR, S, bS, bT, bU, cD int64
	_, _, _, _, _, _ = b5, ca, cd, cj, co, cr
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
	Fn2599(m, l0, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto x
	}
y:
	m.G0 = b + 2208
	return
w:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto z
	}
	e = l1
A:
	s = base.F64_floor(e)
	a0 = base.F64_sub(e, s)
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(e, e)&base.F64_eq(g, g) != 0 {
		goto B
	}
	L = base.F64_add(e, g)
b:
	h = base.F64_mul(base.F64_sub(L, e), float64(0.5))
	N = float64(0)
	i = float64(1)
	if base.F64_eq(N, N)&base.F64_eq(i, i) != 0 {
		goto C
	}
	c = base.F64_add(N, i)
c:
	if base.F64_ne(h, h) != 0 {
		a7 = c
		goto g
	}
	if base.F64_eq(c, c) != 0 {
		goto D
	}
	O = h
h:
	if base.F64_ge(a0, O) != 0 {
		goto E
	}
	d = base.F64_convert_i32_s(l2)
	u = s
	A = 1100
d:
	bb = base.F64_div(u, d)
	if base.F64_ge(bb, float64(9.007199254740992e+15)) == 0 {
		bd = u
		aD = 1100
		goto F
	}
	ag = bb
	aC = 1100
G:
	V = aC + -1
	b0 = 48
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(b0)
	bc = base.F64_div(ag, d)
	if base.F64_ge(bc, float64(9.007199254740992e+15)) != 0 {
		ag = bc
		aC = V
		goto G
	}
	bd = ag
	aD = V
F:
	f = bd
	B = aD + -1
H:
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
		goto I
	}
i:
	be = base.F64_mul(f, d)
	n = base.F64_div(be, be)
a:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(b1)
	Z = B + -1
	bg = base.F64_div(base.F64_sub(f, n), d)
	if base.F64_gt(bg, float64(0)) != 0 {
		f = bg
		B = Z
		goto H
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto J
	}
	aa = B + 0
K:
	p = A - aa
	aQ = p + 4
	if uint32(aQ) < 8193 {
		goto L
	}
	aR = 195
	b3 = m.G0
	j = b3 - 32
	m.G0 = j
	q = aQ
j:
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b4 != 0 {
		goto M
	}
	Fn2505(m)
	a = m.M
	goto j
x:
	return
E:
	bX = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1100)) = uint8(bX)
	t = base.F64_convert_i32_s(l2)
	a8 = a0
	a9 = O
	y = 1101
N:
	ba = base.F64_mul(a8, t)
	T = base.I32_trunc_sat_f64_s(ba)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(bY)
	P = base.F64_mul(a9, t)
	l = base.F64_sub(ba, base.F64_convert_i32_s(T))
	if base.F64_gt(l, float64(0.5)) != 0 {
		goto O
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
		goto N
	}
	d = t
	u = s
	A = aB
	goto d
z:
	e = base.F64_neg(l1)
	goto A
B:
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
		goto P
	}
	if bi == 0 {
		goto Q
	}
	a1 = base.F64_copysign(float64(5e-324), g)
R:
	L = a1
	goto b
l:
	L = a2
	goto b
P:
	if uint64(bi) < uint64(bj) {
		goto S
	}
	if -1 < ah^v {
		goto T
	}
S:
	L = base.F64_reinterpret_i64(v + -1)
	goto b
Q:
	a1 = g
	goto R
T:
	a2 = base.F64_reinterpret_i64(v + 1)
	goto l
C:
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
		goto U
	}
	if bl == 0 {
		goto V
	}
	a3 = base.F64_copysign(float64(5e-324), i)
W:
	c = a3
	goto c
m:
	c = a4
	goto c
U:
	if uint64(bl) < uint64(bm) {
		goto X
	}
	if -1 < ai^w {
		goto Y
	}
X:
	c = base.F64_reinterpret_i64(w + -1)
	goto c
V:
	a3 = i
	goto W
Y:
	a4 = base.F64_reinterpret_i64(w + 1)
	goto m
g:
	O = a7
	goto h
D:
	bn = base.I64_reinterpret_f64(h)
	if -1 < base.I64_reinterpret_f64(c)^bn {
		goto Z
	}
	if bn < 0 {
		goto aa
	}
	a5 = h
ab:
	O = a5
	goto h
Z:
	if base.F64_lt(h, c) != 0 {
		goto ac
	}
	a6 = h
ad:
	a7 = a6
	goto g
aa:
	a5 = c
	goto ab
ac:
	a6 = c
	goto ad
k:
	z = y + 2
ae:
	if z != 1102 {
		goto af
	}
	d = t
	u = base.F64_add(s, float64(1))
	A = 1100
	goto d
O:
	if base.F64_gt(base.F64_add(P, l), float64(1)) == 0 {
		goto e
	}
	goto k
ag:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+-1))) = uint8(bZ)
	d = t
	u = s
	A = U
	goto d
af:
	U = z + -1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b+z+-2))))
	if 57 < ay {
		goto ah
	}
	az = -48
ai:
	aA = ay + az
	if l2 <= aA+1 {
		z = U
		goto ae
	}
	goto ag
ah:
	az = -87
	goto ai
I:
	bo = o << 1
	if uint64(aj) < uint64(bo) {
		goto aj
	}
	if bo == aj {
		goto ak
	}
	bf = f
al:
	n = bf
	goto a
aj:
	W = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if C != 0 {
		goto am
	}
	aF = 0
	bp = o << 12
	if bp < 0 {
		D = aF
		goto an
	}
	bq = bp
	aG = aF
ao:
	aH = aG + -1
	br = bq << 1
	if -1 < br {
		bq = br
		aG = aH
		goto ao
	}
	D = aH
an:
	bs = o << (uint(base.I64_extend_i32_u(1-D)) % 64)
	if W != 0 {
		bu = bs
		aI = D
		goto n
	}
	bv = bs
	aJ = D
ap:
	bw = x << 12
	if 0 <= bw {
		goto aq
	}
	X = 0
ar:
	ak = x << (uint(base.I64_extend_i32_u(1-X)) % 64)
	al = bv
	E = aJ
	F = X
as:
	if E <= F {
		ao = al
		Y = E
		goto o
	}
	am = al
	aM = E
at:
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
ak:
	bf = base.F64_mul(f, float64(0))
	goto al
n:
	ak = x&4503599627370495 | 4503599627370496
	al = bu
	E = aI
	F = W
	goto as
am:
	bt = o&4503599627370495 | 4503599627370496
	if W == 0 {
		bv = bt
		aJ = C
		goto ap
	}
	bu = bt
	aI = C
	goto n
aq:
	bx = bw
	aK = 0
au:
	aL = aK + -1
	by = bx << 1
	if -1 < by {
		bx = by
		aK = aL
		goto au
	}
	X = aL
	goto ar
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
av:
	ao = bA
	Y = F
	goto o
p:
	bA = bz << 1
	aN = aM + -1
	if F < aN {
		am = bA
		aM = aN
		goto at
	}
	goto av
q:
	if 4503599627370495 < uint64(Q) {
		ar = Q
		G = Y
		goto aw
	}
	aq = Q
	aO = Y
ax:
	aP = aO + -1
	bB = aq << 1
	if uint64(aq) < 2251799813685248 {
		aq = bB
		aO = aP
		goto ax
	}
	ar = bB
	G = aP
aw:
	if G <= 0 {
		goto ay
	}
	bC = ar + -4503599627370496 | base.I64_extend_i32_u(G)<<52
az:
	n = base.F64_reinterpret_i64(bC | o&int64(-9223372036854775807-1))
	goto a
ay:
	bC = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(1-G)) % 64))
	goto az
J:
	b2 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(b2)
	aa = Z
	goto K
f:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = ct + K
	*(*int32)(unsafe.Add(a, uint32(aZ))) = p
	if p == cs {
		goto aA
	}
	base.MemoryCopy(m, aZ+4, b+aa, p)
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	goto y
L:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+11)>>3))+uint32(_consts[50]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[1]))))
	ad = aU * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	if uint32(ce) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))) = I + aV
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(I)>>4)))) = uint8(cg)
	K = I
	goto f
aC:
	K = aT
	goto f
aD:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cy = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cy) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
	cd = Fn2475(m, cc, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))) = H + aS
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(H)>>4)))) = uint8(aR)
	aT = H
	goto r
M:
	b5 = 0
	cu = *(*int64)(unsafe.Add(a, _consts[54]))
	cv = *(*int64)(unsafe.Add(a, _consts[55]))
	bD = cu + cv
	as = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	cw = *(*int64)(unsafe.Add(a, _consts[57]))
	if cw < 51 {
		au = as
		goto aF
	}
	cx = *(*int64)(unsafe.Add(a, _consts[58]))
	bE = cx << 1
	bF = 134217728
	if bE < bF {
		goto aG
	}
	at = bF
aH:
	if as < at {
		goto aI
	}
	bG = as
aJ:
	au = bG
aF:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(bI) < uint64(bH) {
		goto aK
	}
	R = 0
aL:
	bJ = 1048576
	if uint64(bJ) < uint64(R) {
		goto aM
	}
	bK = bJ
aN:
	if uint64(R) < uint64(au) {
		goto aO
	}
	bL = au
aP:
	if bD < bL {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, bD)
	a = m.M
aQ:
	if uint32(q) < 8193 {
		goto aR
	}
	b6 = Fn2525(m, q, aR)
	a = m.M
	aT = b6
	goto r
aG:
	at = bE
	goto aH
aI:
	bG = at
	goto aJ
aK:
	R = int64(uint64(bH-bI) >> 2)
	goto aL
aM:
	bK = R
	goto aN
aO:
	bL = bK
	goto aP
aR:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[50]))))
	b7 = Fn2523(m, ab)
	a = m.M
	if b7 == 0 {
		goto aD
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[1]))))
	ac = ab * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	if uint32(b8) <= uint32(H) {
		q = aS
		goto j
	}
	goto aE
aB:
	aW = 195
	ch = m.G0
	k = ch - 32
	m.G0 = k
	r = aV
s:
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	if ci != 0 {
		goto aS
	}
	Fn2505(m)
	a = m.M
	goto s
aT:
	K = aY
	goto f
aU:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	cD = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cD) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[53]))
	cr = Fn2475(m, cq, 16784746, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = k + 32
	goto aT
u:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2]))) = J + aX
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(J)>>4)))) = uint8(aW)
	aY = J
	goto t
aS:
	cj = 0
	cz = *(*int64)(unsafe.Add(a, _consts[54]))
	cA = *(*int64)(unsafe.Add(a, _consts[55]))
	bM = cz + cA
	av = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	cB = *(*int64)(unsafe.Add(a, _consts[57]))
	if cB < 51 {
		ax = av
		goto aV
	}
	cC = *(*int64)(unsafe.Add(a, _consts[58]))
	bN = cC << 1
	bO = 134217728
	if bN < bO {
		goto aW
	}
	aw = bO
aX:
	if av < aw {
		goto aY
	}
	bP = av
aZ:
	ax = bP
aV:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(bR) < uint64(bQ) {
		goto a0
	}
	S = 0
a1:
	bS = 1048576
	if uint64(bS) < uint64(S) {
		goto a2
	}
	bT = bS
a3:
	if uint64(S) < uint64(ax) {
		goto a4
	}
	bU = ax
a5:
	if bM < bU {
		goto a6
	}
	*(*int64)(unsafe.Add(a, _consts[54])) = 0
	Fn2524(m, bM)
	a = m.M
a6:
	if uint32(r) < 8193 {
		goto a7
	}
	ck = Fn2525(m, r, aW)
	a = m.M
	aY = ck
	goto t
aW:
	aw = bN
	goto aX
aY:
	bP = aw
	goto aZ
a0:
	S = int64(uint64(bQ-bR) >> 2)
	goto a1
a2:
	bT = S
	goto a3
a4:
	bU = bT
	goto a5
a7:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[50]))))
	cl = Fn2523(m, ae)
	a = m.M
	if cl == 0 {
		goto aU
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[1]))))
	af = ae * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	if uint32(cm) <= uint32(J) {
		r = aX
		goto s
	}
	goto u
	goto u
}
func Fn2601(m *base.Module, l0 int32, l1 int32) float64 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = base.I32_trunc_sat_f64_u(a4)
	g = aH + J
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 256 {
		goto j
	}
	v = Fn904(m, e+17, 4)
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
	*(*int32)(unsafe.Add(a, _consts[117])) = 48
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
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ay)&65535)%64))+-4))) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118]))) = s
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
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1658(m, au, 0)
	a = m.M
	av = 1
	Fn1661(m, c, au, av, av)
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
	a5 = Fn2664(m, a3, a2)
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
	aS = 16784199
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
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))<<(uint(aA)%32)+-4))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121]))) = s
	goto i
}
func Fn2647(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
		j = 16998400
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 16998408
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
	Fn2653(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn2652(m, b, T, U, T, U)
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
	aC = 16998400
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
	h = 16998408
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
	aK = 16998400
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
	i = 16998408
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
	j = 16998416
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 16998424
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 16998424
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
	j = 16998416
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 16998408
	goto Q
N:
	aw = 16998408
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
	Fn2653(m, b+80, l3, d, 0, 4645181540655955968)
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
	Fn2653(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn2653(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn2653(m, b+112, l1, l2, ab, ab)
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
	h = 16998416
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 16998424
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 16998424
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
	h = 16998416
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 16998408
	goto ag
ad:
	aI = 16998408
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
	i = 16998416
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 16998424
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 16998424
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
	i = 16998416
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 16998408
	goto ar
ao:
	aQ = 16998408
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
	Fn2653(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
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
	Fn2653(m, b+48, l1, l2, ao, ao)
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
func Fn2651(m *base.Module, l0 float64) float64 {
	i := m.M
	var w, g, x int32
	var h int64
	var j, b, k, l, n, c, a, e, f, o, p, q, r, s, t, u float64
	var v, d float64
	w = m.G0
	g = w - 16
	m.G0 = g
	h = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(h) {
		if 2146435071 < uint64(h) {
			d = base.F64_sub(l0, l0)
		} else {
			x = Fn2641(m, l0, g)
			i = m.M
			c = *(*float64)(unsafe.Add(i, uint32(g)))
			a = base.F64_mul(c, c)
			e = base.F64_mul(a, a)
			f = *(*float64)(unsafe.Add(i, uint32(g)+8))
			switch x & 3 {
			default:
				o = float64(1)
				p = base.F64_mul(a, float64(0.5))
				q = base.F64_sub(o, p)
				d = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 1:
				r = base.F64_mul(c, a)
				d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(r, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 2:
				s = float64(1)
				t = base.F64_mul(a, float64(0.5))
				u = base.F64_sub(s, t)
				d = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			case 3:
				v = base.F64_mul(c, a)
				d = base.F64_sub(c, base.F64_add(base.F64_mul(v, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			}
		}
	} else {
		if uint64(h) < 1044816030 {
			d = float64(1)
		} else {
			j = float64(1)
			b = base.F64_mul(l0, l0)
			k = base.F64_mul(b, float64(0.5))
			l = base.F64_sub(j, k)
			n = base.F64_mul(b, b)
			d = base.F64_add(l, base.F64_add(base.F64_sub(base.F64_sub(j, l), k), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
		}
	}
	m.G0 = g + 16
	return d
}
