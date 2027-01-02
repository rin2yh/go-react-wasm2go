package p310

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p309"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4441200)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4441272)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, e int32
	var c, y, z, A, B, C, D, E, F, G, H, I, J, f, g, K int64
	var L, h, N, O int64
	var d, i, j, k float64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+208, b+128, 97528, 3415344)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	q = Fn10129(m, b+112, 102696, 19)
	a = m.M
	if q == 0 {
		d = float64(0)
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, l0, b+96, 133880, 3415416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10157(m, b+192, b+80, 97528, 3415488)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	t = Fn10129(m, b+64, 102240, 13)
	a = m.M
	d = base.F64_convert_i32_s(t)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	i = float64(0)
	if base.F64_gt(d, i)|base.F64_lt(d, i) != 1 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+144, b+48, 133880, 3415560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn10157(m, b+176, b+32, 207456, 3415632)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn10157(m, b+160, b+16, 244688, 3415704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(h+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = float64(0)
	e = base.F64_gt(j, k) | base.F64_lt(j, k) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
e:
	m.G0 = b + 2272
	return
a:
	return
f:
	if base.B2i32(h == 0) != 0 {
		e = 1
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	x = Fn10003(m, b)
	a = m.M
	e = base.B2i32(x == 0)
	goto c
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, g, h, v, w, x int32
	var c, y, z, i, A, B, d, j, C, D, E, F, G, H, I, k int64
	var J, K, L, N, O, P, Q, R, S, l int64
	var T, U, V float64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	Fn10157(m, b+272, b+160, 137896, 5572464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	g = r
e:
	h = g + l1
	V = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn10157(m, b+256, b+64, 127168, 5572608)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2336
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
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	U = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn9870(m, b+224, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if t == 0 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9166(m, b+208, b+96, 137896, b+80, 5572536, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = e
	goto e
}
func Fn374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, k, c, e, E, f, i, F, l, n, o, G, H int32
	var I, p, q, r, g, J, h, j, K, s, t, u, L, N, O, v int32
	var w, x, d, y, P, Q int32
	var z, R, S, T, U, V, W, A, X, Y, Z int64
	var aa, ab, ac, ad, ae float64
	B = m.G0
	b = B - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = E
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + F
	n = i & 65535
	o = n << 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = l + o + i&65528 + 8
	q = G
h:
	r = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto i
	}
	g = r
j:
	if g == 0 {
		h = r
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
k:
	ac = *(*float64)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[7])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + K
	t = j & 65535
	u = t << 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	v = s + u + j&65528 + 8
	w = L
l:
	ad = *(*float64)(unsafe.Add(a, uint32(v)))
	x = 2
	Fn9120(m, l0, x)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = c + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if y != 0 {
		goto m
	}
	P = Fn10115(m, 469848)
	a = m.M
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(P)
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9394(m, b+80, b+16, 2288328, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
n:
	m.G0 = b + 2144
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(aa)
	goto f
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn9162(m, b+80, b+48, 469752, 4242120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	p = b + 80
	q = I
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ab)
	goto j
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9162(m, b+80, b+32, 469768, 4242192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	v = b + 80
	w = O
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto n
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, i, d, c, t, j, u, v, w, k, x, y, z int32
	var A int32
	var e, l, f, n, B, g, C, D, E, F, o, G, p, h, H, I int64
	var J, K, L, N, O, P, Q int64
	var R, S, T, U float64
	q = m.G0
	b = q - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = i + d
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = R
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + t
	S = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	Fn9881(m, b+240, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn9870(m, b+192, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = T
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = i + w
	G = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	U = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = U
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = Fn10113(m, x+4124, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(y)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2320
	return
a:
	return
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto f
}
func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, c, d, v, e, f, w, i, j, k, x, y int32
	var z, A, B, C int32
	var l, D, E, F, G, g, H, I, J, K, L, n, N, O, o, p int64
	var P, Q, R, S, T, U int64
	var V, W, q, r float64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = f & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	W = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = W
h:
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	if 1 < uint64(g+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	Fn10155(m, b+160, b+64, 454800, 4054776, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4691557429287059456
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9870(m, b+128, b+48, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn10015(m, b)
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
e:
	d = base.I32_trunc_sat_f64_u(V)
	goto f
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+144, b+96, 454784, 4054704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto k
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
l:
	m.G0 = b + 2240
	return
i:
	if g == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	y = Fn10003(m, b+80)
	a = m.M
	if y != 0 {
		goto j
	}
	goto b
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto l
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4472592)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4472664)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v int32
	var e, w, x, y, z, d, A, B, C, c, D, E, F, G, f, H int64
	var I, J, K, L, N, O, P, g, h, Q, R int64
	var i, j, k, l float64
	n = m.G0
	b = n - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn10157(m, b+208, b+144, 428544, 4033464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	if 1 < uint64(d+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2288
	return
a:
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9870(m, b+192, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(f+-1) {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
l:
	goto i
g:
	if d == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	r = Fn10003(m, b+128)
	a = m.M
	if r == 0 {
		goto f
	}
	goto e
k:
	if f == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	t = Fn10003(m, b+64)
	a = m.M
	if t == 0 {
		goto b
	}
	goto l
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn1462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, d, c, p, q, r, s, e, f, t, u, v int32
	var w, x, y, z, A, B float64
	var g, C, D, h, E, i, F, j, G, k, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W int64
	l = m.G0
	b = l - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = w
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	Fn10157(m, b+352, b+176, 316048, 4903440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = x
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	y = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = y
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn10157(m, b+304, b+160, 624312, 4903512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = z
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn10157(m, b+272, b+144, 599480, 4903584)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+240, b+128, 459608, 4903656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	f = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	Fn10157(m, b+192, b+112, 128032, 4903728)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn5540(m, l0, u, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, g, c, d, x, e, f, y, h, i, j, z int32
	var A, B, C, D, E int32
	var k, F, G, H, I, J, K, l, n, L, N, o, O, P, Q, R int64
	var p, q, S, T int64
	var U, V, r, s float64
	t = m.G0
	b = t - 2240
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	Fn9907(m, b+2224, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + y
	i = f & 65535
	j = i << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = I
	V = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = V
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+144, b+80, 97528, 3500016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn1472(m, b+2224, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(o+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
k:
	m.G0 = b + 2240
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(U)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn9162(m, b+2224, b+96, 245536, 3499944)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9907(m, b+2224, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn9906(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
j:
	if o == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	C = Fn10003(m, b+48)
	a = m.M
	if C == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, f, r, s, t, u, c, d, g, h int32
	var v, w, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, i, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, j int64
	var Z float64
	k = m.G0
	b = k - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn10157(m, b+256, b+176, 592104, 5909928)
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Z))+12))
	if r == q {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn10157(m, b+240, b+96, 111680, 5910000)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
g:
	m.G0 = b + 2320
	return
a:
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+224, b+160, 111680, 6316512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	c = Fn10049(m, u, 72)
	a = m.M
	d = f + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn10109(m, c, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9301(m, b+208, b+g, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, t, u, v int32
	var g, h, w, e, i, c, j, k, x, y, l, f, z, A, B, C int64
	var D, E, F, G, H, I, J, K, L int64
	var N, O float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
c:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r + l1
	N = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	Fn10157(m, b+288, b+176, 6328, 2804208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	i = 4682086648442257408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	j = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	k = 4685644118313926656
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	Fn9933(m, b+208, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = O
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9876(m, b+208, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2368
	return
a:
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto e
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, j, c, d, A, e, h, B, k, l, n, C, D int32
	var o, f, E, g, i, F, p, q, r, G, H int32
	var I, J, K, L, N, O, s, t, P, Q, R, S, T, U, V, W int64
	var u, v, X, Y, w int64
	var Z, aa, ab, ac float64
	x = m.G0
	b = x - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + B
	l = h & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aa = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aa
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn9870(m, b+112, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	ac = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ac
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9881(m, b+112, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2208
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(Z)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9162(m, b+112, b+96, 435984, 5848800)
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
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9162(m, b+112, b+32, 444216, 5848872)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, g, e, w, x, c int32
	var d, y, z, A, B, C, D, E, F, G, H, I, J, K, L, h int64
	var i, N, O, P, Q, R, S, T, U int64
	var j, k, l, f float64
	n = m.G0
	b = n - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn10157(m, b+208, b+144, 139696, 6152856)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	j = float64(0)
	r = Fn10129(m, b+128, 608024, 4)
	a = m.M
	if r == 0 {
		f = j
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn10157(m, b+192, b+112, 139696, 6152928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	t = Fn10129(m, b+96, 608024, 4)
	a = m.M
	if t == 0 {
		f = j
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn10157(m, b+160, b+80, 111736, 6153000)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn10157(m, b+176, b+64, 111736, 6153072)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	l = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if i != 1 {
		goto e
	}
	c = base.B2i32(h == 1) & base.F64_eq(k, l)
b:
	f = base.F64_convert_i32_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2272
	return
a:
	return
e:
	g = base.I32_wrap_i64(h)
	e = base.I32_wrap_i64(i)
	if e&-129 != 67 {
		goto f
	}
	if g&-129 == 67 {
		N = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b))) = P
		Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
		w = Fn10130(m, b+16, b)
		a = m.M
		c = w
		goto b
	}
f:
	if e != g {
		c = 0
		goto b
	}
	if e == 4 {
		R = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
		U = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
		x = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(x == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(l))
	goto b
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, d, e, f int64
	g = m.G0
	b = g - 4352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn10157(m, b+240, b+112, 139696, 4652088)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	k = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if k == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn1976(m, l0, l1, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 4352
	return
a:
	return
f:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+224, b+64, 139696, 4655400)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	o = Fn10129(m, b+48, 597280, 4)
	a = m.M
	if o == 0 {
		goto g
	}
	if 33030144 <= uint32(b+2304) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+2304)) < 131073 {
		goto d
	}
	Fn8678(m, b+2304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693598054148734976
	goto c
g:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+208, b+32, 594416, 4655472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn1976(m, b+192, l1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if I&4294967167 != 67 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn10143(m, l0, 3, b+128)
	a = m.M
	goto c
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9072(m, b+176, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, d, n, o, p, q, r, s int32
	var c, e, t, u, f, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, g, h float64
	i = m.G0
	a = i - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	U = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = U
	if e != 9 {
		goto e
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn8778(m, a+192, a+112)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+192))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
d:
	O = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn8800(m, a+240, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	S = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
h:
	m.G0 = a + 2320
	return
a:
	return
e:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	Fn10157(m, a+208, a+176, 97168, 6215784)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	Fn9870(m, l0, a+160, a+144, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
b:
	x = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	Fn10157(m, a+224, a+80, 97168, 3751728)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn9870(m, a+240, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
f:
	if f == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	n = Fn10003(m, a+96)
	b = m.M
	if n == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, d, n, o, p, q, r, s int32
	var c, e, t, u, f, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, g, h float64
	i = m.G0
	a = i - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	U = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = U
	if e != 9 {
		goto e
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn8778(m, a+192, a+112)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+192))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
d:
	O = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn8800(m, a+240, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	S = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
h:
	m.G0 = a + 2320
	return
a:
	return
e:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	Fn10157(m, a+208, a+176, 97168, 6291600)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	Fn9870(m, l0, a+160, a+144, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
b:
	x = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	Fn10157(m, a+224, a+80, 97168, 5489808)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn9870(m, a+240, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
f:
	if f == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	n = Fn10003(m, a+96)
	b = m.M
	if n == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var y, z, A, B, e, f, g, C, D, E, F, G, H, I, J, K int64
	var L, h, N, O, P, i int64
	var d, Q, R, S float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+208, b+128, 721928, 5532936)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+192, b+112, 723760, 5533008)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn10157(m, b+160, b+96, 444352, 5533080)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if r == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9166(m, b+144, b+80, 444352, b+64, 5533152, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = d
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	R = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	t = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if t == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9166(m, b+176, b+48, 725136, b+32, 5533224, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	S = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9166(m, b+144, b+16, 724936, b, 5533296, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2288
		return
	}
a:
	return
d:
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
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, h, e, c, i, v, w, x, j, y, z, A, B int32
	var C int32
	var d, k, l, n, g, f, o, D, E, F, p, q, G, H, I int64
	var J, K, L, r, N, O float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 5)
	a = m.M
	c = h + e
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = J
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = K
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = L
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, i+4048, e)
	a = m.M
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(v)
	Fn10056(m, e)
	a = m.M
	Fn9120(m, b+96, 2)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = r
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = h + x
	N = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = N
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn9881(m, b+144, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+128, b+32, 427536, 4330680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if p == 0 {
		goto h
	}
	if p != 7 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(O) != 0 {
		goto c
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	B = Fn10113(m, i+4049, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(B)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9892(m, b+96, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4470288)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4470360)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, f, x, g, y, h, i, z, A, B int32
	var j, C, D, d, c, k, E, F, l, G, H, I, J, K, L, N int64
	var O, P int64
	var Q, R, e, n, o, p, S, q, r, s float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn10157(m, b+176, b+112, 3152, 5536464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	g = f + x
	R = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = base.F64_gt(n, e) | base.F64_lt(n, e)
	if h != 0 {
		goto g
	}
	o = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if h == 0 {
		goto b
	}
d:
	m.G0 = b + 2256
	return
a:
	return
b:
	switch base.I32_wrap_i64(d) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10157(m, b+128, b, 293344, 5536536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	q = float64(1)
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto k
	}
	r = float64(0)
l:
	if base.I32_wrap_i64(P) != 0 {
		goto m
	}
	s = r
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
f:
	if l != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
g:
	o = e
	goto h
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	i = Fn10003(m, b+48)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if i != 0 {
		goto p
	}
	p = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i != 0 {
		goto d
	}
	goto b
p:
	p = float64(0)
	goto q
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn8796(m, b+128, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn8760(m, b+128, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
k:
	r = q
	goto l
m:
	s = q
	goto n
}
func Fn3041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, d, e, x, y, z, A, B int32
	var c, C, D, E, F, f, g, G, H, I, J, K, L, h, i, N int64
	var O, P, Q, R, S int64
	var T, j, k, l, n, o float64
	p = m.G0
	b = p - 2304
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn10157(m, b+208, b+128, 146936, 4258248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if t != 72 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(T))))
	k = base.F64_convert_i32_u(v)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = float64(0)
	d = base.F64_gt(k, l)
	if d != 0 {
		goto g
	}
	n = l
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if d != 0 {
		goto c
	}
d:
	m.G0 = b + 2304
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn10157(m, b+192, b+64, 146936, 4258320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn9878(m, b+176, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn10157(m, b+160, b+16, 97528, 4258392)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	B = Fn10129(m, b, 104536, 22)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(B)
	goto d
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	e = Fn10149(m, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if e == 1 {
		goto j
	}
	o = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if e != 1 {
		goto d
	}
	goto c
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn9872(m, b+2288, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	if f != g {
		goto i
	}
	k = j
	goto f
g:
	n = float64(1)
	goto h
j:
	o = float64(1)
	goto k
}
func Fn3332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4439832)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4439904)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4439616)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4439688)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, i, c, d, e, B, f, h, C, j, k, l, D int32
	var E, F, G, H int32
	var n, o, I, J, K, p, q, L, N, r, s, t, O, u, P, Q int64
	var g, R, S int64
	var v, T, U, w, x float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	if o == 7 {
		goto f
	}
	e = i
g:
	if e == 0 {
		f = i
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
h:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	j = c + C
	k = h & 65535
	l = k << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	T = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn9881(m, l0, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = U
	r = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	Fn9906(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(u+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+160))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
e:
	m.G0 = b + 2272
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(v)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9162(m, b+176, b+112, 305744, 3615216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9881(m, b+176, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
j:
	if u == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	G = Fn10003(m, b+32)
	a = m.M
	if G != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, f, e, u, v, w int32
	var c, x, y, z, A, g, B, C, D, h, i, E, F, G, H, j int64
	var k, I, J, d, K, L, N, O, P, Q int64
	var l, n, R, S float64
	o = m.G0
	b = o - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9886(m, l0, b+144, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
e:
	m.G0 = b + 2320
	return
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	R = *(*float64)(unsafe.Add(a, uint32(f)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = R
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(S) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn9293(m, b+240, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 4692887151161901056
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9233(m, b+224, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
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
	goto e
f:
	if g == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	s = Fn10003(m, b+112)
	a = m.M
	if s != 0 {
		goto e
	}
	goto b
c:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	goto g
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4472808)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4472880)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn3975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v int32
	var e, w, x, c, y, z, A, B, f, C, D, E, F, G, H, I int64
	var J, K, L, d, N, O, P, g, h, Q, R int64
	var i, j, k, l float64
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
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	Fn9870(m, b+192, b+144, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(f+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn10157(m, b+208, b+48, 428544, 4033320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	if 1 < uint64(d+-1) {
		goto i
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto j
	}
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2288
	return
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto k
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	if f == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	r = Fn10003(m, b+96)
	a = m.M
	if r == 0 {
		goto f
	}
	goto e
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto b
i:
	if d == 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		goto d
	}
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, t, d, u, v, e, w, x, y, z int32
	var A, f, g, h float64
	var i, B, C, D, j, E, F, k, l, c, n, o, p, G, H, I int64
	var J, K, L, N, O, P, Q int64
	q = m.G0
	b = q - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	A = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn9900(m, b+256, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(j+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2320
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(e)
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto e
	}
i:
	k = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Fn9121(m, b+224, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9901(m, b+224, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
f:
	if j == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	v = Fn10003(m, b+128)
	a = m.M
	if v != 0 {
		goto d
	}
	goto b
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto h
}
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, c, d, h, u, v, e, w, x, y, z, A int32
	var B int32
	var i, j, C, D, E, F, G, H, I, J, K, L, k, l, N, O int64
	var n, P int64
	var f, o, g, p, Q float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+160)) < 131073 {
		goto e
	}
	Fn8678(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = f
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j != 1 {
		goto f
	}
	if d != 1 {
		goto a
	}
	if base.F64_eq(o, f) != 0 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2224
	return
b:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto i
	}
	p = float64(0)
	if base.F64_gt(g, p)|base.F64_lt(g, p) != 1 {
		goto d
	}
	goto a
f:
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto j
	}
	if d&127 == 67 {
		goto k
	}
j:
	if h != d {
		goto a
	}
	if d != 4 {
		goto l
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	u = Fn10146(m, b+112, b+96)
	a = m.M
	if u == 0 {
		goto c
	}
	goto a
l:
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(f) {
		goto a
	}
	goto c
k:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	v = Fn10130(m, b+80, b+64)
	a = m.M
	if v == 0 {
		goto a
	}
	goto c
d:
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y == 0 {
		goto h
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9166(m, b+2208, b+32, 46288, b+16, 4464168, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Q
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn4197(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto g
i:
	if e&255 == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	w = Fn10003(m, b+48)
	a = m.M
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z int32
	var c, A, B, h, i, C, D, d, e, E, F, j, k, G, H, l int64
	var I, J, K, L, N, O, P, Q, R, S, n int64
	var f, g, o, p float64
	q = m.G0
	a = q - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+272)) < 131073 {
		goto d
	}
	Fn8678(m, a+272)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	Fn10157(m, a+256, a+160, 592104, 4541928)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = D
	Fn9940(m, a+208, a+144, a+128)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if d == 0 {
		goto f
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if d != 7 {
		e = d
		g = f
		goto e
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		e = d
		g = f
		goto e
	}
f:
	e = 7
	g = float64(0)
e:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = g
	E = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	Fn10157(m, a+208, a+112, 428560, 4542000)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	Fn9881(m, a+176, a+96, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+176))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto b
	}
c:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2320
	return
a:
	return
b:
	K = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = L
	Fn10157(m, a+224, a+48, 592120, 4542720)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	S = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = S
	Fn4512(m, a+208, l1, a+32, a+16, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
g:
	if l == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	x = Fn10003(m, a+64)
	b = m.M
	if x == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, k, c, d, y, e, i, z, l, n, o, A, p int32
	var f, B, g, j, C, q, r, s, D, E, F int32
	var h, G, H, I, J, K, L, N, O, P, Q, t, u, R, S, T int64
	var U, V, W, X, Y int64
	var Z, aa, ab, ac float64
	v = m.G0
	b = v - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aa
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	p = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	ac = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ac
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(Z)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn9162(m, b+112, b+96, 261712, 2983056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ab)
	goto k
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9162(m, b+112, b+80, 261408, 2983128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, f, x, g, e, y, z, d, A, B int32
	var h, C, i, D, j, k, E, F, G, H, I, J, K, L, l, c int64
	var n, o, p, q, N, O int64
	var P, r, s float64
	t = m.G0
	b = t - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C&4294967167 != 67 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = w + l1
	P = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn10157(m, b+240, b+64, 511240, 4423992)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	s = *(*float64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto e
	}
	d = base.B2i32(j == 1) & base.F64_eq(r, s)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2320
	return
a:
	return
d:
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 4692610898865422336
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	q = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	Fn9118(m, b+224, b+144, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn10015(m, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = base.I32_wrap_i64(j)
	e = base.I32_wrap_i64(k)
	if e&-129 != 67 {
		goto f
	}
	if g&-129 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b))) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
		y = Fn10130(m, b+16, b)
		a = m.M
		d = y
		goto b
	}
f:
	if e != g {
		d = 0
		goto b
	}
	if e == 4 {
		I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
		J = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
		z = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(z == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s))
	goto b
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4471800)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4471872)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, j, c, d, A, e, h, B, k, l, n, C int32
	var D, o, f, E, g, i, F, p, q, r, G, H, I int32
	var s, J, K, L, N, O, P, Q, R, S, t, u, T, U, V, W int64
	var v int64
	var X, Y, Z float64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
i:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + B
	l = h & 65535
	n = l << 3
	*(*int64)(unsafe.Add(a, uint32(k+n+h&65528)+8)) = 4607182418800017408
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))) = uint8(C)
j:
	o = 0
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Q
	Z = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = Z
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9870(m, b+2176, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2192
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(X)
	goto h
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9166(m, b+2176, b+80, 444976, b+64, 4009776, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(Y)
	goto l
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn9162(m, b+2176, b+48, 443768, 4009848)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, g, h, v, w, x int32
	var c, y, z, i, A, B, d, j, C, D, E, F, G, H, I, k int64
	var J, K, L, N, O, P, Q, R, S, l int64
	var T, U, V float64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	Fn10157(m, b+272, b+160, 137896, 5572896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	g = r
e:
	h = g + l1
	V = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn10157(m, b+256, b+64, 127168, 5573040)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2336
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
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	U = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn9870(m, b+224, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if t == 0 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9166(m, b+208, b+96, 137896, b+80, 5572968, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = e
	goto e
}
func Fn5095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4441416)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4441488)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = t
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	Fn10157(m, a+368, a+224, 186784, 5430912)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = x
	Fn10157(m, a+336, a+208, 183536, 5430984)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+320, a+192, 136616, 5431056)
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
	v = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+272, a+128, 183536, 5431128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn10157(m, a+256, a+112, 368, 5431200)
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
func Fn5375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, e, w, c, x, y, z, f, A, B, h, C, D int32
	var E, F, G, i, H int32
	var I, g, j, d float64
	var k, l, J, K, n, o, L, N, p, q, O, P, r, s, Q, R int64
	t = m.G0
	b = t - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e|128 != 195 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = w + base.I32_trunc_sat_f64_u(I)
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	switch x + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2240
	return
e:
	return
d:
	d = float64(1)
	goto b
h:
	if e != 195 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = F
j:
	if i != 62 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = 4683508316976971776
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	H = Fn10130(m, b+112, b+96)
	a = m.M
	if H != 0 {
		goto d
	}
	goto a
g:
	if e != 195 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = A
l:
	switch h&65535 + -60 {
	case 0:
		goto m
	default:
		goto a
	case 2:
		goto n
	}
f:
	if e != 195 {
		goto o
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = y
p:
	g = float64(1)
	if f&65527 == 37 {
		d = g
		goto b
	}
	if f == 43 {
		d = g
		goto b
	}
	if f&65533 != 60 {
		goto a
	}
	d = g
	goto b
o:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = z
	goto p
k:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = B
	goto l
n:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	q = 4683507767221157888
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	E = Fn10130(m, b+80, b+64)
	a = m.M
	if E == 0 {
		goto a
	}
	goto d
m:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	j = float64(1)
	C = Fn10130(m, b+48, b+32)
	a = m.M
	if C != 0 {
		d = j
		goto b
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	o = 4683508866732785664
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	D = Fn10130(m, b+16, b)
	a = m.M
	if D == 0 {
		goto a
	}
	d = j
	goto b
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = G
	goto j
}
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4470504)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4470576)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4440408)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 483120, 4440480)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, g, e, f, v, c, h, w, x, y, z int32
	var A, B, C, D, E int32
	var d, F, G, i, H, I, J, K, L, j, N, O, P, Q, R, S int64
	var T, U, k, l, V, W, X, Y, Z, aa, ab, ac, n int64
	var ad, ae, o, p float64
	q = m.G0
	b = q - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	Fn5633(m, b+304, l1, b+184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	g = u + l1
	ad = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	e = b + 224
	f = b + 168
	v = m.G0
	c = v - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	Fn8721(m, c+32, c+16)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(j+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
h:
	Fn9120(m, b+272, 4)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn10157(m, b+256, b+136, 376, 5269488)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9306(m, b+208, b+120, b+104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -2251799813685248
	k = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	Fn9895(m, b+240, b+88, b+72, b+56, 0, b+200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn5620(m, b+208, b+40, b+24, b+8)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2368
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(ae))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(y)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	z = Fn10003(m, b+152)
	a = m.M
	if z != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, g, e, f, w, c, h, x, y, z, A, B int32
	var C, D, E, F int32
	var d, i, G, H, I, J, K, j, L, N, O, P, Q, R, S, T int64
	var k, l, U, V, n, o, W, X, Y, Z, p int64
	var aa, ab, q, r float64
	s = m.G0
	b = s - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = v + l1
	aa = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aa
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	e = b + 224
	f = b + 168
	w = m.G0
	c = w - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	Fn8721(m, c+32, c+16)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(j+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
h:
	Fn9120(m, b+272, 4)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn10157(m, b+256, b+136, 376, 5269848)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9306(m, b+208, b+120, b+104)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -2251799813685248
	k = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	Fn9895(m, b+240, b+88, b+72, b+56, 0, b+200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn5620(m, b+208, b+40, b+24, b+8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(ab))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(z)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	A = Fn10003(m, b+152)
	a = m.M
	if A != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, d int64
	var L, N, O, P, e, f, Q, R, g int64
	var S, h, i float64
	j = m.G0
	a = j - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+272)) < 131073 {
		goto d
	}
	Fn8678(m, a+272)
	b = m.M
	l = m.ExcPending
	if l != 0 {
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
	x = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	Fn10157(m, a+256, a+160, 183536, 6028512)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	Fn10157(m, a+192, a+144, 368, 6028584)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if p != 7 {
		goto b
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+192))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn10157(m, a+240, a+128, 593864, 6028656)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	Fn10157(m, a+224, a+112, 183536, 6028728)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	Fn10157(m, a+208, a+96, 593888, 6028800)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	Fn9886(m, a+176, a+80, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if 1 < uint64(d+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+176))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2320
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn10157(m, a+192, a+32, 183536, 6028872)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn5690(m, a+192, l1, a+16, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	if d == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	u = Fn10003(m, a+48)
	b = m.M
	if u == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, f, s, t, d, e, u, v, w int32
	var x int32
	var c, y, z, g, A, B, C, D, E, F, G, H, h, I, J, K int64
	var L, N, O, P, i int64
	var j float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+160, b+128, 128016, 5098560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if g != 1 {
		goto e
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto b
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2288
	return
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
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+224, b+112, 128016, 5098632)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+208, b+96, 128016, 5098704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	d = Fn10049(m, t, 72)
	a = m.M
	e = s + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10109(m, d, f, b+80)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn10109(m, d, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn8762(m, b+192, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn3492(m, b+176, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+160, b+16, 128016, b, 5098776, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	if base.I32_wrap_i64(g) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, g, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, d, G, H, I, J, K, L int64
	var N, O, P, Q, R int64
	var e, h, S, i, j, k, l float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+192, b+128, 139696, 5099928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	f = Fn10129(m, b+112, 606096, 13)
	a = m.M
	if f != 0 {
		g = f
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+176, b+96, 139696, 5100000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	s = Fn10129(m, b+80, 606224, 11)
	a = m.M
	g = s
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	e = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	h = float64(0)
	if base.F64_gt(e, h)|base.F64_lt(e, h) != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto g
	}
	i = float64(0)
h:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 7 {
		goto i
	}
	j = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
f:
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	if 1 < uint64(d+-1) {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+176))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
c:
	m.G0 = b + 2256
	return
a:
	return
g:
	i = float64(1)
	goto h
i:
	j = i
	goto j
b:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn10157(m, b+160, b+48, 183536, 5100072)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+144, b+32, 111736, 5100144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9886(m, l0, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
k:
	if d == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	u = Fn10003(m, b+64)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, f, H, I, J, K, L int64
	var N, d, O, P, Q, R, S, T, U int64
	var V, g, h, i, j float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	V = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = V
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn10157(m, b+208, b+144, 183536, 5063496)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn10157(m, b+192, b+128, 111736, 5063568)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn9886(m, b+176, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(f+-1) {
		goto g
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	if 1 < uint64(d+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	m.G0 = b + 2288
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn10157(m, l0, b+64, 183536, 5063640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn5795(m, b+176, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	s = Fn10003(m, b+80)
	a = m.M
	if s != 0 {
		goto e
	}
	goto c
b:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn10157(m, b+160, b+16, 183536, 5063712)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn5794(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
h:
	if d == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	v = Fn10003(m, b+32)
	a = m.M
	if v != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, s, t, u, v, e int32
	var c, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, g, P, Q int64
	var d, h, i, j float64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn10157(m, b+2288, b+144, 97528, 4884072)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn10157(m, b+2272, b+128, 139696, 4884144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	f = Fn10129(m, b+112, 48096, 6)
	a = m.M
	if f != 0 {
		goto d
	}
	d = base.F64_convert_i32_u(f)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) != 1 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+176, b+48, 111736, 6090216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn9886(m, b+160, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(g+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	j = float64(0)
	e = base.F64_gt(i, j) | base.F64_lt(i, j) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
f:
	m.G0 = b + 2304
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+2256, b+96, 97528, 4884216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10157(m, b+2240, b+80, 607976, 4884288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	s = Fn10129(m, b+64, 654424, 15)
	a = m.M
	d = base.F64_convert_i32_s(s)
	goto e
g:
	if base.B2i32(g == 0) != 0 {
		e = 1
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	v = Fn10003(m, b)
	a = m.M
	e = base.B2i32(v == 0)
	goto c
}
func Fn5926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, k, c, e, A, l, B, C, f, D, n, E, F int32
	var g, h, o, p, G int32
	var d, H, i, I, J, K, q, L, N, O, j, P, Q, R, S, T int64
	var r, U, s int64
	var V, t, u, v, W, w float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	V = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = V
	t = *(*float64)(unsafe.Add(a, uint32(c)+504))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	if i&127 != 67 {
		goto e
	}
	e = -32
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if A != base.I32_trunc_sat_f64_u(t) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = 0
g:
	l = e + 4
	if l != 0 {
		e = l
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9878(m, b+128, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(q+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto b
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
i:
	m.G0 = b + 2272
	return
a:
	return
b:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	W = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	w = *(*float64)(unsafe.Add(a, uint32(c)+504))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	if j&127 != 67 {
		goto j
	}
	f = -32
k:
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if D != base.I32_trunc_sat_f64_u(w) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = 0
l:
	n = f + 4
	if n != 0 {
		f = n
		goto k
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn9885(m, b+144, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	g = Fn10049(m, F, 72)
	a = m.M
	h = k + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	o = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn10109(m, g, p, b+o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(g)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9100(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
h:
	if q == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	C = Fn10003(m, b+64)
	a = m.M
	if C == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u, v, w, x, y, z, A int32
	var B float64
	var d, C, D, E, g, F, G, H, I, h, J, K, L, N, e, O int64
	var P, i, j, f, k, l int64
	n = m.G0
	b = n - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	r = Fn10129(m, b+144, 97272, 1)
	a = m.M
	if r != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	s = Fn10129(m, b+128, 125960, 1)
	a = m.M
	if s != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4693142306579021824
	g = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g
	if d&127 != g {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	t = Fn10130(m, b+112, b+96)
	a = m.M
	if t != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4693142375298498560
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	if d&127 != h {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	u = Fn10130(m, b+80, b+64)
	a = m.M
	if u != 0 {
		goto b
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	v = Fn10154(m, b+48, b+32)
	a = m.M
	if v == 0 {
		goto g
	}
	Fn5927(m, b+2272, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 4687814554267156480
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn5928(m, l0, l1, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 2288
	return
a:
	return
b:
	Fn5927(m, b+2272, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4663679724281659392
	Fn10056(m, l1)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto d
g:
	Fn5927(m, b+2272, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, s, t, f, c, g, u, v, w int32
	var h, i, x, y, z, A, B, C, j, k, l, D, E, n, F, G int64
	var H, I, J, K, L, N, O, o int64
	var P, Q, R, S float64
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+224, b+96, 720984, 5887896)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y&4294967167 != 67 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
d:
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4695660875401396224
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn10143(m, b+176, 3, b+128)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f = 2
	Fn9120(m, b+192, f)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = d + base.I32_trunc_sat_f64_u(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if g != 0 {
		goto e
	}
	u = Fn10115(m, 863128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(u)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn9394(m, b+176, b+64, 2569704, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2304
		return
	}
a:
	return
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9072(m, b+176, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto f
}
func Fn6078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, z, A, e, B, C, D, E, F, G, H, I int64
	var J, K, d, L, N, O, P, Q, R, S, T, U, V, W int64
	var f, g, h, i float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn10157(m, b+224, b+160, 99656, 3692472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9881(m, b+208, b+144, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(e+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+208))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
f:
	m.G0 = b + 2288
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn10157(m, l0, b+96, 103960, 3692544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9881(m, b+176, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	goto e
g:
	if e == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	p = Fn10003(m, b+112)
	a = m.M
	if p != 0 {
		goto e
	}
	goto c
b:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn10157(m, b+192, b+32, 99104, 3692616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9881(m, b+176, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
h:
	if d == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	s = Fn10003(m, b+48)
	a = m.M
	if s != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, f, h, i, c, q, r, j, s, t, u, v int32
	var d, w, x, y, z, A, B, g, k, C, D, E, e, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	Fn8774(m, b+256, b+176, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(U, float64(0)) != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = f + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	V = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = 4
	Fn9120(m, b+240, i)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = f + base.I32_trunc_sat_f64_u(X)
	q = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(q)
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(B)
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = W
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if j != 0 {
		goto d
	}
	s = Fn10115(m, 540080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9394(m, b+208, b+96, 2330808, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.G0 = b + 2320
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9873(m, l0, b+144, b+128, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto e
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, j, c, e, C, f, h, D, k, l, n int32
	var E, F, o, d, G, g, i, H, p, q, r, s, I, J, K int32
	var t, L, N, O, P, Q, R, S, T, u, U, V, W, X, Y, Z int64
	var v, w, aa, ab, ac float64
	x = m.G0
	b = x - 2160
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+80)) < 131073 {
		goto c
	}
	Fn8678(m, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(t+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 436680)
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
d:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto j
	}
	e = j
k:
	if e == 0 {
		f = j
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = C
l:
	if f == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(h)>>16) != f {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	*(*int64)(unsafe.Add(a, uint32(k+n+h&65528)+8)) = 0
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))) = uint8(E)
m:
	o = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 7 {
		goto n
	}
	d = o
o:
	if d == 0 {
		g = o
		goto p
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = G
p:
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[36])))
	if int32(uint32(i)>>16) != g {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + H
	q = i & 65535
	r = 3
	s = q << (uint(r) % 32)
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(p+s+i&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < uint32(r) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2160
	return
h:
	if t == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	A = Fn10003(m, b+64)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
i:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = base.I32_trunc_sat_f64_u(aa)
	goto k
f:
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9166(m, b+2144, b+48, 125312, b+32, 3750432, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	d = base.I32_trunc_sat_f64_u(ab)
	goto o
g:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+2144, b+16, 436512, b, 3750504, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6812(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, e, f, d, g, N, O int64
	h = m.G0
	a = h - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k != 5 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4691297532226043904
e:
	m.G0 = a + 2336
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+272, a+80, 128016, 4834680)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn10157(m, a+256, a+64, 222232, 4834752)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if w&4294967167 != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
g:
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn10157(m, a+224, a+32, 128040, 4834824)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	Fn10157(m, a+208, a+16, 222232, 4834896)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if H&4294967167 != 67 {
		goto h
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
c:
	e = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	Fn10143(m, l0, 5, a+96)
	b = m.M
	goto e
f:
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn9072(m, a+192, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	Fn9072(m, a+176, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, z, A, e, B, C, D, E, F, G, H, I int64
	var J, K, d, L, N, O, P, Q, R, S, T, U, V, W int64
	var f, g, h, i float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn10157(m, b+224, b+160, 99280, 4109208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9881(m, b+208, b+144, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(e+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+208))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
f:
	m.G0 = b + 2288
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn10157(m, l0, b+96, 99224, 4109280)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9881(m, b+176, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	goto e
g:
	if e == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	p = Fn10003(m, b+112)
	a = m.M
	if p != 0 {
		goto e
	}
	goto c
b:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn10157(m, b+192, b+32, 99016, 4109352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9881(m, b+176, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
h:
	if d == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	s = Fn10003(m, b+48)
	a = m.M
	if s != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn7041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t int32
	var c, d, u, v, e, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L int64
	var f, g float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	d = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	Fn9903(m, b+176, b+144, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(e+-1) {
		goto h
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto d
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	n = Fn10129(m, b+96, 214544, 5)
	a = m.M
	if n != 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	o = Fn10129(m, b+80, 214584, 4)
	a = m.M
	if o != 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	p = Fn10129(m, b+64, 429320, 10)
	a = m.M
	if p == 0 {
		goto i
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
a:
	m.G0 = b + 2240
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
h:
	if e == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	l = Fn10003(m, b+112)
	a = m.M
	if l == 0 {
		goto e
	}
	goto d
i:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	q = Fn10129(m, b+48, 429336, 8)
	a = m.M
	if q != 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	r = Fn10129(m, b+32, 429352, 7)
	a = m.M
	if r != 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	s = Fn10129(m, b+16, 429368, 8)
	a = m.M
	if s == 0 {
		goto j
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
j:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	t = Fn10129(m, b, 429384, 9)
	a = m.M
	if t != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn7044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, g, c, d, v, w, h, x, i, y, z, A int32
	var e, j, B, C, D, E, F, k, l, n, o, G, H, I, p, f int64
	var q, r, J, K, L int64
	var N, O, P float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = g + c
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = N
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B&4294967167 != 67 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4686716142151008256
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn10143(m, b+208, 3, b+128)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + w
	O = *(*float64)(unsafe.Add(a, uint32(h)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	o = int64(*(*uint8)(unsafe.Add(a, uint32(h)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn9878(m, b+112, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+112))
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = P
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	y = Fn10113(m, i+2613, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	z = Fn10113(m, i+2614, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	q = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(z)
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9183(m, b+112, b+32, b+16, b, 1769632442)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9072(m, b+176, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, g, r, s, t, u, c, d, h, i, v, w int32
	var x, y int32
	var e, j, z, A, B, C, D, E, F, G, H, I, k, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, l int64
	var n float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	n = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = n
	if j != 72 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(n))+12))
	if r == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn10157(m, b+224, b+96, 111680, 4349040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9870(m, b+192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+208, b+160, 111680, 6245016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn9870(m, b+192, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	c = Fn10049(m, u, 72)
	a = m.M
	d = f + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	h = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn10109(m, c, i, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn9301(m, b+192, b+h, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto g
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, f, x, g, y, h, i, z, A, B int32
	var j, C, D, d, c, k, E, F, l, G, H, I, J, K, L, N int64
	var O, P int64
	var Q, R, e, n, o, p, S, q, r, s float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn10157(m, b+176, b+112, 3152, 5538408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	g = f + x
	R = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = base.F64_gt(n, e) | base.F64_lt(n, e)
	if h != 0 {
		goto g
	}
	o = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if h == 0 {
		goto b
	}
d:
	m.G0 = b + 2256
	return
a:
	return
b:
	switch base.I32_wrap_i64(d) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10157(m, b+128, b, 293344, 5538480)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	q = float64(1)
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto k
	}
	r = float64(0)
l:
	if base.I32_wrap_i64(P) != 0 {
		goto m
	}
	s = r
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
f:
	if l != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
g:
	o = e
	goto h
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	i = Fn10003(m, b+48)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if i != 0 {
		goto p
	}
	p = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i != 0 {
		goto d
	}
	goto b
p:
	p = float64(0)
	goto q
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn8796(m, b+128, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn8760(m, b+128, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
k:
	r = q
	goto l
m:
	s = q
	goto n
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, f, c, g, w, x, d int32
	var y, z, A, B, C, D, E, F, G, H, h, i, I, J, j, K int64
	var L, N, O, P, Q, R, S int64
	var T, U, e, k, l float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn10157(m, b+176, b+144, 125312, 3745104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if A != 1 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B != 1 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(T, U) == 0 {
		goto e
	}
f:
	l = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2256
	return
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn10157(m, b+2240, b+96, 435944, 3745176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn9881(m, b+160, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = v + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+248))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = e
	k = *(*float64)(unsafe.Add(a, uint32(b)+160))
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if j != 1 {
		goto h
	}
	d = base.B2i32(c != 1) | base.F64_ne(k, e)
b:
	l = base.F64_convert_i32_u(d)
	goto g
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	r = Fn10149(m, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if uint32(r) < 2 {
		goto f
	}
	goto e
h:
	g = base.I32_wrap_i64(j)
	if g&-129 != 67 {
		goto i
	}
	if c&127 == 67 {
		K = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
		*(*int64)(unsafe.Add(a, uint32(b))) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+2248))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
		w = Fn10130(m, b+16, b)
		a = m.M
		d = base.B2i32(w == 0)
		goto b
	}
i:
	if g != c {
		d = 1
		goto b
	}
	if c == 4 {
		P = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+2240))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+2248))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
		x = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(x != 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(e))
	goto b
}
func Fn7843(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var s, a, t, u, v, j, c, w, k, x, y, g, z, h, A int32
	var d, l, n, o, B, C, D, e, p, E, F, G, H, I, q, f int64
	var J, K, L int64
	var N, O, P, Q, i, r float64
	s = m.G0
	a = s - 2400
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(t-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	v = 0
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	N = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = N
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	k = j + w
	O = *(*float64)(unsafe.Add(b, uint32(k)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	n = int64(*(*uint8)(unsafe.Add(b, uint32(k)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	P = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	Fn9876(m, a+272, a+160, a+144, a+128, a+112)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = Q
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9870(m, a+240, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	i = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto d
	}
	r = float64(0)
	h = base.F64_gt(i, r) | base.F64_lt(i, r)
c:
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_s(h)
	q = 2
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2400
		return
	}
a:
	return
d:
	if g&255 == 0 {
		h = v
		goto c
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	z = Fn10003(m, a+48)
	b = m.M
	h = z
	goto c
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4471584)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4471656)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, i, d, e, z, f, g, A, j, k, l, B, C int32
	var n, h, D, E, c int32
	var F, G, o, p float64
	var H, I, J, K, q, r, s, t, L, N, u, v, O, P, Q, R int64
	var S, T, U, V int64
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
		goto b
	}
c:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + A
	k = g & 65535
	l = k << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	G = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = G
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if v != 1 {
		goto i
	}
	c = base.B2i32(u == 1) & base.F64_eq(p, o)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2240
	return
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(F)
	goto f
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9162(m, b+160, b+112, 442024, 4004016)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto h
i:
	n = base.I32_wrap_i64(u)
	h = base.I32_wrap_i64(v)
	if h&-129 != 67 {
		goto j
	}
	if n&-129 == 67 {
		O = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
		D = Fn10130(m, b+16, b)
		a = m.M
		c = D
		goto a
	}
j:
	if h != n {
		c = 0
		goto a
	}
	if h == 4 {
		S = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
		E = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(E == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(o))
	goto a
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, f, x, g, y, h, i, z, A, B int32
	var j, C, D, d, c, k, E, F, l, G, H, I, J, K, L, N int64
	var O, P int64
	var Q, R, e, n, o, p, S, q, r, s float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn10157(m, b+176, b+112, 3152, 5534520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	g = f + x
	R = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = base.F64_gt(n, e) | base.F64_lt(n, e)
	if h != 0 {
		goto g
	}
	o = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if h == 0 {
		goto b
	}
d:
	m.G0 = b + 2256
	return
a:
	return
b:
	switch base.I32_wrap_i64(d) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10157(m, b+128, b, 293344, 5534592)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	q = float64(1)
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto k
	}
	r = float64(0)
l:
	if base.I32_wrap_i64(P) != 0 {
		goto m
	}
	s = r
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
f:
	if l != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
g:
	o = e
	goto h
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	i = Fn10003(m, b+48)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if i != 0 {
		goto p
	}
	p = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i != 0 {
		goto d
	}
	goto b
p:
	p = float64(0)
	goto q
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn8796(m, b+128, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn8760(m, b+128, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
k:
	r = q
	goto l
m:
	s = q
	goto n
}
func Fn7960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, j, c, d, C, e, h, D, k, l, n, E, F int32
	var o, f, G, g, i, H, p, q, r, I, J int32
	var K, L, s, N, O float64
	var P, Q, R, S, t, u, T, U, v, w, V, W, X, Y, x, y int64
	var Z, aa int64
	z = m.G0
	b = z - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	L = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = L
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9881(m, b+96, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+96))
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if v != 1 {
		goto k
	}
	if base.F64_ne(s, float64(47)) != 0 {
		goto b
	}
l:
	o = 0
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
o:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	O = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9881(m, l0, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
p:
	m.G0 = b + 2192
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(K)
	goto h
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9162(m, b+112, b+80, 278456, 3554592)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto p
k:
	if base.I32_wrap_i64(v) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == 47 {
		goto l
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(N)
	goto n
e:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9162(m, b+112, b+32, 305624, 3554664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, d, f, z, c, i, A, B, C int32
	var D, E, F, G, H int32
	var g, I, J, K, L, N, O, j, P, Q, R, S, T, U, V, W int64
	var k, l, n, o, X, h, Y, Z, aa, ab, ac, ad int64
	var p, ae, q, r, e float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	if w != 0 {
		p = float64(87904)
		goto i
	}
	x = Fn9382(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(x)
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
h:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 6 {
		goto j
	}
	if i != 33 {
		goto k
	}
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	Fn8721(m, c+32, c+16)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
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
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(ae))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 4)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn10157(m, b+176, b+88, 376, 4181640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = k + -1
	if 3 < uint64(l) {
		goto b
	}
	switch base.I32_wrap_i64(l) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	n = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(n) {
		goto n
	}
	o = n
o:
	h = o
g:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2256
	return
l:
	if j == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
b:
	h = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
m:
	if base.F64_ge(e, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	X = Fn9997(m, e)
	a = m.M
	h = X
	goto g
n:
	o = 9221120237041090560
	goto o
}
func Fn8136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, j, c, d, A, e, h, B, k, l, n, C int32
	var D, o, f, E, g, i, F, p, q, r, G, H, I int32
	var s, J, K, L, N, O, P, Q, R, S, t, u, T, U, V, W int64
	var v int64
	var X, Y, Z float64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
i:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + B
	l = h & 65535
	n = l << 3
	*(*int64)(unsafe.Add(a, uint32(k+n+h&65528)+8)) = 4607182418800017408
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))) = uint8(C)
j:
	o = 0
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Q
	Z = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = Z
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9870(m, b+2176, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2192
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(X)
	goto h
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9166(m, b+2176, b+80, 486832, b+64, 4347024, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(Y)
	goto l
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn9162(m, b+2176, b+48, 461784, 4347096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var o, a, p, q, f, d, r, s, t, g, h, u, v, w int32
	var x, y, i float64
	var j, z, k, A, e, B, C, D, E, l, F, G, H, c, n, I int64
	var J, K, L, N, O, P, Q, R int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	x = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+352, a+192, 509640, 4440624)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+320, a+176, 135208, 4440696)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	Fn9870(m, a+304, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = i
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn9212(m, a+288, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9894(m, a+288, a+80, a+64, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	goto d
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v float64
	var d, w, x, y, e, f, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	g = m.G0
	b = g - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	Fn10157(m, b+272, b+192, 376, 3636528)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	Fn8763(m, b+240, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	f = 4687682063116009472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn9218(m, b+256, b+160, b+144, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn10157(m, b+304, b+64, 97528, 3636600)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	q = Fn10129(m, b+48, 98296, 11)
	a = m.M
	if q == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn10157(m, b+208, b+32, 98312, 3636672)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	s = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if s == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+208, b+16, 98312, b, 3636744, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8669(m *base.Module, l0 float64) float64 {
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
func Fn8717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, I, l, c, J, g, K, n, o, L, h, N, p int32
	var q, r, O, i, s, j, t, P, Q int32
	var k, u, v, w, x, y, z, A float64
	var B, C, d, R, S, D, e, T, U, V, E, f, W, X, Y int64
	_, _, _ = J, L, O
	F = 0
	G = m.G0
	b = G - 224
	m.G0 = b
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	l = Fn10049(m, I, 195)
	a = m.M
	c = H + l
	*(*int32)(unsafe.Add(a, uint32(c))) = F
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
	J = Fn9089(m, b+128, b+112, b+96)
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
	L = Fn9089(m, b+80, b+64, b+48)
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
	O = Fn9089(m, b+r, b+16, b)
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
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f int32
	var g, h, c int64
	var i float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn8752(m, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if base.I32_wrap_i64(c) == 0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9435(m, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8858(m *base.Module, l0 float64) float64 {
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
func Fn8936(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a float64
	switch l1 {
	case 0:
		a = float64(536)
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3, 8, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 33, 36, 39, 46, 48, 49, 50, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 68, 69, 70, 71, 73, 74, 75, 76, 77, 78, 79, 80:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 30:
		goto o
	case 31:
		goto p
	case 32:
		goto q
	case 34:
		goto r
	case 35:
		goto s
	case 37:
		goto t
	case 38:
		goto u
	case 40:
		goto v
	case 41:
		goto w
	case 42:
		goto x
	case 43:
		goto y
	case 44:
		goto z
	case 45:
		goto A
	case 47:
		goto B
	case 51:
		goto C
	case 52:
		goto D
	case 53:
		goto E
	case 54:
		goto F
	case 55:
		goto G
	case 56:
		goto H
	case 67:
		goto I
	case 72:
		goto J
	case 81:
		goto K
	default:
	}
	if l1 == 195 {
		goto L
	}
d:
	a = float64(63176)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(b, uint32(l0))) = a
	return
L:
	a = float64(63160)
	goto a
K:
	a = float64(62968)
	goto a
J:
	a = float64(48112)
	goto a
I:
	a = float64(48216)
	goto a
H:
	a = float64(62848)
	goto a
G:
	a = float64(62816)
	goto a
F:
	a = float64(62784)
	goto a
E:
	a = float64(62752)
	goto a
D:
	a = float64(62712)
	goto a
C:
	a = float64(62680)
	goto a
B:
	a = float64(62640)
	goto a
A:
	a = float64(62608)
	goto a
z:
	a = float64(62592)
	goto a
y:
	a = float64(62568)
	goto a
x:
	a = float64(62552)
	goto a
w:
	a = float64(62528)
	goto a
v:
	a = float64(48168)
	goto a
u:
	a = float64(62472)
	goto a
t:
	a = float64(62448)
	goto a
s:
	a = float64(62416)
	goto a
r:
	a = float64(62392)
	goto a
q:
	a = float64(48320)
	goto a
p:
	a = float64(48272)
	goto a
o:
	a = float64(48288)
	goto a
n:
	a = float64(48384)
	goto a
m:
	a = float64(48368)
	goto a
l:
	a = float64(48256)
	goto a
k:
	a = float64(48264)
	goto a
j:
	a = float64(48232)
	goto a
i:
	a = float64(48240)
	goto a
h:
	a = float64(48096)
	goto a
g:
	a = float64(48152)
	goto a
f:
	a = float64(48336)
	goto a
e:
	a = float64(48352)
	goto a
c:
	a = float64(48184)
	goto a
b:
	a = float64(48200)
	goto a
}
func Fn9062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, Y, Z, k, A, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var B, C, ak, al, am, an, ao, ap int64
	var aq, b, l, D, ar, E, as, at, s, au, av, e, F, t, d, G int32
	var H, I, c, u, n, v, J, K, f, g, aw, L, N, ax, O, o int32
	var ay, p, q, P, h, Q, R, i, S, w, az, T, x, j, U, V int32
	var W, aA, aB, aC, aD int32
	var aE, aF, aG, aH, r, aI, X float64
	y = 0
	aq = m.G0
	b = aq - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(z)
	if l != 1 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
a:
	m.G0 = b + 144
	return
k:
	Fn10017(m, 42, 96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l&-2 == 4 {
		goto k
	}
	if l == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(aE)
	k = z & 4294967295
	ar = base.B2i32(k != 2)
	if ar&base.B2i32(k != 7) != 0 {
		goto l
	}
	if D == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
l:
	if k != 2 {
		goto m
	}
	if D == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
m:
	if l&-129 != 67 {
		goto n
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	E = base.I32_wrap_i64(k) & 255
	if E == 195 {
		goto o
	}
	if E != 67 {
		goto p
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9619(m, b+128, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
q:
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+128))
	L = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(aG))))
	if L != -1 {
		W = L
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	N = b + 16
	ax = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(N)))
	o = O + base.I32_trunc_sat_f64_u(aH)
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(O+(ay-p)+-4)))
	if ax <= q {
		goto s
	}
	j = -1
d:
	U = 0
	if U < j {
		goto t
	}
	V = U
u:
	W = V
r:
	if W != 0 {
		goto v
	}
	X = float64(0)
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	goto a
n:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9293(m, b+112, b+96, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB != 1 {
		goto x
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto a
o:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	s = b + 48
	au = 0
	av = m.G0
	e = av - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(s)))
	t = base.I32_trunc_sat_f64_u(aF)
	d = *(*int32)(unsafe.Add(a, uint32(F+t)))
	if d < 1 {
		f = au
		g = d
		goto c
	}
	G = 2147483647
	if uint32(t) < uint32(G) {
		goto y
	}
	H = G
z:
	I = H + F
	c = 0
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(I+4+c))))
	if uint32(u+-9) < 5 {
		goto e
	}
	if u == 32 {
		goto e
	}
	if u == 160 {
		goto e
	}
	if d <= c {
		f = c
		g = d
		goto c
	}
	n = d
B:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I+3+n))))
	if uint32(v+-9) < 5 {
		goto h
	}
	if v == 160 {
		goto h
	}
	if v != 32 {
		f = c
		g = n
		goto c
	}
h:
	J = n + -1
	if c < J {
		n = J
		goto B
	}
	f = c
	g = c
c:
	ae = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	Fn9529(m, b+128, e, f, g)
	a = m.M
	m.G0 = e + 16
	goto q
p:
	Fn10017(m, 42, 144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
y:
	H = t
	goto z
C:
	f = d
	g = d
	goto c
e:
	K = c + 1
	if d != K {
		c = K
		goto A
	}
	goto C
s:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < P {
		x = P
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if 83 <= h {
		goto D
	}
	i = 1
g:
	S = -1
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S < w {
		goto E
	}
	if q < p {
		x = S
		goto f
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(i)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto i
	}
	j = base.I32_trunc_sat_f64_s(r)
	goto d
f:
	j = x
	goto d
D:
	if !(85 <= uint32(h)) {
		i = 2
		goto g
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto g
	}
	if h == 90 {
		goto F
	}
	Q = 8
G:
	if h == 89 {
		goto H
	}
	R = Q
I:
	i = R
	goto g
F:
	Q = 4
	goto G
H:
	R = 2
	goto I
E:
	if q < w*i+p {
		goto J
	}
	T = w
K:
	x = T
	goto f
i:
	az = Fn10005(m, r)
	a = m.M
	j = az
	goto d
J:
	T = -1
	goto K
t:
	V = j
	goto u
v:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aI = Fn10140(m, b, 1)
	a = m.M
	X = aI
	goto w
x:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9062(m, l0, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9171(m *base.Module, l0 int32) {
	a := m.M
	var k, D, b, d, l, E, F, n, o, G, p, q, H, e, f, r int32
	var I, J, K, L, s, t, N, O, u, v, P, w, x, Q, g, R int32
	var S, T, U, V, i, W, X, y, Y, Z int32
	var z, aa, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, al, c, A int64
	var B, h, am, an, ao, ap, C int64
	var aq, ar, as float64
	_, _, _, _ = E, J, N, T
	k = 0
	z = 0
	D = m.G0
	b = D - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[46])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[44])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = H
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
	aa = *(*int64)(unsafe.Add(a, _consts[48]))
	ab = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[48])) = ab
	Fn10002(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[48])) = aa
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[46])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[44])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	aq = *(*float64)(unsafe.Add(a, _consts[49]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aq))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn8737(m, b+144, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	if j != 6 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = d + base.I32_trunc_sat_f64_u(ar)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+34)))
	if W&255 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if X&255 != 2 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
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
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn9876(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	as = *(*float64)(unsafe.Add(a, _consts[49]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if Z != 0 {
		goto k
	}
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn9562(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ae = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn8734(m, b+112, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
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
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, d, O, P, Q, aF, R, e, S, T, aG, f, h int32
	var aH, aI, aJ, y, aK, U, z, n, aL, aM, V, aN, aO, aP, aQ, W int32
	var X, A, o, aR, aS, aT, Y, aU, g, i, aV, aW, aX, B, aY, Z int32
	var C, p, aZ, a0, aa, a1, a2, a3, a4, j, ab, D, E, ac, ad, ae int32
	var af, ag, q, ah, a5, ai, r, a6, s, t, aj, k, ak, al, l, F int32
	var a7, G, H, a8, am, u, an, ao, ap, aq, ar, I, J, as, a9, ba int32
	var at, au int32
	var av, bb, bc, bd, be, bf, bg, aw, bh, bi, ax, bj, bk, bl, bm, ay int64
	var bn, bo, K, az, bp, bq, br int64
	var bs, aA, L, aB, N, v, bt, w, c, x float64
	_, _, _, _, _, _ = aI, aN, aQ, aW, a1, a4
	aC = m.G0
	b = aC - 64
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD != 0 {
		goto o
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l3))) = av
o:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn9439(m, b+48, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(bs)
	P = *(*int32)(unsafe.Add(a, uint32(d+O)))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	Q = Fn9197(m, b+16, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aw == 195 {
		aB = aA
		az = aw
		goto f
	}
	R = d + base.I32_trunc_sat_f64_u(aA)
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = e + 6
	if uint32(S) < 8193 {
		goto p
	}
	T = 195
	aG = m.G0
	f = aG - 32
	m.G0 = f
	h = S
g:
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	if aH != 0 {
		goto q
	}
	Fn10023(m)
	a = m.M
	goto g
e:
	return
f:
	q = base.I32_trunc_sat_f64_u(aB)
	N = float64(0)
	if base.I32_wrap_i64(az) != 0 {
		goto r
	}
	if q == 0 {
		x = N
		goto b
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d+q)))
	if ah != -1 {
		u = ah
		goto s
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	v = float64(0)
	a5 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(b)))
	r = ai + base.I32_trunc_sat_f64_u(bt)
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ai+(a6-s)+-4)))
	if t < a5 {
		c = v
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < aj {
		H = aj
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = base.I32_wrap_i64(br)
	if 83 <= k {
		goto t
	}
	l = 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < F {
		goto u
	}
	if t < s {
		c = v
		goto a
	}
	w = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(l)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto i
	}
	G = base.I32_trunc_sat_f64_s(w)
v:
	if G < 0 {
		c = v
		goto a
	}
	H = G
h:
	c = base.F64_convert_i32_u(H)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	am = base.I32_trunc_sat_f64_s(c)
w:
	u = am
s:
	if P-Q < u {
		x = N
		goto b
	}
	if u < 1 {
		goto x
	}
	an = Q + O
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto y
	}
	ap = ao
z:
	aq = 2147483647
	if uint32(q) < uint32(aq) {
		goto A
	}
	ar = aq
B:
	I = ar + d + 4
	J = ap + d + 4
	as = u
C:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a9 != ba {
		x = N
		goto b
	}
	at = 1
	au = as + -1
	if au != 0 {
		I = I + at
		J = J + at
		as = au
		goto C
	}
x:
	x = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 64
	return
d:
	if e < 1 {
		goto k
	}
	ab = 4
	D = j + d + ab
	E = R + ab
	ac = e
D:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(ad) <= 255 {
		goto E
	}
	L = float64(0)
	K = 0
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l2))) = L
	aB = L
	az = K
	goto f
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[54]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[55]))))
	A = W * 12
	o = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	if uint32(aR) <= uint32(o) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56]))) = o + X
	aS = *(*int32)(unsafe.Add(a, _consts[58]))
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(o)>>4)))) = uint8(aT)
	j = o
	goto d
H:
	j = V
	goto d
I:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bk = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bk) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
	aQ = Fn9991(m, aP, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = f + 32
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = n + U
	aM = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(n)>>4)))) = uint8(T)
	V = n
	goto l
q:
	aI = 0
	bh = *(*int64)(unsafe.Add(a, _consts[62]))
	bi = *(*int64)(unsafe.Add(a, _consts[63]))
	ax = bh + bi
	bj = Fn10050(m)
	a = m.M
	if ax < bj {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, ax)
	a = m.M
K:
	if !(uint32(h) < 8193) {
		aJ = Fn10052(m, h, T)
		a = m.M
		V = aJ
		goto l
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[54]))))
	aK = Fn10048(m, y)
	a = m.M
	if aK == 0 {
		goto I
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[55]))))
	z = y * 12
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	if uint32(aL) <= uint32(n) {
		h = U
		goto g
	}
	goto J
G:
	Y = 195
	aU = m.G0
	g = aU - 32
	m.G0 = g
	i = X
m:
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	if aV != 0 {
		goto L
	}
	Fn10023(m)
	a = m.M
	goto m
M:
	j = aa
	goto d
N:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	bo = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bo) >> 20)
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	a4 = Fn9991(m, a3, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56]))) = p + Z
	a0 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(p)>>4)))) = uint8(Y)
	aa = p
	goto n
L:
	aW = 0
	bl = *(*int64)(unsafe.Add(a, _consts[62]))
	bm = *(*int64)(unsafe.Add(a, _consts[63]))
	ay = bl + bm
	bn = Fn10050(m)
	a = m.M
	if ay < bn {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, ay)
	a = m.M
P:
	if !(uint32(i) < 8193) {
		aX = Fn10052(m, i, Y)
		a = m.M
		aa = aX
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[54]))))
	aY = Fn10048(m, B)
	a = m.M
	if aY == 0 {
		goto N
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[55]))))
	C = B * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	if uint32(aZ) <= uint32(p) {
		i = Z
		goto m
	}
	goto O
k:
	af = 0
	if af < e {
		goto Q
	}
	ag = af
R:
	*(*int32)(unsafe.Add(a, uint32(d+j))) = ag
	L = base.F64_convert_i32_u(j)
	K = 195
	goto F
E:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ad)
	ae = ac + -1
	if ae != 0 {
		D = D + 1
		E = E + 2
		ac = ae
		goto D
	}
	goto k
Q:
	ag = e
	goto R
t:
	if !(85 <= uint32(k)) {
		l = 2
		goto c
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto c
	}
	if k == 90 {
		goto S
	}
	ak = 8
T:
	if k == 89 {
		goto U
	}
	al = ak
V:
	l = al
	goto c
S:
	ak = 4
	goto T
U:
	al = 2
	goto V
i:
	a7 = Fn10005(m, w)
	a = m.M
	G = a7
	goto v
u:
	if F*l+s <= t {
		H = F
		goto h
	}
	c = v
	goto a
j:
	a8 = Fn10005(m, c)
	a = m.M
	am = a8
	goto w
y:
	ap = an
	goto z
A:
	ar = q
	goto B
}
func Fn9281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, p, O, i, c, q, j, P, k, Q, e, r, f, s, R int32
	var t, u, l, g, S, T, U, h, V, n, v, W, X, Y, Z, w int32
	var x, aa, y, z, ab, ac, ad, A, ae, af, ag, ah, B, C, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, d, D, at, au, E, av, o int64
	var F, G, aw, ax, H, ay, az, aA, I, J, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK int64
	var K, aL, aM, L float64
	N = m.G0
	b = N - 256
	m.G0 = b
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak&4294967167 != 67 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn10126(m, b+240, b+16, b)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
c:
	m.G0 = b + 256
	return
d:
	Fn10017(m, 42, 72952)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(d) != 58 {
		L = K
		o = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	p = b + 240
	O = m.G0
	i = O - 16
	m.G0 = i
	aL = *(*float64)(unsafe.Add(a, uint32(b+160)))
	c = base.I32_trunc_sat_f64_u(aL)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	j = q + c
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(q+P)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	e = 195
i:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r << (uint(k) % 32)
	s = int32(int64(f) + int64(int32(4)))
	if uint32(s) < 8193 {
		goto j
	}
	R = Fn10019(m, s, e)
	a = m.M
	h = R
e:
	V = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	v = n + h
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	if f == V {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(n+c)+4))
	base.MemoryCopy(m, v+4, n+W+12, f)
k:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c)+8)) = h
	if c == X {
		goto a
	}
	Z = 0
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if w == Z {
		goto a
	}
	x = int32(uint32(c) >> 4)
	if uint32(c) < uint32(w) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[65]))
	y = int32(uint32(c) >> 5)
	z = aa + y&134217472 + y&224
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	au = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(x))%64))&(au^-1) == 0 {
		goto m
	}
l:
	ab = *(*int32)(unsafe.Add(a, _consts[64]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
m:
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ad+x))))
	if A == 58 {
		goto a
	}
	if A == 246 {
		goto a
	}
	Fn10053(m, c, 58)
	a = m.M
a:
	if k != 0 {
		goto n
	}
	E = 195
o:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = E
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+c)+8))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(af)
	m.G0 = i + 16
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+240))
	L = aM
	o = av
g:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	G = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9293(m, b+240, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	I = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn9293(m, b+192, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if B == 5 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C == 5 {
		goto d
	}
	if B == 4 {
		goto p
	}
	if C != 4 {
		goto q
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn9070(m, l0, 0, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
h:
	e = 67
	goto i
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(f)+int64(int32(11))))>>3))+uint32(_consts[54]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[55]))))
	l = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	if !(uint32(S) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))) = g + u
		T = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(g)>>4)))) = uint8(e)
		h = g
		goto e
	}
	U = Fn10019(m, u, e)
	a = m.M
	h = U
	goto e
n:
	E = 67
	goto o
b:
	return
q:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn10147(m, l0, b+80, b+64)
	a = m.M
	goto c
}
func Fn9387(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[66]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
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
	*(*int32)(unsafe.Add(b, _consts[66])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678841989628690432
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
	E = *(*int32)(unsafe.Add(b, _consts[68]))
	if E != 0 {
		goto e
	}
	F = Fn9386(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680778229605203968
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
	I = *(*int32)(unsafe.Add(b, _consts[66]))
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
func Fn9388(m *base.Module) int32 {
	b := m.M
	var r, a, s, t, u, v, w, x, y, z, A, B, C int32
	var c, d, e, f, g, h, i, D, E, j, k, l, n, F, G, o int64
	var H, I, J, K, L, p, q, N, O int64
	_ = A
	r = m.G0
	a = r - 352
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	s = *(*int32)(unsafe.Add(b, _consts[69]))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[69])) = 1
	d = 4680778779361017856
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	Fn9295(m, a+336, a+176)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	g = 4679424730791411712
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	D = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	Fn9136(m, a+272, a+160, a+144, a+128, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 4679494000023961600
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	l = 4681301597140025344
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	Fn9136(m, a+272, a+112, a+96, a+80, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4645322278144311296
	w = Fn9389(m)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(w)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	H = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	Fn9136(m, a+272, a+64, a+48, a+32, 0)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[70]))
	if z != 0 {
		goto c
	}
	A = Fn9384(m)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	q = 4680777679849390080
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = q
	N = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	Fn9306(m, a+272, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = a + 352
	return 87928
a:
	return 0
}
func Fn9389(m *base.Module) int32 {
	b := m.M
	var w, a, e, x, y, z, c, d, f, g, h, A, B, C, D, E int32
	var F, G, H, I, J, i int32
	var j, k, l, n, o, K, p, q, r, s, L, N, t, O, P, Q int64
	var u, v, R, S, T, U int64
	_ = G
	w = m.G0
	a = w - 320
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[71]))
	if e != 0 {
		i = e
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	c = Fn10049(m, z, 7)
	b = m.M
	d = y + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[71])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	j = 4679423631279783936
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 4681302146895839232
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 4679424730791411712
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	Fn9338(m, a+256, a+112, a+96, a+80, 0)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9385(m)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(C)
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Q
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	F = *(*int32)(unsafe.Add(b, _consts[69]))
	if F != 0 {
		goto e
	}
	G = Fn9388(m)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	v = 4680778779361017856
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = v
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[71]))
	i = J
b:
	m.G0 = a + 320
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ai, aj, G, ak, al, am, an, H, ao, ap, c, I, J, aq, ar int64
	var as, at, au, K, L int64
	var av, b, q, j, d, N, O, P, aw, e, h, ax, ay, az, r, aA int32
	var Q, s, k, aB, aC, R, aD, aE, aF, aG, S, T, t, l, aH, aI int32
	var aJ, U, aK, f, i, aL, aM, aN, u, aO, V, v, n, aP, aQ, W int32
	var aR, aS, aT, aU, o, w, x, X, p, y, z, aV, aW, aX, Y, aY int32
	var Z, A, aa, ab, ac, B, ad, C, aZ, ae int32
	var a0, af, g, ag, D, ah, E float64
	_, _, _, _, _, _ = ay, aD, aG, aM, aR, aU
	F = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = q + base.I32_trunc_sat_f64_u(a0)
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	N = d << 1
	O = N + 6
	if uint32(O) < 8193 {
		goto i
	}
	P = 67
	aw = m.G0
	e = aw - 32
	m.G0 = e
	h = O
d:
	ax = *(*int32)(unsafe.Add(a, _consts[53]))
	if ax != 0 {
		goto j
	}
	Fn10023(m)
	a = m.M
	goto d
a:
	w = 0
	x = q + o
	if w < d {
		goto k
	}
	X = w
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if d < 1 {
		goto e
	}
	p = w
	y = q
	z = x + 4
	af = float64(1)
m:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aV) <= uint32(p) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aW) <= uint32(p) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(y+aX)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	if base.I32_wrap_i64(J) != 1 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
p:
	g = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(A)
	if A&65280 != 0 {
		goto s
	}
	E = af
t:
	aa = p + 1
	if d != aa {
		p = aa
		y = y + 8
		z = z + 2
		af = E
		goto m
	}
	ab = base.F64_eq(E, float64(0))
	if ab == 0 {
		goto u
	}
	if ab != 0 {
		goto v
	}
	K = 195
w:
	L = K
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = b + 48
	return
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+13)>>3))+uint32(_consts[54]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[55]))))
	t = S * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	if uint32(aH) <= uint32(l) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56]))) = l + T
	aI = *(*int32)(unsafe.Add(a, _consts[58]))
	aJ = 67
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l)>>4)))) = uint8(aJ)
	o = l
	goto a
z:
	o = R
	goto a
A:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	al = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(al) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[61]))
	aG = Fn9991(m, aF, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))) = k + Q
	aC = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(P)
	R = k
	goto f
j:
	ay = 0
	ai = *(*int64)(unsafe.Add(a, _consts[62]))
	aj = *(*int64)(unsafe.Add(a, _consts[63]))
	G = ai + aj
	ak = Fn10050(m)
	a = m.M
	if G < ak {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, G)
	a = m.M
C:
	if !(uint32(h) < 8193) {
		az = Fn10052(m, h, P)
		a = m.M
		R = az
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[54]))))
	aA = Fn10048(m, r)
	a = m.M
	if aA == 0 {
		goto A
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[55]))))
	s = r * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if uint32(aB) <= uint32(k) {
		h = Q
		goto d
	}
	goto B
y:
	U = 67
	aK = m.G0
	f = aK - 32
	m.G0 = f
	i = T
g:
	aL = *(*int32)(unsafe.Add(a, _consts[53]))
	if aL != 0 {
		goto D
	}
	Fn10023(m)
	a = m.M
	goto g
E:
	o = W
	goto a
F:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	ap = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(ap) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	aU = Fn9991(m, aT, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56]))) = n + V
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(n)>>4)))) = uint8(U)
	W = n
	goto h
D:
	aM = 0
	am = *(*int64)(unsafe.Add(a, _consts[62]))
	an = *(*int64)(unsafe.Add(a, _consts[63]))
	H = am + an
	ao = Fn10050(m)
	a = m.M
	if H < ao {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, H)
	a = m.M
H:
	if !(uint32(i) < 8193) {
		aN = Fn10052(m, i, U)
		a = m.M
		W = aN
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[54]))))
	aO = Fn10048(m, u)
	a = m.M
	if aO == 0 {
		goto F
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[55]))))
	v = u * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	if uint32(aP) <= uint32(n) {
		i = V
		goto g
	}
	goto G
k:
	X = d
	goto l
e:
	L = 195
	goto x
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	goto c
n:
	if c&4398046511104 != 0 {
		Y = b + 16
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
o:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9062(m, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto p
	}
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Z = 0
		goto I
	}
	ag = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ag)), g)
	if base.F64_lt(D, float64(0)) != 0 {
		goto J
	}
	ah = D
K:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
I:
	A = Z
	goto r
J:
	ah = base.F64_add(D, ag)
	goto K
s:
	E = float64(0)
	goto t
u:
	ac = x + 4
	B = ac
	ad = d
	C = ac
L:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aZ)
	ae = ad + -1
	if ae != 0 {
		B = B + 2
		ad = ae
		C = C + 1
		goto L
	}
	goto e
v:
	K = 67
	goto w
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, w, Y, Z, aa, ab, ac, x, y, z, A, B, k, C int32
	var D, q, E, F, G, ad, f, H, ae, I, J, r, l, af, ag, ah int32
	var ai, n, K, L, N, O, P int32
	var aj, ak, al, g, s, Q, R, i, am, an, h, t, S, T, j, o float64
	var U, u, p, V, v, c, d, e, ao float64
	var ap, aq, ar, as, at, au int64
	W = m.G0
	b = W - 64
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aj))))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(w)
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 1 {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = ak
i:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) != 1 {
		i = s
		goto a
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	i = g
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab != 1 {
		goto k
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = am
l:
	t = float64(0)
	if base.F64_gt(h, t)|base.F64_lt(h, t) != 1 {
		j = t
		goto b
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	j = h
b:
	o = base.F64_convert_i32_s(w)
	U = float64(0)
	if base.F64_lt(i, U) != 0 {
		goto n
	}
	u = i
o:
	if base.F64_gt(u, o) != 0 {
		goto p
	}
	p = u
q:
	V = float64(0)
	if base.F64_lt(j, V) != 0 {
		goto r
	}
	v = j
s:
	if base.F64_gt(v, o) != 0 {
		goto t
	}
	c = v
u:
	if base.F64_gt(p, c) != 0 {
		goto v
	}
	d = c
	e = p
w:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	k = base.I32_trunc_sat_f64_s(e)
x:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_s(d)
y:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	F = base.I32_trunc_sat_f64_u(ao)
	G = E + F
	if k != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == ad {
		P = F
		goto A
	}
z:
	f = q - k
	H = f + 6
	if uint32(H) < 8193 {
		goto B
	}
	ae = Fn10019(m, H, 195)
	a = m.M
	n = ae
e:
	K = E + n
	if f == 0 {
		goto C
	}
	L = 4
	base.MemoryCopy(m, K+L, G+k+L, f)
C:
	N = 0
	if N < f {
		goto D
	}
	O = N
E:
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	P = n
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	m.G0 = b + 64
	return
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn9062(m, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		al = *(*float64)(unsafe.Add(a, uint32(b)+48))
		g = al
		goto i
	}
F:
	return
j:
	Q = float64(0)
	R = base.F64_trunc(g)
	if base.F64_eq(R, Q) != 0 {
		i = Q
		goto a
	}
	i = R
	goto a
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9062(m, b+48, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto F
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+48))
	h = an
	goto l
m:
	S = float64(0)
	T = base.F64_trunc(h)
	if base.F64_eq(T, S) != 0 {
		j = S
		goto b
	}
	j = T
	goto b
v:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	z = base.I32_trunc_sat_f64_s(c)
G:
	d = p
	e = base.F64_convert_i32_s(z)
	goto w
n:
	u = U
	goto o
p:
	p = o
	goto q
r:
	v = V
	goto s
t:
	c = o
	goto u
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto H
	}
	x = 2147483647
I:
	if base.F64_ne(c, c) != 0 {
		goto J
	}
	y = x
K:
	z = y
	goto G
H:
	x = -2147483648
	goto I
J:
	y = 0
	goto K
c:
	if base.F64_lt(e, float64(0)) != 0 {
		goto L
	}
	A = 2147483647
M:
	if base.F64_ne(e, e) != 0 {
		goto N
	}
	B = A
O:
	k = B
	goto x
L:
	A = -2147483648
	goto M
N:
	B = 0
	goto O
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto P
	}
	C = 2147483647
Q:
	if base.F64_ne(d, d) != 0 {
		goto R
	}
	D = C
S:
	q = D
	goto y
P:
	C = -2147483648
	goto Q
R:
	D = 0
	goto S
B:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[54]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[55]))))
	r = I * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	if !(uint32(af) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56]))) = l + J
		ag = *(*int32)(unsafe.Add(a, _consts[58]))
		ah = 195
		*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(l)>>4)))) = uint8(ah)
		n = l
		goto e
	}
	ai = Fn10019(m, J, 195)
	a = m.M
	n = ai
	goto e
D:
	O = f
	goto E
}
func Fn9667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u int32
	var c, e, v, w, x, y, z, d, A, B, C, D, E, F, G, H int64
	var f, I, J, K, L, N, g, h, O, P, Q, R int64
	var S, i, j, T float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4638707616191610880
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != e {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(S, float64(128)) != 0 {
		goto d
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	Fn9777(m, b+176, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(f+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
f:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(T, float64(131072))
b:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
k:
	m.G0 = b + 2288
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	A = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9878(m, l0, b+16, b)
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
	y = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	o = Fn10149(m, b+144, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	goto b
i:
	if f == 0 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	t = Fn10003(m, b+96)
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
	Fn9558(m, b+208, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, e, h, t, u, v, w, x, y, z, A, B int32
	var d, C, D, i, j, E, F, G, H, I, J, K, L, N, O, k int64
	var P, Q int64
	var R, c, l, n, f, o, g float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = s + base.I32_trunc_sat_f64_u(R)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
h:
	if h != 72 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.F64_convert_i32_u(t)
j:
	if base.F64_lt(c, n) != 0 {
		goto d
	}
k:
	g = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2224
	return
a:
	return
l:
	g = float64(0)
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = c
	if h != 195 {
		goto b
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(c, base.F64_convert_i32_s(x)) == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(y)
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn9680(m, b+2208, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(k+-1) {
		goto n
	}
	f = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_gt(o, f)|base.F64_lt(o, f) != 1 {
		g = f
		goto e
	}
f:
	c = base.F64_add(c, float64(1))
	goto h
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	v = Fn10149(m, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto k
	}
	goto d
i:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9872(m, b+2208, b+96)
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
		goto o
	}
	n = l
	goto j
b:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9869(m, b+112, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
g:
	goto l
n:
	if k == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	B = Fn10003(m, b)
	a = m.M
	if B == 0 {
		goto g
	}
	goto f
	goto f
}
func Fn9687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, e, h, t, u, v, w, x, y, z, A, B int32
	var d, C, D, i, j, E, F, G, H, I, J, K, L, N, O, k int64
	var P, Q int64
	var R, c, l, n, f, o, g float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = s + base.I32_trunc_sat_f64_u(R)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
h:
	if h != 72 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.F64_convert_i32_u(t)
j:
	if base.F64_lt(c, n) != 0 {
		goto d
	}
k:
	g = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2224
	return
a:
	return
l:
	g = float64(0)
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = c
	if h != 195 {
		goto b
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(c, base.F64_convert_i32_s(x)) == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(y)
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn9681(m, b+2208, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(k+-1) {
		goto n
	}
	f = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_gt(o, f)|base.F64_lt(o, f) != 1 {
		g = f
		goto e
	}
f:
	c = base.F64_add(c, float64(1))
	goto h
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	v = Fn10149(m, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto k
	}
	goto d
i:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9872(m, b+2208, b+96)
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
		goto o
	}
	n = l
	goto j
b:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9869(m, b+112, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
g:
	goto l
n:
	if k == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	B = Fn10003(m, b)
	a = m.M
	if B == 0 {
		goto g
	}
	goto f
	goto f
}
func Fn9713(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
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
	A = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	Fn9677(m, a+224, a+144, a+128)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	Fn10157(m, a+208, a+112, 1140976, 6343656)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	Fn9691(m, a+240, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn10157(m, a+224, a+80, 1110528, 6343728)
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
	s = *(*int32)(unsafe.Add(b, _consts[0]))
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
	Fn9872(m, a+176, a+64)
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
	Fn10157(m, a+192, a+32, 1110528, 6343800)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	f = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	R = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	Fn9799(m, l0, a+16, a)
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
	v = Fn10003(m, a+48)
	b = m.M
	if v == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, f, n, o, p, q, r, s, t int32
	var c, u, v, g, w, x, y, z, A, B, C, D, d, E, F, G int64
	var H, I, J, K, L, e, N, O, P, Q int64
	var h, i float64
	j = m.G0
	b = j - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 31 {
		goto f
	}
	if f != 12 {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn8778(m, b+224, b+144)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(g+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	Fn8757(m, b+272, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
e:
	m.G0 = b + 2336
	return
a:
	return
g:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn10157(m, b+240, b+32, 3120, 6361088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	Fn8808(m, l0, b+176, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+256, b+112, 3120, 6355040)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9881(m, b+272, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
h:
	if g == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	n = Fn10003(m, b+128)
	a = m.M
	if n == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9943(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, h, i, q, r, c, d, s, j, t, u, e, f int32
	var v, w, x int32
	var g, y, z, k, A, B, C, D, E, F, G, l, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U int64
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
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto d
	}
	if h != 67 {
		goto e
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	c = Fn10049(m, r, 72)
	a = m.M
	d = q + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10109(m, c, i, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn9754(m, l0, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 2288
	return
a:
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	Fn10157(m, b+224, b+48, 1236976, 6362816)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	e = Fn10049(m, u, 72)
	a = m.M
	f = t + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10109(m, e, j, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(e)
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9814(m, l0, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10138(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bn, b, bo, v, bp, ak, bq, L, br, bs, bt, al, bu, am, bv, an int32
	var bw, N, bx, O, ao, by, bz, w, P, bA, x, Q, ap, aq, ar, bB int32
	var as, y, at, R, bC, au, z, av, A, S, aw, ax, ay, B, az, aA int32
	var aB, aC, T, C, D, aD, aE, U, aF, aG, E, bD, V, bE, W, n int32
	var aH, bF, aI, aJ, X, F, bG, bH, bI, bJ, o, bK, bL int32
	var bM, p, Y, aK, aL, aM, q, Z, aN, aO, aP, aQ, r, aa, j, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ab, ac, ad, ae, a2, a3 int64
	var af, ag, G, ah, a4, ai, a5 int64
	var e, s, a6, g, a7, a8, H, h, I, i, a9, ba, c, bb, bc, bd float64
	var J, t, be, bf, bg, K, k, d, u, bh, aj, bi, bj, f, bk, bl float64
	var l, bm float64
	bn = m.G0
	b = bn - 2208
	m.G0 = b
	if l2 == 10 {
		goto r
	}
	if base.I64_reinterpret_f64(l1)&9223372036854775807 <= 9218868437227405311 {
		goto s
	}
r:
	bo = m.G0
	v = bo - 32
	m.G0 = v
	if base.F64_eq(l1, l1) != 0 {
		goto t
	}
	bp = 0
	ak = Fn10049(m, bp, 195)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ak)
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	L = ak + bq
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	br = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(L)+6)) = uint8(bs)
b:
	m.G0 = v + 32
u:
	m.G0 = b + 2208
	return
s:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto v
	}
	e = l1
w:
	s = base.F64_floor(e)
	a6 = base.F64_sub(e, s)
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(e, e)&base.F64_eq(g, g) != 0 {
		goto x
	}
	H = base.F64_add(e, g)
c:
	h = base.F64_mul(base.F64_sub(H, e), float64(0.5))
	I = float64(0)
	i = float64(1)
	if base.F64_eq(I, I)&base.F64_eq(i, i) != 0 {
		goto y
	}
	c = base.F64_add(I, i)
d:
	if base.F64_ne(h, h) != 0 {
		bd = c
		goto g
	}
	if base.F64_eq(c, c) != 0 {
		goto z
	}
	J = h
h:
	if base.F64_ge(a6, J) != 0 {
		goto A
	}
	d = base.F64_convert_i32_s(l2)
	u = s
	y = 1100
e:
	bh = base.F64_div(u, d)
	if base.F64_ge(bh, float64(9.007199254740992e+15)) == 0 {
		bj = u
		au = 1100
		goto B
	}
	aj = bh
	at = 1100
C:
	R = at + -1
	bC = 48
	*(*uint8)(unsafe.Add(a, uint32(R+b))) = uint8(bC)
	bi = base.F64_div(aj, d)
	if base.F64_ge(bi, float64(9.007199254740992e+15)) != 0 {
		aj = bi
		at = R
		goto C
	}
	bj = aj
	au = R
B:
	f = bj
	z = au + -1
D:
	r = base.I64_reinterpret_f64(d)
	aa = r << 1
	if aa == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	j = base.I64_reinterpret_f64(f)
	av = 2047
	A = base.I32_wrap_i64(int64(uint64(j)>>52)) & av
	if A != av {
		goto E
	}
i:
	bk = base.F64_mul(f, d)
	l = base.F64_div(bk, bk)
a:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(l))+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(bD)
	V = z + -1
	bm = base.F64_div(base.F64_sub(f, l), d)
	if base.F64_gt(bm, float64(0)) != 0 {
		f = bm
		z = V
		goto D
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto F
	}
	W = z + 0
G:
	n = y - W
	aH = n + 4
	if uint32(aH) < 8193 {
		goto H
	}
	bF = Fn10019(m, aH, 195)
	a = m.M
	o = bF
j:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bK+o))) = n
	if n == 0 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bL+o+4, b+W, n)
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto u
t:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		bt = 0
		al = Fn10049(m, bt, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(al)
		bu = *(*int32)(unsafe.Add(a, _consts[0]))
		am = al + bu
		*(*int64)(unsafe.Add(a, uint32(am)+4)) = 8751735898823355977
		*(*int32)(unsafe.Add(a, uint32(am))) = 8
		goto b
	}
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) == 0 {
		bv = 0
		an = Fn10049(m, bv, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(an)
		bw = *(*int32)(unsafe.Add(a, _consts[0]))
		N = an + bw
		*(*int32)(unsafe.Add(a, uint32(N))) = 9
		bM = *(*int64)(unsafe.Add(a, _consts[80]))
		*(*int64)(unsafe.Add(a, uint32(N)+4)) = bM
		bx = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
		*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(bx)
		goto b
	}
	O = Fn10135(m, v, l1)
	a = m.M
	ao = Fn10121(m, O)
	a = m.M
	if O == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, by+ao+4, v, O)
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ao)
	goto b
A:
	bz = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1100)) = uint8(bz)
	t = base.F64_convert_i32_s(l2)
	be = a6
	bf = J
	w = 1101
K:
	bg = base.F64_mul(be, t)
	P = base.I32_trunc_sat_f64_s(bg)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(bA)
	K = base.F64_mul(bf, t)
	k = base.F64_sub(bg, base.F64_convert_i32_s(P))
	if base.F64_gt(k, float64(0.5)) != 0 {
		goto L
	}
	if P&1 == 0 {
		goto f
	}
	if base.F64_ne(k, float64(0.5)) != 0 {
		goto f
	}
	if base.F64_gt(base.F64_add(K, k), float64(1)) != 0 {
		goto k
	}
f:
	as = w + 1
	if base.F64_ge(k, K) != 0 {
		be = k
		bf = K
		w = as
		goto K
	}
	d = t
	u = s
	y = as
	goto e
v:
	e = base.F64_neg(l1)
	goto w
x:
	p = base.I64_reinterpret_f64(e)
	Y = base.I64_reinterpret_f64(g)
	if p == Y {
		a8 = g
		goto l
	}
	aK = 9223372036854775807
	aL = Y & aK
	aM = p & aK
	if aM != 0 {
		goto M
	}
	if aL == 0 {
		goto N
	}
	a7 = base.F64_copysign(float64(5e-324), g)
O:
	H = a7
	goto c
l:
	H = a8
	goto c
M:
	if uint64(aL) < uint64(aM) {
		goto P
	}
	if -1 < Y^p {
		goto Q
	}
P:
	H = base.F64_reinterpret_i64(p + -1)
	goto c
N:
	a7 = g
	goto O
Q:
	a8 = base.F64_reinterpret_i64(p + 1)
	goto l
y:
	q = base.I64_reinterpret_f64(I)
	Z = base.I64_reinterpret_f64(i)
	if q == Z {
		ba = i
		goto m
	}
	aN = 9223372036854775807
	aO = Z & aN
	aP = q & aN
	if aP != 0 {
		goto R
	}
	if aO == 0 {
		goto S
	}
	a9 = base.F64_copysign(float64(5e-324), i)
T:
	c = a9
	goto d
m:
	c = ba
	goto d
R:
	if uint64(aO) < uint64(aP) {
		goto U
	}
	if -1 < Z^q {
		goto V
	}
U:
	c = base.F64_reinterpret_i64(q + -1)
	goto d
S:
	a9 = i
	goto T
V:
	ba = base.F64_reinterpret_i64(q + 1)
	goto m
g:
	J = bd
	goto h
z:
	aQ = base.I64_reinterpret_f64(h)
	if -1 < base.I64_reinterpret_f64(c)^aQ {
		goto W
	}
	if aQ < 0 {
		goto X
	}
	bb = h
Y:
	J = bb
	goto h
W:
	if base.F64_lt(h, c) != 0 {
		goto Z
	}
	bc = h
aa:
	bd = bc
	goto g
X:
	bb = c
	goto Y
Z:
	bc = c
	goto aa
k:
	x = w + 2
ab:
	if x != 1102 {
		goto ac
	}
	d = t
	u = base.F64_add(s, float64(1))
	y = 1100
	goto e
L:
	if base.F64_gt(base.F64_add(K, k), float64(1)) == 0 {
		goto f
	}
	goto k
ad:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(b+Q+-1))) = uint8(bB)
	d = t
	u = s
	y = Q
	goto e
ac:
	Q = x + -1
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+x+-2))))
	if 57 < ap {
		goto ae
	}
	aq = -48
af:
	ar = ap + aq
	if l2 <= ar+1 {
		x = Q
		goto ab
	}
	goto ad
ae:
	aq = -87
	goto af
E:
	aR = j << 1
	if uint64(aa) < uint64(aR) {
		goto ag
	}
	if aR == aa {
		goto ah
	}
	bl = f
ai:
	l = bl
	goto a
ag:
	S = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if A != 0 {
		goto aj
	}
	aw = 0
	aS = j << 12
	if aS < 0 {
		B = aw
		goto ak
	}
	aT = aS
	ax = aw
al:
	ay = ax + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		ax = ay
		goto al
	}
	B = ay
ak:
	aV = j << (uint(base.I64_extend_i32_u(1-B)) % 64)
	if S != 0 {
		aX = aV
		az = B
		goto n
	}
	aY = aV
	aA = B
am:
	aZ = r << 12
	if 0 <= aZ {
		goto an
	}
	T = 0
ao:
	ab = r << (uint(base.I64_extend_i32_u(1-T)) % 64)
	ac = aY
	C = aA
	D = T
ap:
	if C <= D {
		af = ac
		U = C
		goto o
	}
	ad = ac
	aD = C
aq:
	ae = ad - ab
	if ae <= -1 {
		a2 = ad
		goto p
	}
	if ae != 0 {
		a2 = ae
		goto p
	}
	l = base.F64_mul(f, float64(0))
	goto a
ah:
	bl = base.F64_mul(f, float64(0))
	goto ai
n:
	ab = r&4503599627370495 | 4503599627370496
	ac = aX
	C = az
	D = S
	goto ap
aj:
	aW = j&4503599627370495 | 4503599627370496
	if S == 0 {
		aY = aW
		aA = A
		goto am
	}
	aX = aW
	az = A
	goto n
an:
	a0 = aZ
	aB = 0
ar:
	aC = aB + -1
	a1 = a0 << 1
	if -1 < a1 {
		a0 = a1
		aB = aC
		goto ar
	}
	T = aC
	goto ao
o:
	ag = af - ab
	if ag <= -1 {
		G = af
		goto q
	}
	if ag != 0 {
		G = ag
		goto q
	}
	l = base.F64_mul(f, float64(0))
	goto a
as:
	af = a3
	U = D
	goto o
p:
	a3 = a2 << 1
	aE = aD + -1
	if D < aE {
		ad = a3
		aD = aE
		goto aq
	}
	goto as
q:
	if 4503599627370495 < uint64(G) {
		ai = G
		E = U
		goto at
	}
	ah = G
	aF = U
au:
	aG = aF + -1
	a4 = ah << 1
	if uint64(ah) < 2251799813685248 {
		ah = a4
		aF = aG
		goto au
	}
	ai = a4
	E = aG
at:
	if E <= 0 {
		goto av
	}
	a5 = ai + -4503599627370496 | base.I64_extend_i32_u(E)<<52
aw:
	l = base.F64_reinterpret_i64(a5 | j&int64(-9223372036854775807-1))
	goto a
av:
	a5 = int64(uint64(ai) >> (uint(base.I64_extend_i32_u(1-E)) % 64))
	goto aw
F:
	bE = 45
	*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(bE)
	W = V
	goto G
H:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[54]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[55]))))
	X = aI * 12
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	bG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	if !(uint32(bG) <= uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56]))) = F + aJ
		bH = *(*int32)(unsafe.Add(a, _consts[58]))
		bI = 195
		*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(F)>>4)))) = uint8(bI)
		o = F
		goto j
	}
	bJ = Fn10019(m, aJ, 195)
	a = m.M
	o = bJ
	goto j
}
func Fn10148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, d, e, T, g, l, z, j, n, A, k, U, i, B, C int32
	var o, p, D, V, W, E, F, G, q, r, s, t, u, H, X, Y int32
	var v, Z, aa, w, I, J, K, L, x, y, N, O, P, b int32
	var Q, R, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, f, am, an, ao, h float64
	S = m.G0
	c = S - 32
	m.G0 = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(Q)
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = base.I32_wrap_i64(R)
	if e != 4 {
		goto d
	}
	if d != 4 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	T = Fn10146(m, c+16, c)
	a = m.M
	b = T
a:
	m.G0 = c + 32
	return b
d:
	if e|128 != 195 {
		goto f
	}
	if d|128 == 195 {
		goto g
	}
	b = 3
	goto a
f:
	x = 3
	if uint32(e) < uint32(x) {
		goto h
	}
	if e != 7 {
		b = x
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		b = x
		goto a
	}
h:
	y = 3
	if uint32(d) < uint32(y) {
		goto i
	}
	if d != 7 {
		b = y
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		b = y
		goto a
	}
i:
	if R != 1 {
		goto j
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = aj
b:
	if Q != 1 {
		goto k
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = am
e:
	O = 2
	if base.F64_ne(f, f) != 0 {
		b = O
		goto a
	}
	if base.F64_ne(h, h) != 0 {
		b = O
		goto a
	}
	if base.F64_lt(f, h) != 0 {
		goto l
	}
	P = base.F64_gt(f, h)
m:
	b = P
	goto a
g:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = base.I32_trunc_sat_f64_u(af)
	z = g + l
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ag)
	A = g + n
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(uint32(j) < uint32(k))
	if uint32(j) < uint32(k) {
		goto n
	}
	i = k
o:
	if e != 195 {
		goto p
	}
	if d == 195 {
		goto q
	}
p:
	if i == 0 {
		goto c
	}
	B = 4
	r = l
	s = n
	t = n + B
	u = l + B
	H = i
r:
	if e != 67 {
		goto s
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g+r+4))))
	v = X
t:
	if d != 67 {
		goto u
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+s+4))))
	w = Z
v:
	if v != w {
		goto w
	}
	I = 2
	J = 1
	K = H + -1
	if K == 0 {
		goto c
	}
	r = r + I
	s = s + I
	t = t + J
	u = u + J
	H = K
	goto r
n:
	i = j
	goto o
c:
	b = base.B2i32(uint32(k) < uint32(j)) - U
	goto a
q:
	C = 4
	if i == 0 {
		goto x
	}
	o = z + C
	p = A + C
	D = i
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = V - W
	if E != 0 {
		q = E
		goto z
	}
	F = 1
	G = D + -1
	if G != 0 {
		o = o + F
		p = p + F
		D = G
		goto y
	}
x:
	q = 0
z:
	if q == 0 {
		goto c
	}
	b = q>>31 | 1
	goto a
w:
	if uint32(v) < uint32(w) {
		goto A
	}
	L = 1
B:
	b = L
	goto a
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+u))))
	v = Y
	goto t
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	w = aa
	goto v
A:
	L = -1
	goto B
j:
	if e == 7 {
		goto C
	}
	if e == 2 {
		ak = *(*float64)(unsafe.Add(a, uint32(l0)))
		f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ak))
		goto b
	}
D:
	f = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
C:
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto D
	}
	f = float64(0)
	goto b
k:
	N = 2
	if d == 7 {
		goto E
	}
	if d != 2 {
		b = N
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	goto e
E:
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		b = N
		goto a
	}
	h = float64(0)
	goto e
l:
	P = -1
	goto m
}
