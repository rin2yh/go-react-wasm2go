package p85

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p84"
	"math"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, c, v, w, x, e, y, z, A int32
	var B, C, f, D, E, g, d, F, h, i, j, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, k int64
	var l, n, T, U, o, V float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto d
	}
	Fn1428(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn36(m, b+2256, l1, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(f+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn479(m, b+2256, l1, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2272
	return
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	T = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = T
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn2476(m, b+2256, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = U
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto i
	}
	Fn3725(m, l1)
	a = m.M
i:
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = o
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j
	if i != j {
		goto j
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto b
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn479(m, b+2256, l1, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn474(m, b+2256, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if f == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	t = Fn3682(m, b+128)
	a = m.M
	if t == 0 {
		goto f
	}
	goto e
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(e)
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = V
	if uint32(e) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	w = Fn3802(m, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, c, A, h, B, i, j, k, C, l, n, D int32
	var E, F int32
	var G, o, e, p, f, q, H, d, r, g, s, I, J float64
	var t, u, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, v int64
	w = m.G0
	b = w - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = z + l1
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn3808(m, b+208, b+128, 122232, 1388888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(h) & 255
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if L == 1 {
		i = b + 208
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn1524(m, b+160, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = b + 160
d:
	e = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	if h&255 == 1 {
		d = o
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn1524(m, b+144, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = H
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	I = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	if D != 1 {
		goto j
	}
	if base.F64_eq(I, base.F64_convert_i32_s(n&k)) != 0 {
		goto k
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1346(m, b+160, l1, float64(5.45261568e+08), b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2288
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		j = 0
		goto l
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), p)), e)
	if base.F64_lt(f, float64(0)) != 0 {
		goto m
	}
	q = f
n:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
l:
	k = j
	goto f
m:
	q = base.F64_add(f, p)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto o
	}
	r = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto p
	}
	s = g
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
o:
	n = l
	goto i
p:
	s = base.F64_add(g, r)
	goto q
k:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn1346(m, b+160, l1, float64(8.390656e+06), b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, i, r, s, t, d, u, v, w, x, y, z, A, B, j int32
	var k, h, e, C, D, E, F, c, l, G, f, H, I int32
	var g, J, n, K, L, N, O, P, o, p, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah float64
	q = m.G0
	b = q - 4352
	m.G0 = b
	i = 33030144
	if uint32(i) <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+208)) < 131073 {
		goto b
	}
	Fn1428(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	d = t + l1
	af = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = af
	if uint32(i) <= uint32(b+2304) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+2304)) < 131073 {
		goto c
	}
	Fn1428(m, b+2304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	Fn908(m, b+2288, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn1258(m, b+160, l1, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2472(m, b+192, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn908(m, b+176, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn3808(m, b+2288, b+48, 148144, 1411784)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = U
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ah
	B = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(C) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = e + k
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(e)>>4)))) = uint8(E)
	c = e
e:
	l = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	f = G + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if H != 2 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn3773(m, c, 0, b+16)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn3773(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 4352
	return
a:
	return
d:
	F = Fn3698(m, k, 72)
	a = m.M
	c = F
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1068(m, b+2288, l1, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	goto g
}
func Fn172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var x, y, z, c, d, e int32
	var A, B, C, D, h, i, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W int64
	var X float64
	j = m.G0
	b = j - 4336
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn1428(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = 4681228479616778240
	Fn3725(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2288) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2288)) < 131073 {
		goto c
	}
	Fn1428(m, b+2288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3808(m, b+2272, b+144, 84800, 1416752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn3808(m, b+2256, b+128, 84816, 1416824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn2465(m, b+2224, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2288, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2288) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+2288)) < 131073 {
		goto d
	}
	Fn1428(m, b+2288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	Fn1335(m, b+2272, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn911(m, b+160, l1, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != 0) != 0 {
		e = c
		goto g
	}
e:
	e = b
g:
	T = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 4336
	return
a:
	return
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto h
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, g, l, n, o, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, d, e, f int32
	var B, C, D, E, h, i, F, G, H, I, j, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W int64
	var X, Y float64
	k = m.G0
	b = k - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn1428(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 4681605612105105408
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(l1)
	Fn3725(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2288)) < 131073 {
		goto c
	}
	Fn1428(m, b+2288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	B = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn3808(m, b+2272, b+144, 84800, 1416752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn3808(m, b+2256, b+128, 84816, 1416824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2465(m, b+2224, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn906(m, b+2288, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2288) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2288)) < 131073 {
		goto d
	}
	Fn1428(m, b+2288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	Fn908(m, b+2272, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = X
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn100(m, b+160, l1, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto g
	}
e:
	f = b
g:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 4336
	return
a:
	return
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto h
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, g, l, n, o, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, d, e, f int32
	var B, C, D, E, h, i, F, G, H, I, j, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W int64
	var X, Y float64
	k = m.G0
	b = k - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn1428(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 4681214185965617152
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(l1)
	Fn3725(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2288)) < 131073 {
		goto c
	}
	Fn1428(m, b+2288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	B = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn3808(m, b+2272, b+144, 84800, 1416752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn3808(m, b+2256, b+128, 84816, 1416824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2465(m, b+2224, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn906(m, b+2288, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2288) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2288)) < 131073 {
		goto d
	}
	Fn1428(m, b+2288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	Fn908(m, b+2272, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = X
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn100(m, b+160, l1, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto g
	}
e:
	f = b
g:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 4336
	return
a:
	return
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto h
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var x, y, z, c, d, e int32
	var A, B, C, D, h, i, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y int64
	var Z float64
	j = m.G0
	b = j - 4352
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto b
	}
	Fn1428(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = 4681262564477239296
	Fn3725(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2304) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2304)) < 131073 {
		goto c
	}
	Fn1428(m, b+2304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn3808(m, b+2288, b+160, 84800, 1416752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn3808(m, b+2272, b+144, 84816, 1416824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	i = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn2465(m, b+2240, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn906(m, b+2304, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2304) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+2304)) < 131073 {
		goto d
	}
	Fn1428(m, b+2304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	Fn908(m, b+2288, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn98(m, b+176, l1, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		e = c
		goto g
	}
e:
	e = b
g:
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 4352
	return
a:
	return
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, v, w, e, x, y, i, z, A int32
	var j, B, k, f, C, D, E, F, c, G, H, l, I, J, K, L int64
	var N, O, P, Q, n int64
	var R, o, g, p, d, q, r float64
	_ = x
	s = m.G0
	b = s - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+128)) < 131073 {
		goto e
	}
	Fn1428(m, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = base.I32_wrap_i64(k)
	g = R
	f = B
h:
	if 1 < uint64(f+-1) {
		goto i
	}
	p = float64(0)
	if base.F64_gt(g, p)|base.F64_lt(g, p) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 2176
	return
c:
	return
f:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn3808(m, b+96, b+64, 87488, 1170656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if c != 1 {
		goto k
	}
	if base.F64_eq(d, float64(5)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(26)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(27)) != 0 {
		goto b
	}
a:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn3808(m, b+96, b, 5712, 1170800)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	g = r
	f = n
	goto h
i:
	if f == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	v = Fn3682(m, b+80)
	a = m.M
	if v == 0 {
		goto g
	}
	goto f
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn3808(m, b+112, b+48, 87728, 1170728)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+112))
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if l != 1 {
		goto l
	}
	if k != 1 {
		goto a
	}
	if base.F64_ne(q, o) != 0 {
		goto a
	}
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto j
k:
	e = base.I32_trunc_sat_f64_u(d)
	x = base.B2i32(base.I32_wrap_i64(c) != 1)
	if base.I32_wrap_i64(c) != 1 {
		goto m
	}
	if e == 5 {
		goto b
	}
m:
	if base.I32_wrap_i64(c) != 1 {
		goto n
	}
	if e == 26 {
		goto b
	}
n:
	if base.I32_wrap_i64(c) != 1 {
		goto a
	}
	if e != 27 {
		goto a
	}
	goto b
l:
	i = base.I32_wrap_i64(l)
	if i&-129 != 67 {
		goto o
	}
	if h&-129 == 67 {
		goto p
	}
o:
	if i != h {
		goto a
	}
	if base.I32_trunc_sat_f64_u(q) != base.I32_trunc_sat_f64_u(o) {
		goto a
	}
	goto d
p:
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	z = Fn3789(m, b+32, b+16)
	a = m.M
	if z == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q, r, s int32
	var f, c, t, u, v, w, x, e, y, z, A, B, C, D, E, F int64
	var G, H, g int64
	var I, h float64
	i = m.G0
	b = i - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	I = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = I
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	Fn467(m, b+272, l1, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+272))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn3808(m, b+256, b+48, 149184, 1665512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn1560(m, b+176, b+32, 158616, b+16, 1665584, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn259(m, b+272, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2336
	return
a:
	return
e:
	Fn3696(m, 42, 84208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = h
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto d
	}
	Fn3725(m, l1)
	a = m.M
	goto d
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, e, c, w, f, x, y, z, A, B, C, D int32
	var d, E, F, g, G, H, I, h, J, K, i, j, k, L, N, O int64
	var l, n, o, P, Q, R, S, T, p int64
	var U, q, r, V, W float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+256)) < 131073 {
		goto c
	}
	Fn1428(m, b+256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	v = Fn3788(m, b+144, 154288, 15)
	a = m.M
	if v != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + w
	U = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn2484(m, b+224, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(h+-1) {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
d:
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	W = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn316(m, b+160, B, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
h:
	m.G0 = b + 2304
	return
a:
	return
b:
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	Fn316(m, b+224, z, b+80, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	if h == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	y = Fn3682(m, b+96)
	a = m.M
	if y != 0 {
		goto d
	}
	goto b
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto h
}
func Fn399(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	d = 4679804062302994432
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
	Fn1513(m, l0, b+192, b+176, b+160)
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
	Fn3808(m, b+208, b+144, 88760, 1382480)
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
	Fn3808(m, b+272, b+64, 46744, 1382552)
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
	Fn2485(m, b+208, b+48, b+32, b+16)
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
	Fn3808(m, b+208, b, 148128, 1382696)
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
	Fn3808(m, b+208, b+128, 88760, 1382624)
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
	Fn2485(m, b+208, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn423(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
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
	Fn3808(m, b+208, b+128, 145080, 1599416)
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
	Fn1560(m, b+192, b+112, 145080, b+96, 1599488, 1)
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
	Fn3808(m, b+144, b+80, 148128, 1599560)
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
	Fn3808(m, b+176, b+64, 145080, 1599632)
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
	Fn1560(m, b+144, b+48, 148128, b+32, 1599704, 1)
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
	Fn1560(m, b+144, b+16, 145080, b, 1599776, 1)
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
	Fn3696(m, 42, 84208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3696(m, 42, 84208)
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
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, e, c, t, u, v, w, f, g, x, y int32
	var h, i, z, j, A, B, C, D, k, l, n, o, d, E, F, G int64
	var H, I, J, K, L, p int64
	var N, O, P, Q, R, S float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn1428(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	N = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = N
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn473(m, b+256, t, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	O = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	if j != 9 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn1999(m, b+272, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	P = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	Q = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = e + f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	S = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn467(m, b+160, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn3808(m, b+272, b+128, 48560, 1350872)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto f
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, s, t, g, c, h, u, v, w, x, y int32
	var i, z, A, j, B, C, D, E, F, G, k, l, d, e, H, I int64
	var J, K, L, N, O, P, n int64
	var f, o float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+240)) < 131073 {
		goto d
	}
	Fn1428(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn3808(m, b+224, b+144, 86248, 1453400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = t + l1
	f = *(*float64)(unsafe.Add(a, uint32(g)+104))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = f
	o = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if j != 1 {
		goto e
	}
	if c != 1 {
		goto b
	}
	if base.F64_eq(o, f) != 0 {
		goto c
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 2304
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn3808(m, b+208, b+96, 92576, 1453472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn319(m, b+2288, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn505(m, b+2288, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto h
	}
	if c&127 == 67 {
		goto i
	}
h:
	if h != c {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(f) {
		goto c
	}
	goto b
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	u = Fn3789(m, b+128, b+112)
	a = m.M
	if u == 0 {
		goto b
	}
	goto c
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto g
}
func Fn512(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, f, d, q, r, s, t, u, h, v, w int32
	var g, x, y, i, z, A, B, C, D, E, F, G, c, j, k, H int64
	var I int64
	var e float64
	_, _ = q, r
	l = m.G0
	a = l - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+272)) < 131073 {
		goto d
	}
	Fn1428(m, a+272)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn3808(m, a+224, a+128, 87488, 1301912)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+224))
	i = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if i != 1 {
		goto g
	}
	if base.F64_eq(e, float64(5)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(6)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto c
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	j = 4685207062441885696
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	Fn1510(m, a+208, a+112, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	Fn3694(m, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	F = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
	m.G0 = a + 2320
	return
b:
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	Fn3808(m, a+256, a, 146200, 1301984)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = a + 256
	goto f
c:
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	Fn3808(m, a+256, a+32, 146200, 1302056)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	Fn3808(m, a+240, a+16, 95968, 1302128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = a + 240
	goto f
g:
	f = base.I32_trunc_sat_f64_u(e)
	d = base.I32_wrap_i64(i)
	q = base.B2i32(d != 1)
	if d != 1 {
		goto h
	}
	if f == 5 {
		goto b
	}
h:
	if d != 1 {
		goto i
	}
	if f == 27 {
		goto b
	}
i:
	r = base.B2i32(d != 1)
	if d != 1 {
		goto j
	}
	if f == 6 {
		goto b
	}
j:
	if d != 1 {
		goto e
	}
	if f != 3 {
		goto e
	}
	goto c
	goto c
}
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+224)) < 131073 {
		goto b
	}
	Fn1428(m, b+224)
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[31])))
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
	Fn509(m, b+208, b+112)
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
	Fn1555(m, b+144, b+128, 171672, 1431656)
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
	Fn512(m, b+176, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn3808(m, b+160, b+80, 171240, 1431728)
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
	Fn2465(m, b+192, b+64, b+48, b+32)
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
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, k, y, z, A, l, n, o, g, d, B int32
	var C, D, c, e, p, E, F, G, H, h, i, j int32
	var f, I, J, K, L, N, O, P, Q, R, S, q, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, r, s, ae, af, ag, ah int64
	var ai, aj float64
	t = m.G0
	b = t - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if w != 72 {
		goto e
	}
	x = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(ai))+12))
	if y == x {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn3808(m, b+272, b+128, 84400, 1428056)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2465(m, b+240, b+112, b+96, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto g
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		j = h
		goto h
	}
d:
	j = b
h:
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
i:
	m.G0 = b + 2336
	return
a:
	return
e:
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn3808(m, b+256, b+192, 84400, 1691936)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn2465(m, b+240, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
f:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[15]))))
	g = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if uint32(B) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = d + o
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(n)
	c = d
k:
	e = k + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn3770(m, c, p, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(c)
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn1775(m, b+240, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
j:
	D = Fn3698(m, o, n)
	a = m.M
	c = D
	goto k
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, d, e, u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var f, g, h, i, N, O, P, Q, R, S, j int64
	var T float64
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
	Fn1428(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3808(m, b+240, b+144, 95904, 1227824)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if z != 1 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_ne(T, float64(9)) != 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3808(m, b+224, b+128, 148888, 1227896)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = b + 224
d:
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn3808(m, b+208, b+48, 148184, 1228184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn2465(m, b+160, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
f:
	m.G0 = b + 2304
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn3808(m, b+224, b+112, 155192, 1227968)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	r = Fn3788(m, b+96, 160640, 4)
	a = m.M
	if r == 0 {
		d = l3
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn3808(m, b+192, b+80, 155784, 1228040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn3808(m, b+176, b+64, 148888, 1228112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = b + 176
g:
	K = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	e = b + 208
	goto d
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, g, x, y, z, A int32
	var d, h, e, B, C, D, E, F, j, f, k, l, n, G, H, I int64
	var J, o int64
	var p, i, q, K, L float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+208)) < 131073 {
		goto c
	}
	Fn1428(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if h != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn2476(m, b+2256, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn3725(m, l1)
	a = m.M
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto g
	}
	q = float64(0)
	if base.F64_gt(i, q)|base.F64_lt(i, q) != 1 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
i:
	m.G0 = b + 2272
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn3808(m, b+2256, b+64, 84272, 1461032)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	j = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	L = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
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
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn2470(m, b+2256, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
g:
	if g&255 == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	x = Fn3682(m, b+80)
	a = m.M
	if x != 0 {
		goto d
	}
	goto b
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto i
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1428(m, b+240)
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
	Fn1524(m, b+208, b+112)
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
	ae = *(*float64)(unsafe.Add(a, uint32(e)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1056)))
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
	Fn2465(m, b+192, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1072)))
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
	Fn1524(m, b+144, b+48)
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
	Fn1524(m, b+128, b+32)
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
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, f, i, v, w, k, x, y, l, z, A, B int32
	var C, D int32
	var g, j, E, F, G, c, H, I, J, K, L, N, n, o, O, P int64
	var Q, R, S, T, p int64
	var d, q, U, e, r float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto d
	}
	Fn1428(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	f = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d
	j = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	if 1 < uint32((i+-1)&255) {
		goto g
	}
	q = float64(0)
	if base.F64_gt(d, q)|base.F64_lt(d, q) != 1 {
		goto b
	}
	e = d
	c = j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	if 1 < uint64(c+-1) {
		goto h
	}
	r = float64(0)
	if base.F64_gt(e, r)|base.F64_lt(e, r) != 1 {
		goto c
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
j:
	m.G0 = b + 2224
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	k = h + w
	G = int64(*(*uint8)(unsafe.Add(a, uint32(k)+720)))
	U = *(*float64)(unsafe.Add(a, uint32(k)+712))
	e = U
	c = G
	goto e
g:
	if i&255 == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	v = Fn3682(m, b+96)
	a = m.M
	if v != 0 {
		e = d
		c = j
		goto e
	}
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = h + y
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+720)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(l)+712)) = 4607182418800017408
	J = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn3808(m, b+144, b+64, 84800, 1106504)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn3808(m, b+128, b+48, 84816, 1106576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 4680971743651692544
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn2465(m, b+2208, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
h:
	if c == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	x = Fn3682(m, b+80)
	a = m.M
	if x != 0 {
		goto f
	}
	goto c
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto j
}
func Fn739(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+128)) < 131073 {
		goto d
	}
	Fn1428(m, b+128)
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
	Fn3808(m, l0, b+80, 136912, 1139552)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = 4683944823093198848
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn1879(m, b+2176, b+64, b+48)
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
	Fn3808(m, b+112, b+32, 136928, 1139624)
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
	x = Fn3802(m, b+16, b)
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
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, l, f, G, H, n, o, I, p, q, r, J, s int32
	var t, K, L, g, h, i, N int32
	var e, u, v, w, O, P, Q, R, S, T, U, x, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af int64
	var ag, y, d, z, j, A, ah, c, B, k, C, ai float64
	D = m.G0
	b = D - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	ag = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
	if u == e {
		goto d
	}
	v = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn1778(m, b+208, b+112, b+96, 775144822)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l + G
	y = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(o) & 255
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if Q == 1 {
		p = b + 208
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn1524(m, b+144, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = b + 144
e:
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	if o&255 == 1 {
		c = y
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1524(m, b+128, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = ah
h:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(t | r)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn1560(m, b+224, b+48, 170160, b+32, 1644128, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	ai = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		i = g
		goto l
	}
c:
	i = b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
m:
	m.G0 = b + 2304
	return
a:
	return
d:
	Fn3696(m, 42, 84208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto n
	}
	z = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto o
	}
	A = j
p:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
n:
	r = q
	goto g
o:
	A = base.F64_add(j, z)
	goto p
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto q
	}
	B = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto r
	}
	C = k
s:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
q:
	t = s
	goto j
r:
	C = base.F64_add(k, B)
	goto s
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto m
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, d, e, f int32
	var c, g, w, x, y, z, h, i, A, B, C, D, E, F, j, k int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+272)) < 131073 {
		goto b
	}
	Fn1428(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g != c {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
f:
	w = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn3808(m, b+240, b+176, 84800, 1120256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	Fn3808(m, b+224, b+160, 86744, 1120328)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = 4681231228395847680
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn840(m, b+256, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn3808(m, b+192, b+96, 94496, 1120400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2470(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto h
	}
d:
	f = b
h:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 2320
	return
a:
	return
e:
	if g != 7 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto c
	}
	goto f
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, d, e, f int32
	var c, g, w, x, y, z, h, i, A, B, C, D, E, F, j, k int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+272)) < 131073 {
		goto b
	}
	Fn1428(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g != c {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
f:
	w = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn3808(m, b+240, b+176, 84800, 1120976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	Fn3808(m, b+224, b+160, 86744, 1121048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = 4681244422535380992
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn840(m, b+256, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn3808(m, b+192, b+96, 94680, 1121120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2470(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto h
	}
d:
	f = b
h:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 2320
	return
a:
	return
e:
	if g != 7 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto c
	}
	goto f
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, d, e, f int32
	var c, g, w, x, y, z, h, i, A, B, C, D, E, F, j, k int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+272)) < 131073 {
		goto b
	}
	Fn1428(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g != c {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
f:
	w = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn3808(m, b+240, b+176, 84800, 1121264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	Fn3808(m, b+224, b+160, 86744, 1121336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = 4681253768384217088
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn840(m, b+256, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn3808(m, b+192, b+96, 94816, 1121408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2470(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto h
	}
d:
	f = b
h:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 2320
	return
a:
	return
e:
	if g != 7 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto c
	}
	goto f
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3808(m, b+224, b+96, 84400, 1144520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2465(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3808(m, b+208, b+160, 84400, 1671848)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3770(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1775(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3698(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3808(m, b+224, b+96, 84400, 1149920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2465(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3808(m, b+208, b+160, 84400, 1672568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3770(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1775(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3698(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, c, d, e, z, l, A, B, g, h int32
	var i int32
	var n, o, C, D, p, E, F, G, H, q, f, I, r, s, J, K int64
	var L, N int64
	var O, j, k, P, Q, R float64
	t = m.G0
	b = t - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+192)) < 131073 {
		goto d
	}
	Fn1428(m, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	n = 4680771632535437312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn1979(m, b+176, b+112, -199021106)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn3808(m, b+2256, b+96, 140544, 1477952)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = y + l1
	p = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = O
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn3725(m, l1)
	a = m.M
f:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(d) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = j
	if e != 1 {
		goto g
	}
	if d&255 != 1 {
		goto a
	}
	if base.F64_eq(k, j) != 0 {
		goto c
	}
a:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn2476(m, b+2256, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto e
	}
	if h&2147483519 == 67 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		i = g
		goto i
	}
e:
	i = b
i:
	L = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
j:
	m.G0 = b + 2272
	return
b:
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(l)
	P = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = P
	if uint32(l) < 3 {
		goto a
	}
	Fn3725(m, l1)
	a = m.M
	goto a
g:
	if e&127 != 67 {
		goto k
	}
	if d&127 == 67 {
		goto l
	}
k:
	if e != d&255 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(j) {
		goto c
	}
	goto a
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	z = Fn3789(m, b+80, b+64)
	a = m.M
	if z == 0 {
		goto a
	}
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E, F, h, i, G, H, j, k, l, I, J, d, K, L int32
	var e, f, g int32
	var n, o, p, N, O, P, Q, q, r, s, R, S, T, U, t, V int64
	var W, X, Y, Z, aa, ab, ac int64
	var u, v, ad, w, x, y, z, A, ae, af, B, C, c, ag float64
	D = m.G0
	b = D - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+112)) < 131073 {
		goto d
	}
	Fn1428(m, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p != 1 {
		goto j
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(u, v) != 0 {
		goto b
	}
e:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	j = H + l1
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+216)) = ad
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+224)) = uint8(q)
	w = float64(0)
	if 3 <= uint32(base.I32_wrap_i64(q)) {
		C = w
		goto f
	}
	c = w
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto g
	}
	if f&2147483519 == 67 {
		goto g
	}
	ag = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 0 {
		g = e
		goto l
	}
g:
	g = b
l:
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
m:
	m.G0 = b + 2160
	return
i:
	return
f:
	Fn3725(m, l1)
	a = m.M
	c = C
	goto a
b:
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s != 1 {
		goto n
	}
	z = float64(0)
	if r != 1 {
		c = z
		goto a
	}
	if base.F64_eq(x, y) != 0 {
		goto c
	}
	c = z
	goto a
j:
	h = base.I32_wrap_i64(o)
	i = base.I32_wrap_i64(p)
	if i&-129 != 67 {
		goto o
	}
	if h&-129 == 67 {
		goto p
	}
o:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(v) {
		goto e
	}
	goto b
p:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	G = Fn3789(m, b+80, b+64)
	a = m.M
	if G == 0 {
		goto b
	}
	goto e
c:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	d = J + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	if K != 7 {
		goto h
	}
	ae = *(*float64)(unsafe.Add(a, uint32(d)+216))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto h
	}
	c = float64(1)
	goto a
n:
	k = base.I32_wrap_i64(r)
	l = base.I32_wrap_i64(s)
	if l&-129 != 67 {
		goto q
	}
	if k&-129 == 67 {
		goto r
	}
q:
	A = float64(0)
	if l != k {
		c = A
		goto a
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		c = A
		goto a
	}
	goto c
r:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	I = Fn3789(m, b+48, b+32)
	a = m.M
	if I != 0 {
		goto c
	}
	c = float64(0)
	goto a
h:
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = af
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(t)
	B = float64(1)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		c = B
		goto a
	}
	C = B
	goto f
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto m
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3808(m, b+224, b+96, 84400, 1143584)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2465(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3808(m, b+208, b+160, 84400, 1671776)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3770(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1775(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3698(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, d, e, i, w, f, j, x, y, z int32
	var g, k, h, l float64
	var n, A, B, C, D, o, E, F, G, H, c, p, q, I, J, r int64
	s = m.G0
	b = s - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+224)) < 131073 {
		goto e
	}
	Fn1428(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d = v + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n != 1 {
		goto f
	}
	if e != 1 {
		goto b
	}
	if base.F64_ne(k, g) != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	p = 4685526470569754624
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1510(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn3694(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2288
	return
b:
	h = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = h
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto g
	}
	if f != 1 {
		goto c
	}
	if base.F64_ne(l, h) != 0 {
		goto c
	}
	goto a
f:
	i = base.I32_wrap_i64(n)
	if i&-129 != 67 {
		goto h
	}
	if e&127 == 67 {
		goto i
	}
h:
	if i != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(g) {
		goto b
	}
	goto a
i:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	w = Fn3789(m, b+128, b+112)
	a = m.M
	if w != 0 {
		goto a
	}
	goto b
g:
	j = base.I32_wrap_i64(o)
	if j&-129 != 67 {
		goto j
	}
	if f&127 == 67 {
		goto k
	}
j:
	if j != f {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(h) {
		goto a
	}
	goto c
k:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	x = Fn3789(m, b+96, b+80)
	a = m.M
	if x == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, g, i, v, w, x, y, z, j, k, l, h, d int32
	var A, B, C, c, e, n, o, D, E, F, G int32
	var f, p, H, I, J, K, L, N, O, P, Q, R, S, q, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, r int64
	var ag, ah float64
	s = m.G0
	b = s - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	ag = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ag
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	Fn3808(m, b+256, b+176, 155704, 1397744)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if w != 72 {
		goto d
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	x = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ah))+12))
	if x == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn3808(m, b+240, b+96, 84400, 1397816)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn2465(m, b+208, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
g:
	m.G0 = b + 2336
	return
a:
	return
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn3808(m, b+224, b+160, 84400, 1690136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn2465(m, b+208, b+144, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(A) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + l
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn3770(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn1775(m, b+208, b+n, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	C = Fn3698(m, l, k)
	a = m.M
	c = C
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var z, b, h, i, A, B, C, j, k, D, E, l, d, e, c, n int32
	var F, G, o, H, p, I, q, r, s, J, K, L, N, O, P, Q int32
	var R, S, t, u, f, v, w, T, g, U, V int32
	var x, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, y int64
	_, _, _, _, _ = C, E, F, L, O
	z = m.G0
	b = z - 2288
	m.G0 = b
	h = -1
	i = 0
g:
	if h == 1 {
		s = i
		goto b
	}
	if 33030144 <= uint32(b+240) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+240)) < 131073 {
		goto c
	}
	Fn1428(m, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = k
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	if j < D {
		p = k
		goto d
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	d = *(*int32)(unsafe.Add(a, _consts[49]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	n = c
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	o = Fn1424(m, G, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = o
	if o != 0 {
		goto l
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
o:
	m.G0 = b + 2288
	return
e:
	goto m
a:
	S = int32(m.ExcTag)
	as = int64(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if s != 0 {
		goto r
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn3808(m, b+224, b+88, 177368, 1352456)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn3635(m, b+192, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = N + -1
	goto e
d:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	q = I + p*164 + -164
	r = b + 172
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto b
l:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	p = H
	goto d
j:
	c = e << 1
	goto k
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = P + -1
	ai = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn3808(m, b+224, b+152, 5712, 1352528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn1394(m, b+176, l1, b+136, b+120, b+104)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
p:
	t = int32(as)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 172
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == v {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto v
	}
	Fn21(m, f, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = g
	i = u
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = w
	goto u
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto o
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, e, l, n, k, f, K, L, N, O, c, P, o int32
	var Q, p, R, g, S, q, T, h, r, U, s, V, W, t, X, u int32
	var Y, v, Z, w, x, y, aa, z, ab, A, ac, B, d, ad, ae, C int32
	var af, ag, ah int32
	var i, D, ai, E, F, aj, ak, G, al, am, an, j, ao, ap, aq, ar int64
	var as, at int64
	var au, av, aw, ax float64
	H = m.G0
	b = H - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[15]))))
	k = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if uint32(K) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = f + n
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
	c = f
d:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+c))) = l1
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Q + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+c)+4)) = 1
	g = e + c
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = au
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto e
	}
	Fn3725(m, c)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	q = e + S
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	av = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = av
	T = 0
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	r = Fn3676(m, T, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 357
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn1778(m, b+208, b+112, b+96, 132808088)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	t = Fn3676(m, W, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + X
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u))) = h + 358
	Y = 0
	v = Fn3676(m, Y, 6)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = h + 359
	x = 0
	y = Fn3676(m, x, 6)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + aa
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = h + 360
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	A = e + ab
	aw = *(*float64)(unsafe.Add(a, uint32(A)+2280))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2288)))
	B = 4
	Fn1512(m, b+192, B)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = e + base.I32_trunc_sat_f64_u(ax)
	ad = 1542
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(ad)
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aw
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if C != 0 {
		goto f
	}
	af = Fn3776(m, 134736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(af)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn2021(m, b+144, b+80, 1059056, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn2470(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
c:
	O = Fn3698(m, n, 37)
	a = m.M
	c = O
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto g
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, h, e, d, v, w, i, x, y, j, c, z int32
	var A, k, B, C, D, E int32
	var l, F, G, H, I, f, n, J, K, L, N, g, o, O, P, Q int64
	var R, S, T, U, p int64
	var V, q, W float64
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
	Fn1428(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3808(m, b+176, b+96, 148144, 1460528)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	V = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = 3
	Fn1512(m, b+176, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = e + base.I32_trunc_sat_f64_u(q)
	v = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	w = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(w)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if i != 0 {
		goto c
	}
	x = Fn3776(m, 203488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn2021(m, b+128, b+80, 1078136, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	j = 5
	Fn1512(m, b+160, j)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	z = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(z)
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if k != 0 {
		goto e
	}
	B = Fn3776(m, 203576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(B)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn2021(m, b+128, b+48, 1078208, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	if F != 0 {
		goto g
	}
	Fn3696(m, 42, 84208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto f
g:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn1560(m, b+128, b+16, 146216, b, 1460600, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2240
	return
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto b
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1560(m, b+224, b+144, 209680, b+128, 1518200, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn3808(m, b+192, b+112, 84288, 1518272)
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
	Fn2465(m, b+192, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn3808(m, b+192, b+48, 84288, 1518344)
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
	Fn2465(m, b+192, b+32, b+16, b)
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
	Fn3696(m, 42, 84208)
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
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, n, o, S, p, q, T, U, V, r int32
	var s, t, u, W, v, w int32
	var x, X, Y, y, Z, aa, ab, ac, z, g, ad, ae, af, ag, ah, ai int64
	var aj, A, ak, d, B, h, C, f, D, i, E, c, j, F, G, H float64
	var k, I, al, e, J, l, K float64
	L = m.G0
	b = L - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+112)) < 131073 {
		goto c
	}
	Fn1428(m, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto d
	}
	c = float64(0)
f:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = j
	if uint64(z) < uint64(g+-1) {
		goto g
	}
	F = float64(0)
	if base.F64_gt(j, F)|base.F64_lt(j, F) == 1 {
		goto e
	}
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2176
	return
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn3808(m, b+2160, b+64, 147224, 1590344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	A = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	if y == 1 {
		d = A
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn1524(m, b+2160, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	d = ak
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn1524(m, b+80, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	c = base.F64_convert_i32_s(o & (q ^ -1))
	goto f
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto m
	}
	B = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	C = h
o:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
m:
	o = n
	goto j
n:
	C = base.F64_add(h, B)
	goto o
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		p = 0
		goto p
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), D)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto q
	}
	E = i
r:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
p:
	q = p
	goto l
q:
	E = base.F64_add(i, D)
	goto r
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	r = V + l1
	G = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(s) & 255
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == U {
		goto s
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
t:
	if s&255 == 1 {
		e = G
		goto u
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn1524(m, b+2160, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	e = al
u:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(w | u)
	goto b
g:
	if g == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	T = Fn3682(m, b+16)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		t = 0
		goto x
	}
	H = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto y
	}
	I = k
z:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
x:
	u = t
	goto t
y:
	I = base.F64_add(k, H)
	goto z
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto A
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto B
	}
	K = l
C:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
A:
	w = v
	goto w
B:
	K = base.F64_add(l, J)
	goto C
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, d, B, l, n, o, p, q, r, C, D, E int32
	var F, G, H, I, J int32
	var K, h, L, N, f, g, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, s int64
	var ac, i, ad, c, t, j, u, e, v, k, w, ae float64
	x = m.G0
	b = x - 4288
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+144)) < 131073 {
		goto b
	}
	Fn1428(m, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K != 1 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	d = A + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = *(*float64)(unsafe.Add(a, uint32(d)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i
	if h == 1 {
		c = i
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1524(m, b+2224, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	c = ad
e:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(o)
	p = n << (uint(o) % 32)
	e = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(d)+1096)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = p
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto i
	}
	v = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), v)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto j
	}
	w = k
k:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
i:
	r = q
h:
	if r&62914560 != 0 {
		goto l
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = 4706261610602168320
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = i
c:
	if 33030144 <= uint32(b+2240) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2240)) < 131073 {
		goto d
	}
	Fn1428(m, b+2240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn1209(m, b+2192, l1, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn471(m, b+2192, l1, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 7 {
		goto m
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto n
	}
m:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn284(m, b+2240, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn302(m, b+2240, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
n:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 4288
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto o
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	u = j
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
o:
	n = l
	goto g
p:
	u = base.F64_add(j, t)
	goto q
j:
	w = base.F64_add(k, v)
	goto k
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, l, f, G, H, n, o, I, p, q, r, J, s int32
	var t, K, L, g, h, i, N int32
	var e, u, v, w, O, P, Q, R, S, T, U, x, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af int64
	var ag, y, d, z, j, A, ah, c, B, k, C, ai float64
	D = m.G0
	b = D - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	ag = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
	if u == e {
		goto d
	}
	v = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn1778(m, b+208, b+112, b+96, 775144822)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l + G
	y = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(o) & 255
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if Q == 1 {
		p = b + 208
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn1524(m, b+144, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = b + 144
e:
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	if o&255 == 1 {
		c = y
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1524(m, b+128, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = ah
h:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(t | r)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn1560(m, b+224, b+48, 170160, b+32, 1644272, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	ai = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		i = g
		goto l
	}
c:
	i = b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
m:
	m.G0 = b + 2304
	return
a:
	return
d:
	Fn3696(m, 42, 84208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto n
	}
	z = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto o
	}
	A = j
p:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
n:
	r = q
	goto g
o:
	A = base.F64_add(j, z)
	goto p
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto q
	}
	B = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto r
	}
	C = k
s:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
q:
	t = s
	goto j
r:
	C = base.F64_add(k, B)
	goto s
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto m
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3808(m, b+224, b+96, 84400, 1668824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2465(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3808(m, b+208, b+160, 84400, 1699280)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2465(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[15]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3770(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1775(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3698(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, f, i, v, w, k, x, y, l, z, A, B int32
	var C, D int32
	var g, j, E, F, G, c, H, I, J, K, L, N, n, o, O, P int64
	var Q, R, S, T, p int64
	var d, q, U, e, r float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto d
	}
	Fn1428(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	f = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d
	j = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	if 1 < uint32((i+-1)&255) {
		goto g
	}
	q = float64(0)
	if base.F64_gt(d, q)|base.F64_lt(d, q) != 1 {
		goto b
	}
	e = d
	c = j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	if 1 < uint64(c+-1) {
		goto h
	}
	r = float64(0)
	if base.F64_gt(e, r)|base.F64_lt(e, r) != 1 {
		goto c
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
j:
	m.G0 = b + 2224
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	k = h + w
	G = int64(*(*uint8)(unsafe.Add(a, uint32(k)+720)))
	U = *(*float64)(unsafe.Add(a, uint32(k)+712))
	e = U
	c = G
	goto e
g:
	if i&255 == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	v = Fn3682(m, b+96)
	a = m.M
	if v != 0 {
		e = d
		c = j
		goto e
	}
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = h + y
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+720)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(l)+712)) = 4607182418800017408
	J = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn3808(m, b+144, b+64, 84800, 1104704)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn3808(m, b+128, b+48, 84816, 1104776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 4680956350488903680
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn2465(m, b+2208, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
h:
	if c == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	x = Fn3682(m, b+80)
	a = m.M
	if x != 0 {
		goto f
	}
	goto c
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto j
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, e, z, A, B, C, D, E, F, j, k int32
	var l, G, H int32
	var n, f, I, J, K, L, N, o, p, O, P, Q, R, S, q, T int64
	var U, V, W, X int64
	var d, r, Y, g, s, c, t, h, u float64
	v = m.G0
	b = v - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+192)) < 131073 {
		goto c
	}
	Fn1428(m, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	f = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint32((e+-1)&255) {
		goto f
	}
	r = float64(0)
	if base.F64_gt(d, r)|base.F64_lt(d, r) == 1 {
		goto d
	}
	g = d
g:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) == 1 {
		goto e
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2256
	return
a:
	return
h:
	Fn3696(m, 42, 84208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1778(m, b+176, b+64, b+48, -1554927784)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if Q == 1 {
		j = b + 176
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1524(m, b+128, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = b + 128
i:
	c = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
k:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(l | 134217730)
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1560(m, b+2240, b+16, 48576, b, 1369088, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	C = Fn3682(m, b+96)
	a = m.M
	if C == 0 {
		goto b
	}
	goto e
d:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn3808(m, b+2240, b+80, 146928, 1369016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	g = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0))
	goto g
f:
	if e&255 == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	z = Fn3682(m, b+112)
	a = m.M
	if z == 0 {
		goto l
	}
	goto d
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto m
	}
	t = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	u = h
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
m:
	l = k
	goto k
n:
	u = base.F64_add(h, t)
	goto o
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+128)) < 131073 {
		goto c
	}
	Fn1428(m, b+128)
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
	Fn3808(m, b+112, b+80, 147208, 1582424)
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
	Fn1524(m, b+2176, b+64)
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
	Fn1524(m, b+96, b+48)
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
	Fn3808(m, b+2176, b+32, 158640, 1582496)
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
	Fn1385(m, b+2176, l1, b+16)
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
	G = Fn3682(m, b)
	a = m.M
	if G == 0 {
		goto b
	}
	h = float64(1)
	goto d
}
func Fn1419(m *base.Module, l0 float64) float64 {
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
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66]))) = h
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
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64]))) = h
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
	*(*int32)(unsafe.Add(a, _consts[67])) = 48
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
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	if q == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y<<16+q+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64]))) = aO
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
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if s == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = aP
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
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if t&65535 != 0 {
		goto A
	}
	ac = 0
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	if u == ac {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, _consts[64])) = aQ
	v = u
C:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = v + r
	b = v
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = t + r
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
	aW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(f+aj+-4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66]))) = f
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
	*(*int32)(unsafe.Add(a, _consts[67])) = 48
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
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[64])))
	if B == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av<<16+B+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[64]))) = aS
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
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if D == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+D+-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = aT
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
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if E&65535 != 0 {
		goto U
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	if F == az {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, _consts[64])) = aU
	G = F
W:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = G + C
	d = G
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = E + C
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
	aX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))<<(uint(aF)%32)+-4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64]))) = f
	l = H
	goto e
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1428(m, b+304)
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
	j = 4680356017140137984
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
	Fn1778(m, b+240, b+192, b+176, -2005222134)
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
	F = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn2465(m, b+272, b+160, b+144, b+128)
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
	Fn2069(m, b+256, b+64, b+48, b+32)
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
	J = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn1925(m, b+272, b+112, b+96, b+80)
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
func Fn1480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, I, J, K, n, o, j, g, L, N, O, P, e int32
	var Q, p, h, q, R, f, k, S, c, r, T, s, l, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae int32
	var i, af, ag, t, ah, ai, aj, ak, al, u, d, v, w, x, y, am int64
	var an, ao, ap, aq, ar, as, at, z, A, B, au, av, aw int64
	var C, ax, ay, D, E float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto d
	}
	Fn1428(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	af = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	Fn3808(m, b+288, b+176, 82192, 1051920)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[15]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if uint32(L) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = g + o
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(g)>>4)))) = uint8(O)
	e = g
g:
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	q = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(K+e))) = 0
	C = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = C
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn1679(m, b+224, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	f = b + 208
	k = b + 128
	S = m.G0
	c = S - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r == 6 {
		goto h
	}
	if r != 33 {
		goto i
	}
	T = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(k)))
	l = s + base.I32_trunc_sat_f64_u(ax)
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U == T {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if V != 0 {
		goto k
	}
j:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	Fn1892(m, f, c)
	a = m.M
e:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(y+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto c
	}
m:
	Fn1512(m, b+272, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn3808(m, b+256, b+96, 376, 1051992)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn1787(m, b+224, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn3641(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	P = Fn3698(m, o, 72)
	a = m.M
	e = P
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(ay))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+W)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn3677(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn3696(m, 42, 82208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if y == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	aa = Fn3682(m, b+112)
	a = m.M
	if aa != 0 {
		goto m
	}
	goto c
	goto c
}
func Fn1515(m *base.Module, l0 int32, l1 int32) {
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
	Fn3696(m, 42, 96)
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
	Fn2219(m, b+128, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
s:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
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
	H = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn1766(m, b+112, b+96, b+80)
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
	w = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aH = Fn3698(m, S, 195)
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
	Fn3696(m, 42, 144)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[74]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[15]))))
	A = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if !(uint32(aI) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16]))) = p + U
		aJ = *(*int32)(unsafe.Add(a, _consts[18]))
		aK = 195
		*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
		q = p
		goto i
	}
	aL = Fn3698(m, U, 195)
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
	aP = Fn3685(m, u)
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
	aY = Fn3796(m, b, 1)
	a = m.M
	al = aY
	goto y
z:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn1515(m, l0, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1556(m, l0, b+16, b, l3)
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
	C = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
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
	af = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn1610(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	G = (ak + l1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[78]))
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
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	if am != 0 {
		goto n
	}
	Fn3700(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[77]))
	N = aU << 3
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[81])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[74]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[15]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[84]))
	ay = Fn3670(m, ax, 33562026, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aW = *(*int64)(unsafe.Add(a, _consts[85]))
	aX = *(*int64)(unsafe.Add(a, _consts[86]))
	Q = aW + aX
	A = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	aY = *(*int64)(unsafe.Add(a, _consts[88]))
	if aY < 51 {
		C = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[89]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn3720(m, i, 0)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[74]))))
	ap = Fn3718(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[15]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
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
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	if aG != 0 {
		goto L
	}
	Fn3700(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a5 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[84]))
	aS = Fn3670(m, aR, 33562026, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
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
	a1 = *(*int64)(unsafe.Add(a, _consts[85]))
	a2 = *(*int64)(unsafe.Add(a, _consts[86]))
	Z = a1 + a2
	D = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	a3 = *(*int64)(unsafe.Add(a, _consts[88]))
	if a3 < 51 {
		F = D
		goto P
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[89]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn3720(m, j, 0)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[74]))))
	aJ = Fn3718(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[15]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if base.I32_trunc_sat_f64_u(ap) != 73800 {
		goto b
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4679807910593691648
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
	Fn1911(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[15]))))
	h = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(ad) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + t
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn3781(m, w, c, b+208)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn3781(m, w, c, b+192)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[15]))))
	i = y * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if uint32(aj) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = f + z
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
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
	q = 4645322278144311296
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
	Fn1778(m, b+288, b+176, b+160, 132808088)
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
	Fn1787(m, b+224, b+144, b+128)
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
	Fn3641(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto c
	}
a:
	return
d:
	ag = Fn3698(m, t, 72)
	a = m.M
	c = ag
	goto e
f:
	al = Fn3698(m, z, x)
	a = m.M
	g = al
	goto g
h:
	C = A
	goto i
}
func Fn1617(m *base.Module, l0 int32, l1 int32) {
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
	h = 34166984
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
	ag = Fn3803(m, b+16, b)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == 2 {
		goto m
	}
	ak = 22292
n:
	if l1 == 1 {
		goto o
	}
	al = ak
p:
	if l1 != 0 {
		goto q
	}
	z = 19900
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
	*(*int32)(unsafe.Add(a, _consts[91])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[79]))
	if bi != 0 {
		goto u
	}
	Fn3700(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 34167000
		goto c
	case 1:
		goto v
	default:
	}
	h = 34167032
	goto c
v:
	h = 34167016
	goto c
a:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 64
	return
m:
	ak = 21388
	goto n
o:
	al = 20708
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
	aw = *(*int32)(unsafe.Add(a, _consts[91]))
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
	*(*int32)(unsafe.Add(a, _consts[91])) = S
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
	*(*int32)(unsafe.Add(a, _consts[91])) = W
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
	*(*int32)(unsafe.Add(a, _consts[91])) = aJ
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
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	*(*float64)(unsafe.Add(a, _consts[93])) = y
	u = 34169436
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[74]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[15]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[84]))
	bu = Fn3670(m, bt, 33562026, c)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bQ = *(*int64)(unsafe.Add(a, _consts[85]))
	bR = *(*int64)(unsafe.Add(a, _consts[86]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	bS = *(*int64)(unsafe.Add(a, _consts[88]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[89]))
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
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn3720(m, j, 0)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[74]))))
	bl = Fn3718(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[15]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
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
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	if bA != 0 {
		goto Y
	}
	Fn3700(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[84]))
	bM = Fn3670(m, bL, 33562026, f)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bV = *(*int64)(unsafe.Add(a, _consts[85]))
	bW = *(*int64)(unsafe.Add(a, _consts[86]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	bX = *(*int64)(unsafe.Add(a, _consts[88]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[89]))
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
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn3720(m, k, 0)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[74]))))
	bD = Fn3718(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[15]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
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
	bO = Fn3685(m, n)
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
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	*(*float64)(unsafe.Add(a, _consts[95])) = y
	u = 34169448
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[96])) = 195
	*(*float64)(unsafe.Add(a, _consts[97])) = y
	u = 34169444
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[98])) = 195
	*(*float64)(unsafe.Add(a, _consts[99])) = y
	u = 34169440
	goto d
}
func Fn1654(m *base.Module, l0 int32, l1 int32) {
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[15]))))
	h = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if uint32(N) <= uint32(d) {
		P = Fn3698(m, r, q)
		a = m.M
		i = P
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = d + r
		O = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Q = Fn1681(m, b+128, b+112, b+96)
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
	S = Fn1681(m, b+80, b+64, b+48)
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
	U = Fn1681(m, b+w, b+16, b)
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
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, N, A, O, P, ao, Q, q, ap, r, s, R, h, S, T int32
	var i, B, aq, C, D, ar, U, j, E, V, W, as, X, t, at, u int32
	var v, Y, k, Z, aa, l, F, au, G, H, av, ab, n, aw, I, ac int32
	var ad, ae, c, ax, ay, az, af, ag, J, aA, aB, aC, aD, ah, ai, K int32
	var aj, aE int32
	var aF, w, aG, x, d, aH, y, aI, z, e, aJ, f, o, aK, g, p float64
	var ak, L float64
	var aL, aM, aN, aO, aP, aQ, al, aR, aS, aT, am, aU, aV, aW int64
	_ = aw
	an = m.G0
	b = an - 144
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = N + base.I32_trunc_sat_f64_u(aF)
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if O != -1 {
		j = O
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	P = b + 80
	w = float64(0)
	ao = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(P)))
	q = Q + base.I32_trunc_sat_f64_u(aG)
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(Q+(ap-r)+-4)))
	if s < ao {
		d = w
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < R {
		D = R
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(P)+8))
	h = base.I32_wrap_i64(aN)
	if 83 <= h {
		goto q
	}
	i = 1
c:
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 < B {
		goto r
	}
	if s < r {
		d = w
		goto a
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(i)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(x)
s:
	if C < 0 {
		d = w
		goto a
	}
	D = C
h:
	d = base.F64_convert_i32_u(D)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto j
	}
	U = base.I32_trunc_sat_f64_s(d)
t:
	j = U
p:
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = N + base.I32_trunc_sat_f64_u(aH)
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if V != -1 {
		n = V
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	W = b + 64
	y = float64(0)
	as = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(W)))
	t = X + base.I32_trunc_sat_f64_u(aI)
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = *(*int32)(unsafe.Add(a, uint32(X+(at-u)+-4)))
	if v < as {
		e = y
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < Y {
		H = Y
		goto k
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(W)+8))
	k = base.I32_wrap_i64(aQ)
	if 83 <= k {
		goto v
	}
	l = 1
d:
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < F {
		goto w
	}
	if v < u {
		e = y
		goto b
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(l)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(z)
x:
	if G < 0 {
		e = y
		goto b
	}
	H = G
k:
	e = base.F64_convert_i32_u(H)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ab = base.I32_trunc_sat_f64_s(e)
y:
	n = ab
u:
	aw = base.B2i32(j < n)
	if j < n {
		goto z
	}
	I = n
A:
	if I < 1 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac|128 != 195 {
		goto B
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
C:
	if ac != 195 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax <= c {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A+ad+c))))
	f = base.F64_convert_i32_u(ay)
E:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		o = f
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		o = f
		goto e
	}
	J = base.I32_trunc_sat_f64_s(f)
F:
	if ae == 67 {
		goto G
	}
	if ae != 195 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if aA <= c {
		p = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E+ad+c))))
	g = base.F64_convert_i32_u(aB)
I:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		p = g
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		p = g
		goto f
	}
	K = base.I32_trunc_sat_f64_s(g)
J:
	if K <= J {
		goto K
	}
	L = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 144
	return
q:
	if !(85 <= uint32(h)) {
		i = 2
		goto c
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto c
	}
	if h == 90 {
		goto L
	}
	S = 8
M:
	if h == 89 {
		goto N
	}
	T = S
O:
	i = T
	goto c
L:
	S = 4
	goto M
N:
	T = 2
	goto O
i:
	aq = Fn3685(m, x)
	a = m.M
	C = aq
	goto s
r:
	if B*i+r <= s {
		D = B
		goto h
	}
	d = w
	goto a
j:
	ar = Fn3685(m, d)
	a = m.M
	U = ar
	goto t
v:
	if !(85 <= uint32(k)) {
		l = 2
		goto d
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto d
	}
	if k == 90 {
		goto P
	}
	Z = 8
Q:
	if k == 89 {
		goto R
	}
	aa = Z
S:
	l = aa
	goto d
P:
	Z = 4
	goto Q
R:
	aa = 2
	goto S
l:
	au = Fn3685(m, z)
	a = m.M
	G = au
	goto x
w:
	if F*l+u <= v {
		H = F
		goto k
	}
	e = y
	goto b
m:
	av = Fn3685(m, e)
	a = m.M
	ab = av
	goto y
B:
	Fn3696(m, 42, 50704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if j < n {
		goto T
	}
	ak = float64(0)
U:
	L = ak
	goto o
z:
	I = j
	goto A
V:
	L = float64(0)
	goto o
e:
	if base.F64_lt(o, float64(0)) != 0 {
		goto W
	}
	af = 2147483647
X:
	if base.F64_ne(o, o) != 0 {
		goto Y
	}
	ag = af
Z:
	J = ag
	goto F
D:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn1655(m, b+128, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		aJ = *(*float64)(unsafe.Add(a, uint32(b)+128))
		f = aJ
		goto E
	}
g:
	return
W:
	af = -2147483648
	goto X
Y:
	ag = 0
	goto Z
f:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aa
	}
	ah = 2147483647
ab:
	if base.F64_ne(p, p) != 0 {
		goto ac
	}
	ai = ah
ad:
	K = ai
	goto J
G:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(c)
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	Fn1655(m, b+128, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = aK
	goto I
H:
	Fn3696(m, 42, 50704)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ah = -2147483648
	goto ab
ac:
	ai = 0
	goto ad
K:
	if K < J {
		goto V
	}
	aj = c + 1
	if I == aj {
		goto n
	}
	c = aj
	goto C
T:
	ak = float64(1)
	goto U
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cc = *(*float64)(unsafe.Add(a, _consts[80]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	ac = bb + 2
	H = *(*int32)(unsafe.Add(a, _consts[102]))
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
	bd = Fn3698(m, e, 0)
	a = m.M
	n = bd
a:
	af = 2147483647
	if uint32(n) < uint32(af) {
		goto v
	}
	J = af
w:
	aW = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto f
	}
	bl = 0
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	if ag == bl {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ah+J, ah+base.I32_trunc_sat_f64_u(aW), ag)
f:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	bm = 0
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, _consts[102])) = e
p:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[101]))
	o = ai + 2
	*(*int32)(unsafe.Add(a, _consts[101])) = o
	cd = *(*float64)(unsafe.Add(a, _consts[103]))
	*(*uint16)(unsafe.Add(a, uint32(ai+(c+base.I32_trunc_sat_f64_u(cd))))) = uint16(ab)
	bo = *(*int32)(unsafe.Add(a, _consts[101]))
	aj = bo + 32
	K = *(*int32)(unsafe.Add(a, _consts[102]))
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
	bq = Fn3698(m, f, 0)
	a = m.M
	p = bq
b:
	am = 2147483647
	if uint32(p) < uint32(am) {
		goto D
	}
	N = am
E:
	aX = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto h
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[101]))
	if an == by {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ao+N, ao+base.I32_trunc_sat_f64_u(aX), an)
h:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	bz = 0
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, _consts[102])) = f
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	bA = 0
	ce = *(*float64)(unsafe.Add(a, _consts[103]))
	A = c + base.I32_trunc_sat_f64_u(ce) + o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(A))) = F
	bB = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bB + 32
	if l2 < 1 {
		goto F
	}
	B = l1
G:
	cf = *(*float64)(unsafe.Add(a, _consts[80]))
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
	cg = *(*float64)(unsafe.Add(a, _consts[103]))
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
	ch = *(*float64)(unsafe.Add(a, _consts[103]))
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
	ci = *(*float64)(unsafe.Add(a, _consts[103]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[101]))
	aG = bJ + 4
	P = *(*int32)(unsafe.Add(a, _consts[102]))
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
	bL = Fn3698(m, g, 0)
	a = m.M
	s = bL
c:
	aJ = 2147483647
	if uint32(s) < uint32(aJ) {
		goto Y
	}
	R = aJ
Z:
	aY = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto k
	}
	bT = 0
	aK = *(*int32)(unsafe.Add(a, _consts[101]))
	if aK == bT {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aL+R, aL+base.I32_trunc_sat_f64_u(aY), aK)
k:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(R)
	*(*int32)(unsafe.Add(a, _consts[102])) = g
S:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	bV = 0
	cj = *(*float64)(unsafe.Add(a, _consts[103]))
	bW = *(*int32)(unsafe.Add(a, _consts[101]))
	aM = 256
	if aM < d {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj)+bW))) = aN
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aO + 4
	aP = aO + 8
	S = *(*int32)(unsafe.Add(a, _consts[102]))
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
	bZ = Fn3698(m, h, 0)
	a = m.M
	t = bZ
d:
	aS = 2147483647
	if uint32(t) < uint32(aS) {
		goto ai
	}
	U = aS
aj:
	aZ = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto m
	}
	b7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[101]))
	if aT == b7 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aU+U, aU+base.I32_trunc_sat_f64_u(aZ), aT)
m:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	b8 = 0
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[102])) = h
ac:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	b9 = 0
	ck = *(*float64)(unsafe.Add(a, _consts[103]))
	ca = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck)+ca))) = C
	cb = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cb + 4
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
	bc = Fn3685(m, u)
	a = m.M
	ad = bc
	goto s
q:
	u = base.F64_convert_i32_s(H)
	goto r
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[74]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[15]))))
	I = ae * 12
	i = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	if uint32(be) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))) = i + y
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bk = Fn3698(m, y, 0)
	a = m.M
	n = bk
	goto a
v:
	J = n
	goto w
g:
	bp = Fn3685(m, v)
	a = m.M
	ak = bp
	goto A
y:
	v = base.F64_convert_i32_s(K)
	goto z
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[74]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[15]))))
	L = al * 12
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	if uint32(br) <= uint32(j) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))) = j + z
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bx = Fn3698(m, z, 0)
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
	bK = Fn3685(m, w)
	a = m.M
	aH = bK
	goto V
T:
	w = base.F64_convert_i32_s(P)
	goto U
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[74]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[15]))))
	Q = aI * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	if uint32(bM) <= uint32(k) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = k + D
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bS = Fn3698(m, D, 0)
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
	bY = Fn3685(m, x)
	a = m.M
	aQ = bY
	goto af
ad:
	x = base.F64_convert_i32_s(S)
	goto ae
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[74]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[15]))))
	T = aR * 12
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if uint32(b0) <= uint32(l) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))) = l + E
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	b6 = Fn3698(m, E, 0)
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
func Fn1783(m *base.Module, l0 int32, l1 int32) {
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	A = 195
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[15]))))
	p = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if uint32(ah) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = h + B
	ai = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(A)
	c = h
f:
	i = b + c
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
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
		J = 48464
		goto i
	}
	e = q
	j = 0
j:
	D = b + j
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(ak)
	E = e + 1
	if E < e {
		goto k
	}
	F = E
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[108]))))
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
	J = j + 48466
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
	s = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[109])))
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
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
		ad = 48480
		goto C
	}
	f = w
	o = 0
D:
	X = b + o
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[111]))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(ap)
	Y = f + 1
	if Y < f {
		goto E
	}
	Z = Y
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[112]))))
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
	ad = o + 48482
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
	Fn3696(m, 42, 48400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = Fn3698(m, B, A)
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
func Fn1869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, j, E, F, G, H, I, k, J, K, L, N, l, O, n int32
	var e, P, Q, R, S, o, p, f, q, T, U, r, V, c, d, g int32
	var W, X, h, Y, Z, i, aa, ab, s, t, u, v, w, ac, x int32
	var y, ad, ae, af, ag, ah, z, ai, aj, ak, al, am, A, an, B, ao int64
	var ap, aq, C, ar, as int64
	var at, au, av, aw float64
	_ = Q
	D = m.G0
	b = D - 112
	m.G0 = b
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	j = base.I32_wrap_i64(y)
	if j == 7 {
		goto c
	}
	if j != 33 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1870(m, b+96, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(at, float64(0)) != 0 {
		goto b
	}
	Fn3696(m, 42, 72984)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	if base.I32_wrap_i64(z) == 7 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn1768(m, b+80, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 7 {
		goto d
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	l = 16
	Fn1534(m, b+96, b+l)
	a = m.M
	O = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = n + base.I32_trunc_sat_f64_u(av)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&l == O {
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = R + 1
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	o = S * 20
	if o < 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = p
i:
	q = n + 16 + f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = T & 21
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(U)
	r = f + 20
	if r < o+p {
		f = r
		goto i
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	B = A & 4294967295
	if B == 7 {
		C = B
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn1768(m, b+96, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	C = aq
j:
	if base.I32_wrap_i64(C) != 7 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = c + base.I32_trunc_sat_f64_u(aw)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if g != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	h = W
l:
	if h < 1 {
		goto e
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	i = Y
m:
	if g != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = c + aa
	t = 20
o:
	u = *(*int32)(unsafe.Add(a, uint32(s+t*i)))
	v = int32(uint32(u)>>3) & 252
	w = 1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114]))) = int32(int64(w<<(uint(u)%32)) | int64(ac))
	x = i + w
	if h != x {
		i = x
		goto m
	}
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 112
	return
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+80))
	k = I + base.I32_trunc_sat_f64_u(au)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	K = J | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(K)
	goto b
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn1768(m, b+80, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 7 {
		goto b
	}
	goto c
a:
	return
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	h = X
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c+Z+g*24)+8))
	s = c + ab + 8
	t = 12
	goto o
}
func Fn1903(m *base.Module, l0 float64) float64 {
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
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	A = 5
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(af)%32))+uint32(_consts[15]))))
	l = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if uint32(ag) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = f + B
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3696(m, 42, 2984)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	E = 5
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(ak)%32))+uint32(_consts[15]))))
	n = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if uint32(al) <= uint32(g) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = g + F
	am = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ai = Fn3698(m, B, A)
	a = m.M
	C = ai
	goto j
l:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn1507(m, b+128, b+80)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto m
	}
d:
	return
n:
	an = Fn3698(m, F, E)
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
	H = Fn3676(m, ao, 4)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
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
	if base.I32_trunc_sat_f64_u(av) == 73824 {
		goto a
	}
	x = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1778(m, b+128, b+48, b+32, 132808088)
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
	Fn1787(m, b+96, b+16, b)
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
	as = Fn3682(m, b+64)
	a = m.M
	if as == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1515(m, b+16, b)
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
	Fn3696(m, 45, 49784)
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
	aB = *(*int32)(unsafe.Add(a, _consts[79]))
	if aB != 0 {
		goto r
	}
	Fn3700(m)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[74]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[15]))))
	x = R * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	if uint32(aL) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = p + S
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(p)>>4)))) = uint8(aN)
	l = p
	goto b
D:
	l = Q
	goto b
E:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	a9 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a9) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	aK = Fn3670(m, aJ, 33562026, e)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = o + P
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(o)>>4)))) = uint8(O)
	Q = o
	goto f
r:
	aC = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[85]))
	a6 = *(*int64)(unsafe.Add(a, _consts[86]))
	af = a5 + a6
	D = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	a7 = *(*int64)(unsafe.Add(a, _consts[88]))
	if a7 < 51 {
		F = D
		goto G
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[89]))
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
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, af)
	a = m.M
R:
	if uint32(j) < 8193 {
		goto S
	}
	aD = Fn3720(m, j, O)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[74]))))
	aE = Fn3718(m, v)
	a = m.M
	if aE == 0 {
		goto E
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[15]))))
	w = v * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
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
	aP = *(*int32)(unsafe.Add(a, _consts[79]))
	if aP != 0 {
		goto T
	}
	Fn3700(m)
	a = m.M
	goto g
U:
	l = V
	goto b
V:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	be = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(be) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[84]))
	aY = Fn3670(m, aX, 33562026, f)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = q + U
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(q)>>4)))) = uint8(T)
	V = q
	goto h
T:
	aQ = 0
	ba = *(*int64)(unsafe.Add(a, _consts[85]))
	bb = *(*int64)(unsafe.Add(a, _consts[86]))
	ao = ba + bb
	G = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	bc = *(*int64)(unsafe.Add(a, _consts[88]))
	if bc < 51 {
		I = G
		goto X
	}
	bd = *(*int64)(unsafe.Add(a, _consts[89]))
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
	at = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn3719(m, ao)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	aR = Fn3720(m, k, T)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[74]))))
	aS = Fn3718(m, y)
	a = m.M
	if aS == 0 {
		goto V
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[15]))))
	z = y * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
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
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1760(m, b+64, b+16, b)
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
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = Fn3803(m, b+16, b)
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
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn3803(m, b+80, b+64)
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
	Fn2163(m, b+112, b+16, b)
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
	Fn1760(m, b+128, b+48, b+32)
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
func Fn2174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, b, i, e, G, H, I, k, J, K, L, N, l, n, o int32
	var j, f, O, P, Q, R, g, S, p, h, q, T int32
	var r, s, c, t, u, v, w, x, y, z, d, A, U, V, B, C int64
	var W, X, Y, Z, aa, ab, ac, D int64
	var ad, ae float64
	E = 0
	r = 0
	F = m.G0
	b = F - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(ad)
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == E {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto f
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	w = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn1778(m, b+160, b+80, b+64, 1607383141)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if y == 0 {
		goto d
	}
	if y != 7 {
		goto g
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto d
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L != 0 {
		goto i
	}
h:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
b:
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	n = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[15]))))
	j = n * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if uint32(O) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = f + o
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = 72
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(f)>>4)))) = uint8(Q)
	g = f
k:
	S = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	q = g + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(g)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn3641(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 192
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+I)))
	if c == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		k = b + 144
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
c:
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+N)))
	if d == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		l = b + 144
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	R = Fn3698(m, o, 72)
	a = m.M
	g = R
	goto k
}
func Fn2175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, ad, ae, C, af, ag, ah, d, D, E, F, g, ai int64
	var aj, b, G, H, p, h, ak, al, am, an, e, ao, I, i, J, K int32
	var j, q, f, ap, aq, ar, as, at, au, L, c, N, O, P, Q, k int32
	var l, av, R, S, aw, T, U, ax, ay, az, V, aA, aB, r, aC, aD int32
	var aE, s, aF, aG, W, aH, aI, aJ, n, aK, X, t, u, v, aL, aM int32
	var aN, o, w, Y, Z, aO, x, y, aa, ab, aP, aQ int32
	var z, ac, aR float64
	A = 0
	aj = m.G0
	b = aj - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	G = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[15]))))
	p = G * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if uint32(ak) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = h + H
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(h)>>4)))) = uint8(am)
	e = h
f:
	ao = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	i = I + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	J = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, I+J, int32(0), int32(32))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[15]))))
	q = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	if uint32(ap) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16]))) = f + j
	aq = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = -2
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(f)>>4)))) = uint8(ar)
	if j == 0 {
		L = f
		goto b
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, at+f, as, j)
	c = f
h:
	if -1 < e {
		P = e
		goto i
	}
	z = base.F64_convert_i32_u(e)
	if base.F64_lt(z, float64(0)) != 0 {
		goto j
	}
	N = 2147483647
k:
	if base.F64_ne(z, z) != 0 {
		goto l
	}
	O = N
m:
	P = O
i:
	Q = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + c
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	if c == Q {
		goto a
	}
	av = 0
	R = *(*int32)(unsafe.Add(a, _consts[79]))
	if R == av {
		goto a
	}
	S = int32(uint32(c) >> 4)
	if uint32(c) < uint32(R) {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	T = int32(uint32(c) >> 5)
	U = aw + T&134217472 + T&224
	ad = *(*int64)(unsafe.Add(a, uint32(U)))
	ae = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(S))%64))&(ae^-1) == 0 {
		goto o
	}
n:
	ax = *(*int32)(unsafe.Add(a, _consts[117]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(c)>>9)))) = uint8(ay)
o:
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(az+S))))
	if V == 11 {
		goto a
	}
	if V == 246 {
		goto a
	}
	aA = 11
	aB = *(*int32)(unsafe.Add(a, _consts[118]))
	r = int32(uint32(c) >> 13)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+r))))
	switch aC + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
a:
	ac = base.F64_convert_i32_u(c)
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = k + base.I32_trunc_sat_f64_u(aR)
	aK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	t = X
	u = aK
	v = X
r:
	if t != v {
		goto s
	}
	o = u
	w = t
t:
	Y = k + w
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z <= o {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = k + (aO + o<<3)
	y = o
v:
	d = *(*int64)(unsafe.Add(a, uint32(x)))
	if d != -1 {
		goto w
	}
	aa = y + 1
	if Z != aa {
		x = x + 8
		y = aa
		goto v
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 160
	return
e:
	an = Fn3698(m, H, 72)
	a = m.M
	e = an
	goto f
b:
	c = L
	goto h
g:
	au = Fn3698(m, j, 0)
	a = m.M
	L = au
	goto b
j:
	N = -2147483648
	goto k
l:
	O = 0
	goto m
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(c)>>4)))) = uint8(aA)
	goto a
q:
	if c&8191 != 0 {
		goto a
	}
	goto c
p:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[119]))
	s = aE + r*12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if aF&8 == aD {
		W = r
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	W = aG
x:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aI = base.I32_rem_u_s(c-W<<13, aH)
	if aI == 0 {
		goto c
	}
	goto a
s:
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(v)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aL = Fn2124(m, b+64, b+48, u)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(n)))
		o = aL
		w = aN
		goto t
	}
y:
	return
w:
	if 18444492273895866367 < uint64(d) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ac
	F = 11
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	Fn1592(m, b+128, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	t = aQ
	u = y + 1
	v = w
	goto r
z:
	if d&4398046511104 != 0 {
		ab = b + 144
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn2222(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if base.I32_wrap_i64(e) != 12 {
		goto e
	}
	S = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ad))+8))
	if h == S {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	T = Fn2102(m, b+176)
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
	i = Fn2103(m, b+160, b+144, b+128)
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
	z = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn2125(m, l0, b+112, b+96)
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
	Fn1507(m, b+272, b+192)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return
g:
	Fn3696(m, 42, 26840)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3696(m, 42, 25320)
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
	Fn2098(m, b+240, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[120]))
	if Z != 12 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1592(m, b+272, b+32, b+16, b)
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
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	au = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(au^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn1592(m, b+112, b+96, b+80, b+64)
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
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	w = int32(uint32(c) >> 5)
	x = aa + w&134217472 + w&224
	aI = *(*int64)(unsafe.Add(a, uint32(x)))
	aJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(aJ^-1) == 0 {
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
p:
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn3696(m, 42, 5656)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 5600)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[119]))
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
	U = Fn2102(m, b+48)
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
	s = Fn2103(m, b+32, b+16, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[119]))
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
func Fn2275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, e, t, u, v, w, f int32
	var g, x, y, z, A, B, h, C, D, E, F, G, i, H, I, J int64
	var K, L, j, N, O, P, Q, R int64
	var S, T, c, k, U, V, d float64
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
	Fn1428(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4636526185122103296
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != g {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(S, float64(97)) != 0 {
		goto c
	}
	c = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4634274385308418048
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = i
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H != i {
		goto i
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(U, float64(65)) != 0 {
		goto e
	}
	d = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
h:
	m.G0 = b + 2192
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4638285403726544896
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C != h {
		goto j
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(T, float64(122))
k:
	c = base.F64_convert_i32_u(e)
	goto d
g:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	p = Fn3802(m, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint32(p) <= 1 {
		goto c
	}
	c = float64(0)
	goto d
j:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	r = Fn3802(m, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r < 1)
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4636033603912859648
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != j {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.F64_le(V, float64(90))
m:
	d = base.F64_convert_i32_u(f)
	goto f
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	t = Fn3802(m, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if uint32(t) <= 1 {
		goto e
	}
	d = float64(0)
	goto f
l:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	v = Fn3802(m, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = base.B2i32(v < 1)
	goto m
}
func Fn2280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, f, h, t, u, v, w, x, y, z, A, B int32
	var d, C, D, i, j, E, F, G, H, I, J, K, L, N, O, k int64
	var P, Q int64
	var R, c, l, n, g, o, e float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+144)) < 131073 {
		goto d
	}
	Fn1428(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = s + base.I32_trunc_sat_f64_u(R)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
g:
	if h != 72 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	n = base.F64_convert_i32_u(t)
i:
	if base.F64_lt(c, n) != 0 {
		goto e
	}
	e = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2224
	return
a:
	return
f:
	c = base.F64_add(c, float64(1))
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = c
	if h != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c, base.F64_convert_i32_s(x)) == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(y)
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn2275(m, b+2208, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(k+-1) {
		goto k
	}
	g = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_gt(o, g)|base.F64_lt(o, g) != 1 {
		e = g
		goto b
	}
	goto f
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	v = Fn3802(m, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto e
	}
	e = float64(1)
	goto b
h:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn2466(m, b+2208, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = l
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j
	if i != j {
		goto l
	}
	n = l
	goto i
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2463(m, b+112, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
k:
	if k == 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	B = Fn3682(m, b)
	a = m.M
	if B != 0 {
		goto f
	}
m:
	e = float64(0)
	goto b
}
func Fn2283(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+96)) < 131073 {
		goto e
	}
	Fn1428(m, b+96)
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
	D = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2280(m, b+80, b+48)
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
	Fn2466(m, b+80, b+64)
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
	I = *(*int32)(unsafe.Add(a, _consts[1]))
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
	H = Fn3682(m, b+32)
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
	Fn2281(m, b+80, b)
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
	Fn2466(m, b+80, b+16)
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
func Fn2308(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, I, J, K, L, d int64
	var N, O, P, Q, e, f, R, S, g int64
	var T, h, i float64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto c
	}
	Fn1428(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	Fn2273(m, a+224, a+144, a+128)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	Fn3808(m, a+208, a+112, 401504, 1713896)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	Fn2285(m, a+240, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn3808(m, a+224, a+80, 371080, 1713968)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if r != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = 1
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	T = *(*float64)(unsafe.Add(b, uint32(a)+224))
	t = *(*int32)(unsafe.Add(b, uint32(s+base.I32_trunc_sat_f64_u(T))))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(t)
f:
	d = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if 1 < uint64(d+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+208))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto b
	}
d:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
h:
	m.G0 = a + 2304
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	Fn2466(m, a+176, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	goto f
b:
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	Fn3808(m, a+192, a+32, 371080, 1714040)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	f = 4690118580883161088
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	R = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	Fn2270(m, l0, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
g:
	if d == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	v = Fn3682(m, a+48)
	b = m.M
	if v == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, n, H, o, p, k, c, I, J int32
	var K, L, d, N, q, e, r, O, s, t, l, f, P, Q, R, S int32
	var g, T, u, h, v, U, V, W, i, X, Y, Z int32
	var j, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, w, x, aq, ar, as, at, y, au int64
	var av, aw, z float64
	A = m.G0
	b = A - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+272)) < 131073 {
		goto b
	}
	Fn1428(m, b+272)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn2273(m, b+256, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn3808(m, b+240, b+128, 401960, 1714544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if F != 0 {
		goto d
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto c
	}
d:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn3808(m, b+224, b+112, 401960, 1714616)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = 0
	H = Fn3788(m, b+96, n, n)
	a = m.M
	if H != 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[15]))))
	k = o * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if uint32(I) <= uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = c + p
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(c)>>4)))) = uint8(K)
	d = c
f:
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = q + d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, q+r, int32(0), int32(32))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn3808(m, b+192, b+80, 401960, 1714688)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	i = d
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	X = 0
	Fn3773(m, i, X, b+16)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(i)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn2271(m, l0, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[15]))))
	l = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if uint32(P) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = f + t
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	g = f
i:
	T = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	h = u + g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	v = g + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn2293(m, b+192, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	aq = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2472(m, b+176, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	W = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if W|base.I32_trunc_sat_f64_u(aw) != 0 {
		goto j
	}
	z = float64(402336)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = z
	i = g
	goto g
e:
	L = Fn3698(m, p, 72)
	a = m.M
	d = L
	goto f
h:
	S = Fn3698(m, t, 72)
	a = m.M
	g = S
	goto i
j:
	z = float64(402328)
	goto k
}
func Fn2386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u int32
	var c, e, v, w, x, y, z, d, A, B, C, D, E, F, G, H int64
	var f, I, J, K, L, N, g, h, O, P, Q, R int64
	var S, i, j, T float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto c
	}
	Fn1428(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4638707616191610880
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != e {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(S, float64(128)) != 0 {
		goto d
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn2385(m, b+2256, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(f+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
f:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_add(T, float64(131072))
b:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
k:
	m.G0 = b + 2272
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	A = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn2476(m, b+192, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn2472(m, l0, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
g:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	o = Fn3802(m, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto h
	}
	goto d
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	goto b
i:
	if f == 0 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	t = Fn3682(m, b+96)
	a = m.M
	if t == 0 {
		goto f
	}
	goto e
j:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	h = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1975(m, b+192, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1428(m, b+240)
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
	Fn1655(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn3808(m, b+224, b+128, 497304, 1723264)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	Fn1942(m, l0, b+192, b+176)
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
	if 2647 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+176)) < 131073 {
		goto d
	}
	Fn1428(m, b+176)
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
	Fn1760(m, b+160, b+16, b)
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
	Fn1680(m, b+160, b+96, b+80)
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
	Fn1760(m, b+160, b+128, b+112)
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1760(m, b+160, b+64, b+48)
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
	Fn2158(m, b+160, b+32, c)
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
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1428(m, b+240)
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
	Fn1706(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn3808(m, b+224, b+128, 497368, 1723696)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	Fn2106(m, l0, b+192, b+176)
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
	if 2647 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1428(m, b+240)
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
	Fn1700(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn3808(m, b+224, b+128, 497384, 1723768)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	Fn1943(m, l0, b+192, b+176)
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
	if 2647 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2486(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+240)) < 131073 {
		goto c
	}
	Fn1428(m, b+240)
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
	Fn3808(m, b+224, b+112, 5336, 1724560)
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
	Fn2475(m, b+208, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	y = *(*int32)(unsafe.Add(a, _consts[84]))
	z = Fn3670(m, y, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	Fn2157(m, l0, b+192)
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
	Fn2156(m, l0, b+176)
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
	Fn2155(m, l0, b+160)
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
	Fn2146(m, l0, b+144)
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
	Fn2151(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(V)
	g = *(*int32)(unsafe.Add(a, uint32(u+f)))
	if 2647 <= uint32(g) {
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
	v = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[128])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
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
	Fn3808(m, b+224, b+128, 49072, 1725136)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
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
	Fn2101(m, l0, b+192, b+176)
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
	Fn2097(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(U)
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if 2647 <= uint32(g) {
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
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1428(m, b+240)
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
	Fn1705(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn3808(m, b+224, b+128, 57320, 1725280)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	Fn2105(m, l0, b+192, b+176)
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
	if 2647 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1428(m, b+240)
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
	Fn1699(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn3808(m, b+224, b+128, 497528, 1725712)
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
	Fn2464(m, b+208, b+112, b+96, b+80)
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
	Fn1663(m, l0, b+192, b+176)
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
	if 2647 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[128])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2514(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	m.G0 = b + 96
	return
n:
	Fn3696(m, 42, 0)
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
	q = Fn3676(m, Z, 4)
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
	t = Fn3676(m, ab, 4)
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
	w = Fn3676(m, ad, 4)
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
	z = Fn3676(m, af, 4)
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
func Fn2513(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2514(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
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
	q = Fn3676(m, Z, 4)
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
	t = Fn3676(m, ab, 4)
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
	w = Fn3676(m, ad, 4)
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
	z = Fn3676(m, af, 4)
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
func Fn3162(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 464
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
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
	Fn523(m, l0, f, a+256, a+240, a+224, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 464
	return
}
func Fn3690(m *base.Module, l0 float64, l1 int32) float64 {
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
	bu = *(*float64)(unsafe.Add(a, _consts[129]))
	if base.F64_ge(l0, bu) == aC {
		goto h
	}
	aE = 0
	bv = *(*float64)(unsafe.Add(a, _consts[131]))
	if base.F64_lt(l0, bv) == aE {
		goto h
	}
	if l1 == 0 {
		goto j
	}
	aF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
j:
	bw = *(*float64)(unsafe.Add(a, _consts[136]))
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
	S = *(*int32)(unsafe.Add(a, _consts[130]))
	if -1 < S {
		h = S
		goto b
	}
	z = 1
	o = Fn3646(m, 33561806)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = z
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
	A = Fn3646(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aI == 47 {
		goto l
	}
	U = 33561573
m:
	if A != 0 {
		goto n
	}
	W = 33561581
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = c + 16
	aK = Fn3661(m, X, 1024, U, c)
	a = m.M
	p = Fn2436(m, X, 33561783)
	a = m.M
	if p == 0 {
		goto e
	}
	Y = 4
	aL = Fn3662(m, c+12, 1, Y, p)
	a = m.M
	if aL != Y {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 1718180436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
p:
	aQ = Fn2455(m, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn3663(m, P, Z, b+72, b+76, Z, b+80)
	a = m.M
	bB = int64(*(*int32)(unsafe.Add(a, uint32(C)+36)))
	aS = Fn3664(m, P+bB, C)
	a = m.M
	if -1 < aS {
		aa = C
		goto s
	}
r:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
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
	ae = *(*int32)(unsafe.Add(a, _consts[130]))
	if -1 < ae {
		j = ae
		goto c
	}
	E = 1
	s = Fn3646(m, 33561806)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = E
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
	F = Fn3646(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aZ == 47 {
		goto w
	}
	ag = 33561573
x:
	if F != 0 {
		goto y
	}
	ai = 33561581
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a1 = Fn3661(m, aj, 1024, ag, d)
	a = m.M
	t = Fn2436(m, aj, 33561783)
	a = m.M
	if t == 0 {
		goto f
	}
	ak = 4
	a2 = Fn3662(m, d+12, 1, ak, t)
	a = m.M
	if a2 != ak {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
A:
	a7 = Fn2455(m, t)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn3663(m, Q, al, b+72, b+76, al, b+80)
	a = m.M
	bC = int64(*(*int32)(unsafe.Add(a, uint32(H)+36)))
	a9 = Fn3664(m, Q+bC, H)
	a = m.M
	if -1 < a9 {
		am = H
		goto C
	}
B:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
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
	*(*float64)(unsafe.Add(a, _consts[129])) = y
	*(*float64)(unsafe.Add(a, _consts[136])) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[135])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[134])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[133])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[132])) = bG
	*(*float64)(unsafe.Add(a, _consts[131])) = base.F64_add(y, float64(3.6e+06))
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
	D = 33562199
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
	U = 33561557
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aJ != 0 {
		goto K
	}
	V = 33561581
L:
	W = V
	goto o
K:
	V = A
	goto L
e:
	aN = Fn1402(m, g, 44)
	a = m.M
	if aN != 0 {
		B = 0
		goto M
	}
	aO = Fn1402(m, g, 47)
	a = m.M
	B = base.B2i32(aO == 0)
M:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = B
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
	ag = 33561557
	goto x
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a0 != 0 {
		goto N
	}
	ah = 33561581
O:
	ai = ah
	goto z
N:
	ah = F
	goto O
f:
	a4 = Fn1402(m, i, 44)
	a = m.M
	if a4 != 0 {
		G = 0
		goto P
	}
	a5 = Fn1402(m, i, 47)
	a = m.M
	G = base.B2i32(a5 == 0)
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = G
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
	an = *(*int32)(unsafe.Add(a, _consts[130]))
	if -1 < an {
		l = an
		goto d
	}
	I = 1
	u = Fn3646(m, 33561806)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = I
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
	J = Fn3646(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf == 47 {
		goto R
	}
	ap = 33561573
S:
	if J != 0 {
		goto T
	}
	ar = 33561581
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bh = Fn3661(m, as, 1024, ap, e)
	a = m.M
	v = Fn2436(m, as, 33561783)
	a = m.M
	if v == 0 {
		goto g
	}
	at = 4
	bi = Fn3662(m, e+12, 1, at, v)
	a = m.M
	if bi != at {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bj != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
V:
	bn = Fn2455(m, v)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn3663(m, R, au, b+72, b+76, au, b+80)
	a = m.M
	bL = int64(*(*int32)(unsafe.Add(a, uint32(L)+36)))
	bp = Fn3664(m, R+bL, L)
	a = m.M
	if -1 < bp {
		av = L
		goto Y
	}
X:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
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
	N = 33562199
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
	ap = 33561557
	goto S
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bg != 0 {
		goto ah
	}
	aq = 33561581
ai:
	ar = aq
	goto U
ah:
	aq = J
	goto ai
g:
	bk = Fn1402(m, k, 44)
	a = m.M
	if bk != 0 {
		K = 0
		goto aj
	}
	bl = Fn1402(m, k, 47)
	a = m.M
	K = base.B2i32(bl == 0)
aj:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = K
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
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn3705(m, e)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 0
	al = *(*int64)(unsafe.Add(a, _consts[85]))
	l = j & -8192
	*(*int64)(unsafe.Add(a, _consts[85])) = al + base.I64_extend_i32_u(l)
	I = *(*int32)(unsafe.Add(a, _consts[118]))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I+b))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[119]))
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
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(N+b+f+1))) = uint8(t)
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(O+h+-12))) = b
	P = *(*int32)(unsafe.Add(a, _consts[118]))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(P+b+f+u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, _consts[119]))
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
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	x = w + b
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(S+x))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(U+x*12)+8)) = b
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[116]))
	d = W + b<<8&134217472
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = am | G
	an = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | G
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao & -2
	X = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	B = aa + b*12
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if C&1 != 0 {
		goto m
	}
	ab = C | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(ab)
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	ad = *(*int32)(unsafe.Add(a, _consts[139]))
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
	*(*int32)(unsafe.Add(a, _consts[139])) = o
	ae = 0
	p = Fn1424(m, D, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[137])) = p
	if p == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[138]))
	E = p
	q = af
n:
	*(*int32)(unsafe.Add(a, _consts[138])) = q + 1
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
	ah = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[84]))
	aj = m.G0
	F = 16
	r = aj - F
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ak = Fn3655(m, ai, 33562098, c)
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
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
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
		L = Fn3789(m, f+16, f)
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
func Fn3839(m *base.Module, l0 float64) float64 {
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
			t = Fn3838(m, l0, g)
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
