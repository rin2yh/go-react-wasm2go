package p307

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p306"
	"math"
	"unsafe"
)

func Fn150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z int32
	var c, d, A, B, e, f, C, D, g, h, E, F, i, j, G, H int64
	var k, l, I, J, n, o, K, L, N, O int64
	p = m.G0
	b = p - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 0 {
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
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	d = 4693871695105097728
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn9166(m, b+288, b+176, 840184, b+160, 5847288, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	f = 4693790881000456192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn9166(m, b+288, b+144, 840200, b+128, 5847360, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	h = 4693805724407431168
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn9166(m, b+288, b+112, 595928, b+96, 5847432, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	j = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9166(m, b+288, b+80, 593960, b+64, 5847504, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9166(m, b+288, b+48, 840216, b+32, 5847576, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9166(m, b+288, b+16, 840104, b, 5847648, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2352
	return
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var p, a, q, r, d, e, s, t, u, f, g, h, v, w, x, y int32
	var z, A int32
	var c, i, B, C, D, j, k, E, F, G, H, l, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, n int64
	var ac, o float64
	p = m.G0
	a = p - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	ac = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ac
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = B
	Fn10157(m, a+368, a+224, 376, 6139320)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	Fn8763(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	k = 4694197494144303104
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	Fn9218(m, a+352, a+192, a+176, a+160)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	g = Fn10106(m, f, 2)
	b = m.M
	h = d + g
	*(*int32)(unsafe.Add(b, uint32(h))) = f
	o = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = o
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	Fn9212(m, a+240, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = o
	w = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if w == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	Fn10157(m, a+304, a+112, 317672, 6139392)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn9881(m, a+320, a+96, a+80)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	Y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	aa = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	Fn9876(m, a+240, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		n = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(b, uint32(l0))) = n
		m.G0 = a + 2448
		return
	}
a:
	return
d:
	S = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	Fn9073(m, a+320, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, d, p, q, r, s, e, t, u, v, w int32
	var c, f, g, x, y, z, A, B, C, D, E, F, h, i, j, G int64
	var H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V float64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = o + l1
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = S
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	T = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = T
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9876(m, a+336, a+176, a+160, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	Fn10157(m, a+272, a+112, 210600, 5900568)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn9067(m, a+288, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+288))
	F = int64(*(*uint32)(unsafe.Add(b, uint32(a)+344)))
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if base.I32_wrap_i64(h) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	Fn9085(m, a+256, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	e = base.B2i32(G == 1)
e:
	if h != 1 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_add(U, V)
f:
	if F != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4607182418800017408
	e = 1
	goto e
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn9558(m, a+240, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Fn9166(m, a+192, a+32, 210600, a+16, 5900640, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn393(m, l0, l1, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 2400
	return
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, k, c, e, A, f, i, B, l, n, o, C, D int32
	var p, g, E, h, j, F, q, r, s, G, H, I int32
	var d, J, K, L, N, t, u, O, P, Q, R, v, w, S, T, U int64
	var V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	x = m.G0
	b = x - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[8])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	ad = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ad
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+176, b+96, 434016, 4151472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto i
	}
	g = p
j:
	if g == 0 {
		h = p
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
k:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + F
	r = j & 65535
	s = r << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	af = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = af
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9870(m, b+144, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto m
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(ac)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn9162(m, b+128, b+112, 268120, 4151400)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ae)
	goto j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn9162(m, b+128, b+80, 214592, 4151544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto n
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var n, a, o, p, q, r, c, s, t, u, v, w, x, y int32
	var z, A, d, B, C, D, e, E, F, G, f, g, H, I, J, K int64
	var h, i, j, k, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var l int64
	var Y, Z float64
	n = m.G0
	a = n - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+464)) < 131073 {
		goto b
	}
	Fn8678(m, a+464)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	Fn10157(m, a+448, a+240, 435256, 4261992)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	c = r + l1
	Y = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = Y
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	B = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = B
	Fn10157(m, a+416, a+224, 128816, 4262064)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	Fn10157(m, a+400, a+208, 195712, 4262136)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = Z
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	Fn10157(m, a+368, a+192, 128816, 4262208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	Fn10157(m, a+352, a+176, 186552, 4262280)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	Fn9870(m, a+336, a+160, a+144, a+128)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = h
	i = 4683253230279327744
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	k = 2
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	Fn9933(m, a+320, a+112, a+96, a+80, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l3)))
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	Fn9870(m, a+256, a+32, a+16, a)
	b = m.M
	y = m.ExcPending
	if y == 0 {
		l = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(b, uint32(l0))) = l
		m.G0 = a + 2512
		return
	}
a:
	return
}
func Fn634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, f, g, x, d, e, y, z, A, B, C int32
	var c, D, h, i, E, F, G, H, j, k, l, n, o, I, J, K int64
	var p, q, L, N, O, P, r, Q, R, s int64
	var S, T float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(S, float64(1))
e:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	d = Fn10049(m, x, 72)
	a = m.M
	e = g + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn10109(m, d, f, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	j = 4680766134977298432
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn8862(m, b+304, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	z = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(T))+12))
	if z == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn10157(m, b+288, b+80, 97264, 4533864)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn9870(m, l0, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = b + 2384
	return
a:
	return
d:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	Fn9558(m, b+320, b+176, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	s = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9192(m, l0, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var c, z, A, B, C, D, E, F, G, d, H, I, J, K, e, f int64
	var L, N, O, P, g, h, Q, R, S, T, U, V, W, X, Y, Z int64
	var i, j float64
	k = m.G0
	a = k - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	Fn657(m, a+288, l1, a+192, a+176)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	Fn10157(m, a+272, a+160, 149184, 3653160)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+256, a+144, 263320, 3653232)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(d+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+256))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto d
	}
b:
	O = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Fn10157(m, a+224, a+64, 289720, 3653448)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	Fn9881(m, a+224, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	x = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if x == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	Fn10004(m, l0, a+16, a)
	b = m.M
g:
	m.G0 = a + 2352
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+240, a+112, 245536, 3653304)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+248))
	if t == 0 {
		goto h
	}
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 2
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	Fn9166(m, a+224, a+96, 124552, a+80, 3653376, 1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	if d == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	r = Fn10003(m, a+128)
	b = m.M
	if r == 0 {
		goto b
	}
	goto d
f:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Z
	goto g
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u int32
	var c, e, v, w, f, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, g int64
	var ac, h, i float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	ac = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	if e != 6 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Fn8778(m, b+256, b+144)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
i:
	m.G0 = b + 2368
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+272, b+224, 96720, 6220968)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9876(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+288, b+112, 96720, 3855552)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9876(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	o = Fn10003(m, b+128)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, i, e, g, z, c, j, A, B, C, D, E int32
	var F, G, H, I int32
	var d, k, J, K, L, N, O, l, P, Q, R, S, T, U, V, W int64
	var n, o, p, q, X, h, r, s, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, t, u, f float64
	v = m.G0
	b = v - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	ag = *(*float64)(unsafe.Add(a, uint32(i)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	e = b + 192
	g = b + 152
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	Fn8721(m, c+32, c+16)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+192))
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
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(ah))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+240, 2)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn10157(m, b+224, b+120, 376, 4451784)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9306(m, b+176, b+104, b+88)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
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
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn9895(m, b+208, b+72, b+56, b+40, 1, b+168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2320
	return
j:
	if l == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	D = Fn10003(m, b+136)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	X = Fn9997(m, f)
	a = m.M
	h = X
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto o
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, f, c, x, g, h, y, z, A, B, i, C, D int32
	var E, F int32
	var d, j, G, k, l, H, I, J, n, K, L, N, e, O, o, p int64
	var q, P, Q, R, S, T, U, V, r int64
	var W, X, s, t, Y float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	W = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = W
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn10157(m, b+304, b+160, 710344, 5807400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
d:
	g = 0
	h = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	s = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = s
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9212(m, b+288, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn9899(m, b+288, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = t
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn10157(m, b+272, b+80, 710344, 5807472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	i = f + B
	Y = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	o = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn8818(m, b+240, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9166(m, b+176, b+16, 392, b, 5807544, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2384
		return
	}
a:
	return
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
c:
	Fn10017(m, 42, 97192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q, r, s, t, u, v, e int32
	var w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, f, Q, g, h int64
	var R float64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn10157(m, b+160, b+144, 316032, 4484184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(d&-5) < 3 {
		goto b
	}
	if d&-129 == 67 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn10157(m, l0, b+128, 316032, 4484256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10157(m, b+240, b+112, 316048, 4484328)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn10157(m, b+224, b+96, 316056, 4484400)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	q = Fn10129(m, b+80, 3016, 1)
	a = m.M
	if q != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn10157(m, b+208, b+64, 316032, 4484472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn10157(m, b+192, b+48, 316048, 4484544)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+176, b+32, 316056, 4484616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	u = Fn10129(m, b+16, 568, 5)
	a = m.M
	if u == 0 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
e:
	m.G0 = b + 2304
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	R = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn10157(m, b+160, b, 313640, 4484688)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, v, g, c, h, w int32
	var x int32
	var y, z, A, B, C, D, i, E, F, G, H, I, d, j, k, J int64
	var K, L, N, O, P, Q, l, R, S, T int64
	var U, V, W, X, Y float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+304, b+176, 482192, 4420032)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn10157(m, b+304, b+160, 504008, 4420104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+304))
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	W = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = W
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn10157(m, b+288, b+144, 129600, 4420176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+272, b+128, 149184, 4420248)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn10157(m, b+256, b+112, 482192, 4420320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	j = 4692517440377061376
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9933(m, b+240, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if h != 0 {
		goto c
	}
	w = Fn10115(m, 515240)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+240, b+16, 2312520, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, g, c, d, A, e, f, B, h int32
	var i, j, C, D, E int32
	var k, F, G, l, H, I, n, J, K, o, p, L, N, O, P, Q int64
	var R, S, T, q, r, U, V, W, X, Y, Z, s int64
	var aa, ab, ac, ad float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn10157(m, b+192, b+144, 268120, 6103824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto g
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto c
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+176, b+128, 625488, 6103896)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if n == 0 {
		goto d
	}
	if n != 7 {
		goto h
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto d
	}
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn10157(m, b+160, b+112, 132312, 6103968)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn9887(m, b+160, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + B
	i = f & 65535
	j = i << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	ad = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
f:
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2256
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(ac)
	goto j
e:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn9162(m, b+160, b+64, 872176, 6104040)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, t, u, e, v, i, w, x int32
	var f, g, j, y, z, A, B, C, k, D, E, F, G, H, I, J int64
	var K, L, c, N, O, P, Q, l, n, o, R, S, T, U, V, W int64
	var h, X, Y, Z, d float64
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
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4607182418800017408
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if y != j {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(X, float64(1)) != 0 {
		goto e
	}
	d = h
	c = g
b:
	if c&-129 != 67 {
		goto g
	}
	e = -32
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if v != base.I32_trunc_sat_f64_u(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = 0
i:
	i = e + 4
	if i != 0 {
		e = i
		goto h
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	if c&4294967167 != 67 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	Fn10143(m, b+208, 3, b+144)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2304
	return
a:
	return
e:
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g&4294967167 != 67 {
		goto n
	}
	if k&4294967167 != 67 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn10122(m, b+2288, b+64, b+48)
	a = m.M
o:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d = Z
	c = L
	goto b
f:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	s = Fn10149(m, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		d = h
		c = g
		goto b
	}
	goto e
c:
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn9559(m, b+2288, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
n:
	if g != 1 {
		goto c
	}
	if k != 1 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	d = base.F64_add(h, Y)
	c = 1
	goto b
j:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9072(m, b+192, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto m
}
func Fn1386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q, r, s, t, u, v, e int32
	var w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, f, Q, g, h int64
	var R float64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn10157(m, b+160, b+144, 316032, 3656688)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(d&-5) < 3 {
		goto b
	}
	if d&-129 == 67 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn10157(m, l0, b+128, 316032, 3656760)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10157(m, b+240, b+112, 316048, 3656832)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn10157(m, b+224, b+96, 316056, 3656904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	q = Fn10129(m, b+80, 3016, 1)
	a = m.M
	if q != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn10157(m, b+208, b+64, 316032, 3656976)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn10157(m, b+192, b+48, 316048, 3657048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+176, b+32, 316056, 3657120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	u = Fn10129(m, b+16, 568, 5)
	a = m.M
	if u == 0 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
e:
	m.G0 = b + 2304
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	R = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn10157(m, b+160, b, 313640, 3657192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, v, g, c, h, w int32
	var x int32
	var y, z, A, B, C, D, i, E, F, G, H, I, d, j, k, J int64
	var K, L, N, O, P, Q, l, R, S, T int64
	var U, V, W, X, Y float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+304, b+176, 482192, 4419600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn10157(m, b+304, b+160, 504008, 4419672)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+304))
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	W = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = W
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn10157(m, b+288, b+144, 129600, 4419744)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+272, b+128, 149184, 4419816)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn10157(m, b+256, b+112, 482192, 4419888)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	j = 4692517165499154432
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9933(m, b+240, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if h != 0 {
		goto c
	}
	w = Fn10115(m, 515200)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+240, b+16, 2312448, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w, x, y int32
	var z, A, B, C, D, d, f, g, E, F, G, H, I, J, K, h int64
	var i, j, k, e, l, n, L, N, O, P, Q, R, S, T int64
	var U, V float64
	o = m.G0
	b = o - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	U = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = U
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn10157(m, b+320, b+208, 128032, 2959224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	Fn10157(m, b+304, b+192, 128016, 2959296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	f = 4676457148908044288
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn9876(m, b+256, b+176, b+160, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	V = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = V
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn10157(m, b+256, b+112, 128032, 2959368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn10157(m, b+256, b+96, 128040, 2959440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	l = 4676457148908044288
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn9876(m, b+256, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2400
	return
a:
	return
c:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto d
}
func Fn1604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, j, d, e, E, f, h, F, k, l, n, G, H int32
	var I, J, K, L, N, o, p, q int32
	var g, O, P, Q, R, r, s, S, T, U, V, W, X, t, u, v int64
	var Y, Z, aa, ab int64
	var ac, ad, ae, c, w, i, x, y, z, A float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + F
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	ad = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9881(m, b+176, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if I != 9 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn8798(m, b+160, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if base.I32_wrap_i64(t) != 4 {
		goto j
	}
	u = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+144, 6, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	y = ae
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto l
	}
	A = z
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2256
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(ac)
	goto e
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+144, b+112, 261408, 2982912)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn10157(m, b+160, b+64, 46304, 2982984)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
j:
	if t == 1 {
		o = b + 160
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9067(m, b+144, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = b + 144
n:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	y = base.F64_convert_i32_u(q & 256)
	goto k
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto q
	}
	w = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	x = i
s:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
q:
	q = p
	goto p
r:
	x = base.F64_add(i, w)
	goto s
l:
	A = float64(1)
	goto m
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, v, g, c, h, w int32
	var x int32
	var y, z, A, B, C, D, i, E, F, G, H, I, d, j, k, J int64
	var K, L, N, O, P, Q, l, R, S, T int64
	var U, V, W, X, Y float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+304, b+176, 482192, 4419168)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn10157(m, b+304, b+160, 504008, 4419240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+304))
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	W = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = W
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn10157(m, b+288, b+144, 129600, 4419312)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+272, b+128, 149184, 4419384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn10157(m, b+256, b+112, 482192, 4419456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	j = 4692516890621247488
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9933(m, b+240, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if h != 0 {
		goto c
	}
	w = Fn10115(m, 515160)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+240, b+16, 2312376, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var d, x, y, z, e, f, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g, h int64
	var Z, aa int64
	var ab float64
	i = m.G0
	b = i - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	Fn10157(m, b+320, b+224, 376, 2965200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	Fn8763(m, b+288, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	f = 4687631760459038720
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9218(m, b+304, b+192, b+176, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn9876(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn10157(m, b+336, b+80, 207456, 2965272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn10157(m, b+256, b+64, 151256, 2965344)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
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
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn9166(m, b+256, b+48, 151256, b+32, 2965416, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	g = 4686368146720817152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn8736(m, b+256, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 2400
	return
}
func Fn2062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, i, D, l, n, o, E, F int32
	var G, p, f, H, g, j, I, q, r, s, J, K int32
	var h, L, N, O, P, t, u, Q, R, S, T, U, V, W, X, v int64
	var w, x, y, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	z = m.G0
	b = z - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	ad = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn9881(m, b+208, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9907(m, b+160, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto j
	}
	f = p
k:
	if f == 0 {
		g = p
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[24])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + I
	r = j & 65535
	s = r << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	af = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 244960, 3329448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ae)
	goto k
d:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9162(m, b+160, b+64, 245008, 3329520)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, c, i, v, w, x, y, d, z, e, f, A int32
	var j, k, l, B, C int32
	var D, E, F float64
	var n, G, H, I, o, p, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, g, h, ac, ad, ae, af, q int64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + l1
	D = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = D
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	Fn10157(m, b+288, b+208, 376, 3558840)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn8763(m, b+256, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = 4688571568022880256
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn9218(m, b+272, b+176, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9933(m, b+224, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = u
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + A
	k = f & 65535
	l = k << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	F = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
d:
	g = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2368
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(E)
	goto f
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn9162(m, b+224, b+48, 308824, 3558912)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, i, h, c, y, e, d, z, f, A, j, B int32
	var C, D, E, F, G, k, l, H, I int32
	var n, J, K, o, L, N, O, p, q, P, Q, R, S, T, U, V int64
	var W, r, g, X, s, t int64
	var Y, Z, aa float64
	_ = x
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	h = 2
	c = Fn10114(m, l1, h)
	a = m.M
	y = Fn10113(m, i+1170, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + e
	z = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(y)
	Fn10056(m, c)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	Fn9120(m, b+224, h)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = e + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 214520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(B)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn9394(m, b+176, b+128, 2191200, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9304(m, b+176, b+96, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn10113(m, i+1169, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn9166(m, b+240, b+48, 6328, b+32, 2936472, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = e + k
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+208)))
	Z = *(*float64)(unsafe.Add(a, uint32(l)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn9881(m, b+176, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+176))
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aa
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, d, w, x, y, z, A, B int32
	var C, e, f float64
	var g, D, E, F, G, H, I, J, h, K, L, N, O, P, Q, R int64
	var i, j, k, l, n, o, p, c, q, S, T, r int64
	s = m.G0
	a = s - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(t-(a+352)) < 131073 {
		goto c
	}
	Fn8678(m, a+352)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	d = v + l1
	C = *(*float64)(unsafe.Add(b, uint32(d)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = C
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	Fn10157(m, a+304, a+160, 96544, 6258552)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	Fn9870(m, a+336, a+144, a+128, a+112)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+336))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
f:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = a + 2400
	return
a:
	return
b:
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if N&4294967167 != 67 {
		goto g
	}
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
d:
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4693321114657488896
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4686025373970857984
	Fn10143(m, a+288, 3, a+240)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	o = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn9118(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	Fn10015(m, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	y = Fn10003(m, a+96)
	b = m.M
	if y != 0 {
		goto f
	}
	goto b
g:
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	Fn9072(m, a+288, a+80)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, l, c, f, B, g, j, C, n, o, p, D, E int32
	var F, G, H, q, e, I, h, k, J, r, s, t, u, K, L int32
	var d, N, O, P, Q, v, w, R, S, T, U, i, V, W, X, x int64
	var Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	f = l
g:
	if f == 0 {
		g = l
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = B
h:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	n = c + C
	o = j & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = O
	ad = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ad
i:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 216864, 3546816)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9881(m, b+176, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9881(m, l0, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto j
	}
	q = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto k
	}
	e = q
l:
	if e == 0 {
		h = q
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = I
m:
	if h == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(k)>>16) != h {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + J
	s = k & 65535
	t = 3
	u = s << (uint(t) % 32)
	af = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(r+u+k&65528)+8)) = af
	*(*uint8)(unsafe.Add(a, uint32(r+s+u&524224))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < uint32(t) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	m.G0 = b + 2256
	return
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(ac)
	goto g
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9162(m, b+2240, b+112, 245536, 3546744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = base.I32_trunc_sat_f64_u(ae)
	goto l
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9166(m, b+2240, b+16, 245536, b, 3546888, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, c, g, y, z, A, B, C, h, d, D, e, f int32
	var E, i, j, k, F, G int32
	var H, l, n, I, J float64
	var o, p, K, L, N, q, r, O, P, Q, R, S, T, U, V, s int64
	var W, X, Y, Z, aa, ab, t, u, ac, ad, ae, af int64
	v = m.G0
	b = v - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + l1
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = H
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn10157(m, b+256, b+160, 376, 3618096)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn8763(m, b+208, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	r = 4688801365953085440
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn9218(m, b+240, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(s+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
d:
	m.G0 = b + 2336
	return
a:
	return
b:
	h = 0
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto h
	}
	d = h
i:
	if d == 0 {
		e = h
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
j:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + E
	j = f & 65535
	k = j << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	J = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9881(m, b+176, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto d
g:
	if s == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	C = Fn10003(m, b+48)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
h:
	d = base.I32_trunc_sat_f64_u(I)
	goto i
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9162(m, b+176, b+32, 308968, 3618168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, s, f, t, u, v, w, x int32
	var d, g, e, h, y, z, A, B, C, D, E, F, i, j, k, c int64
	var l, n, o, G, H, I, J, K, L, N, O, P, Q int64
	var R, S float64
	p = m.G0
	b = p - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if g != d {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto c
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2432
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + l1
	S = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = S
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9870(m, b+352, b+160, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
i:
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4692485417100902400
	Fn10143(m, b+320, 3, b+240)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	o = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9118(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10015(m, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g&4294967167 == 67 {
		goto e
	}
	goto c
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn9072(m, b+288, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
f:
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto g
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, g, e, d, h, z, A, B, f, c int32
	var i, C, D int32
	var j, E, F, G, k, l, H, n, o, I, J, p, K, L, N, O int64
	var P, Q, q, r, R, S, T int64
	var U, V, W, X, s, Y, Z, aa float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn2988(m, b+192, l1, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	V = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Fn3492(m, b+192, l1, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	W = *(*float64)(unsafe.Add(a, uint32(b)+192))
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn3492(m, b+192, l1, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+192))
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	g = 2
	Fn9120(m, b+192, g)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = e + base.I32_trunc_sat_f64_u(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = X
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if h != 0 {
		goto c
	}
	z = Fn10115(m, 621672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(z)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn9394(m, b+128, b+48, 2377968, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2986(m, b+128, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+128))
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f = 7
	Fn9120(m, l0, f)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(Q)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = Z
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if i != 0 {
		goto e
	}
	C = Fn10115(m, 621720)
	a = m.M
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(C)
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9394(m, b+128, b+16, 2378040, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = b + 2256
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, d, p, q, r, s, e, t, u, v, w int32
	var c, f, g, x, y, z, A, B, C, D, E, F, h, i, j, G int64
	var H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V float64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = o + l1
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = S
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	T = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = T
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9876(m, a+336, a+176, a+160, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	Fn10157(m, a+272, a+112, 210600, 5900280)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn9067(m, a+288, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+288))
	F = int64(*(*uint32)(unsafe.Add(b, uint32(a)+344)))
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if base.I32_wrap_i64(h) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	Fn9085(m, a+256, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	e = base.B2i32(G == 1)
e:
	if h != 1 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_add(U, V)
f:
	if F != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4607182418800017408
	e = 1
	goto e
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn9558(m, a+240, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Fn9166(m, a+192, a+32, 210600, a+16, 5900352, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn2989(m, l0, l1, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 2400
	return
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, h, D, l, n, o, E, F int32
	var p, f, G, g, i, H, q, r, s, I, J int32
	var t, K, L, N, O, j, P, Q, R, S, T, U, V, u, v, W int64
	var X, Y, Z, aa, ab, ac, ad, w int64
	var ae, af, x, y, ag, ah float64
	z = m.G0
	b = z - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = h & 65535
	o = n << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	af = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = af
k:
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	if 1 < uint64(j+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+160))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2224
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ae)
	goto i
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn9162(m, b+128, b+112, 440760, 3783120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
e:
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[36])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + H
	r = i & 65535
	s = r << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ah
g:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn9933(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	if j == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	F = Fn10003(m, b+96)
	a = m.M
	if F == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(ag)
	goto n
f:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn9162(m, b+128, b+80, 442096, 3783192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, e, s, g, t, u, h, c, v, i, w, x, j int32
	var d, y, k, z, A int32
	var f, l, B, C, D, E, F, G, H, I, J, K, L, N, O, n int64
	var P, Q, R, S, T, o, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad float64
	p = m.G0
	b = p - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if s != 0 {
		goto c
	}
	g = e + l1
	X = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = X
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+176, b+112, 270336, 5893224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9870(m, l5, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = 3
	Fn9120(m, b+160, h)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = e + base.I32_trunc_sat_f64_u(Z)
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(K)
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695647818700816384
	aa = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if i != 0 {
		goto d
	}
	w = Fn10115(m, 864816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn9394(m, b+160, b+48, 2572152, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+176))
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	j = 3
	Fn9120(m, l0, j)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(T)
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if k != 0 {
		goto f
	}
	z = Fn10115(m, 864856)
	a = m.M
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(z)
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9394(m, b+160, b+16, 2572224, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto g
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, c, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, e, f, H, I, J, K, L, N, O, P int64
	var g, h, Q, R, S, T, U, V, i, j, W, X, k int64
	var l, n float64
	o = m.G0
	b = o - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn10157(m, b+256, b+176, 214592, 4138872)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn10157(m, b+240, b+160, 368, 4138944)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	l = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Fn10157(m, b+224, b+144, 368, 4139016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	n = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if e != 1 {
		goto e
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(l, n) != 0 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2320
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
c:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == 0 {
		goto f
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn9166(m, b+208, b+64, 460368, b+48, 4139088, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn10157(m, b+208, b+32, 211112, 4139160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9881(m, b+208, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	d = base.I32_wrap_i64(f)
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto g
	}
	if d&-129 == 67 {
		goto h
	}
g:
	if c != d {
		goto b
	}
	if c != 4 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	u = Fn10146(m, b+128, b+112)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	v = Fn10130(m, b+96, b+80)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
i:
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto c
	}
	goto b
	goto b
}
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, f, p, q, r, s, g, t, u, v int32
	var w, x int32
	var c, y, z, A, B, d, h, C, D, E, F, G, H, I, J, K int64
	var L, N, O, e, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac float64
	i = m.G0
	b = i - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn10157(m, b+336, b+192, 139696, 4765560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	n = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	f = o + l1
	ab = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ab
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+320, b+112, 139696, 4765632)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	r = Fn10129(m, b+96, 596568, 6)
	a = m.M
	if r == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	ac = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn10157(m, b+272, b+80, 594416, 4765704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9870(m, b+256, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if v == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9166(m, b+208, b+16, 594416, b, 4765776, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, k, c, d, A, e, i, B, l, n, o, C, p int32
	var f, D, g, j, E, q, r, s, F, G, H int32
	var h, I, J, K, L, N, O, P, Q, R, S, t, u, T, U, V int64
	var W, X, Y, v, w, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai float64
	x = m.G0
	b = x - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	ag = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	p = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + E
	r = j & 65535
	s = r << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(af)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn9162(m, b+176, b+144, 470656, 4249608)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ah)
	goto k
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn9162(m, b+176, b+128, 470600, 4249680)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, h, c, d, y, e, g, z, i int32
	var j, k, A, B, C, D int32
	var f, E, F, G, H, I, J, l, K, L, N, O, P, Q, R, S int64
	var T, U, V, n, o, p, q, W, X, Y, Z, aa, ab int64
	var ac, ad float64
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn9166(m, b+224, b+160, 368, b+144, 3358968, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+192, b+128, 128032, 3359040)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	if base.I32_wrap_i64(l) == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9166(m, b+208, b+112, 222320, b+96, 3359112, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto g
	}
	d = h
h:
	if d == 0 {
		e = h
		goto i
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
i:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + z
	j = g & 65535
	k = j << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	ad = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(ac)
	goto h
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn9162(m, b+192, b+80, 244400, 3359184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, j, c, d, C, e, h, D, k, l, n, E, F int32
	var o, f, G, g, i, H, p, q, r, I, J, K int32
	var L, N, O, P, Q, R, s, t, u, v, S, T, U, V, W, X int64
	var Y, Z, w, x, aa, ab, ac, ad, y int64
	var ae, af, ag, ah float64
	z = m.G0
	b = z - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	af = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = af
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	ah = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9881(m, b+144, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
n:
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ae)
	goto f
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+144, b+112, 444056, 3830856)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ag)
	goto j
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9162(m, b+144, b+32, 444216, 3830928)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto n
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, c, B, j, d, C, e, h, D, k, l int32
	var n, E, F, f, G, g, i, H, o, p, q, I, J int32
	var K, L, N, O, P, Q, R, S, r, s, T, U, V, W, X, Y int64
	var Z, aa, t, u, ab, ac, ad, ae, v int64
	var af, ag, ah, ai float64
	w = m.G0
	b = w - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+176, b+128, 97528, 4019208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn10129(m, b+112, 100848, 14)
	a = m.M
	if B != 0 {
		goto f
	}
	j = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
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
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[46])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	ag = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto k
	}
	f = 0
l:
	if f == 0 {
		g = A
		goto m
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[47])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	o = c + H
	p = i & 65535
	q = p << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	ai = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9870(m, b+144, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2240
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(af)
	goto h
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn9162(m, b+144, b+96, 444040, 4019280)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ah)
	goto l
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9162(m, b+144, b+48, 443768, 4019352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A int32
	var c, B, C, D, E, f, F, G, H, I, g, J, K, L, N, O int64
	var P, h, i, Q, R, S, T, U, V int64
	var j, k, e, l, n, W, o, p, d float64
	q = m.G0
	a = q - 2320
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	B = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn4031(m, a+2304, a+160, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(f+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	d = float64(1)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2320
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn10157(m, a+240, a+112, 443848, 3893352)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if 1 < uint64(g+-1) {
		goto h
	}
	e = float64(0)
	l = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if base.F64_gt(l, e)|base.F64_lt(l, e) == 1 {
		goto f
	}
	d = e
	goto b
g:
	if f == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	u = Fn10003(m, a+128)
	b = m.M
	if u == 0 {
		goto e
	}
	goto d
f:
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	Fn10157(m, a+224, a+80, 443848, 3893424)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Fn10157(m, a+208, a+64, 443864, 3893496)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4687769474290417664
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	Q = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	Fn9876(m, a+192, a+48, a+32, a+16, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+192))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto i
	}
	o = float64(0)
j:
	A = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if A == 7 {
		goto k
	}
	p = float64(1)
l:
	d = p
	goto b
h:
	n = float64(0)
	if g == 0 {
		d = n
		goto b
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	w = Fn10003(m, a+96)
	b = m.M
	if w == 0 {
		d = n
		goto b
	}
	goto f
i:
	o = float64(1)
	goto j
k:
	p = o
	goto l
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, f, B, g, e, C, D, E, F, h int32
	var G, H, c int32
	var d, I, J, i, K, L, j, N, k, l, O, P, Q, R, S, T int64
	var U, V, n, W, X, Y, o, Z, aa int64
	var p, q, ab, r, s, ac, t, u float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn4174(m, b+2256, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(i+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	h = F + l1
	ac = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ac
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn9878(m, b+160, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(o+-1) {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	c = base.F64_gt(t, u) | base.F64_lt(t, u)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2272
	return
b:
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	f = A + l1
	ab = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ab
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn10157(m, b+176, b+112, 149920, 3577128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+176))
	l = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if l != 1 {
		goto h
	}
	c = base.B2i32(k == 1) & base.F64_eq(s, r)
	goto a
f:
	if i == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	z = Fn10003(m, b+128)
	a = m.M
	if z == 0 {
		goto e
	}
	goto d
h:
	g = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(l)
	if e&-129 != 67 {
		goto i
	}
	if g&-129 == 67 {
		O = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
		C = Fn10130(m, b+64, b+48)
		a = m.M
		c = C
		goto a
	}
i:
	if e != g {
		c = 0
		goto a
	}
	if e == 4 {
		S = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
		D = Fn10146(m, b+96, b+80)
		a = m.M
		c = base.B2i32(D == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(r))
	goto a
g:
	if o == 0 {
		c = E
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	H = Fn10003(m, b)
	a = m.M
	c = H
	goto a
}
func Fn4214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, h, i, g, e, z, A, B, C, c, j, D int32
	var f, E, F, G, H, I, J, k, l, d, n, K, L int32
	var o, p, N, O, P, Q, R, S, T, U, q, r, V, W, X, Y int64
	var s, t, Z, aa, ab, ac, u, ad, ae, af, ag, ah int64
	var ai, aj, ak float64
	v = m.G0
	b = v - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[48]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if uint32(z) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = e + i
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	B = 72
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(e)>>4)))) = uint8(B)
	c = e
d:
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	f = D + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+336, b+160, 214592, 5418096)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+320, b+144, 368, 5418168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn10112(m, c, 0, b+128)
	a = m.M
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn9878(m, b+304, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn10157(m, b+288, b+80, 214592, 5418240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	ai = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn9878(m, b+288, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	k = 2
	Fn9120(m, b+288, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = l + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if n != 0 {
		goto e
	}
	K = Fn10115(m, 708784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn9394(m, b+208, b+32, 2468184, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn10112(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2416
	return
a:
	return
c:
	C = Fn10019(m, i, 72)
	a = m.M
	c = C
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto f
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, e, s, t, u, v, w, f, x, y, z, A int32
	var c, B, C, d, D, E, g, F, G, h, H, I, J, i, j, K int64
	var L, N, O, P, Q, R, S, T, U, V, W int64
	var k, l, n, X float64
	o = m.G0
	b = o - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn10157(m, b+224, b+176, 146936, 3642720)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	k = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	if d == 0 {
		goto b
	}
	e = base.I32_trunc_sat_f64_u(k)
	if d != 7 {
		goto e
	}
	if e == 0 {
		goto b
	}
e:
	if base.I32_wrap_i64(d) != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(t)
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(g+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
b:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	f = w + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn10157(m, b+256, b+128, 376, 3642792)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn8763(m, b+208, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	j = 4688821294601338880
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9218(m, b+240, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2352
	return
a:
	return
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn9872(m, b+272, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto i
h:
	if g == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	v = Fn10003(m, b+144)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, f, d, k, g, x, y, l, z, A, B, C, n int32
	var D, E, F, o, G, H int32
	var e, p, q, I, J, r, K, L, N, O, P, Q, c, R, i, s int64
	var S, T, h, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, t, ah, j float64
	u = m.G0
	b = u - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(ab)
	g = f + k
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = f + y
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3568)))
	ac = *(*float64)(unsafe.Add(a, uint32(l)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ad = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn9900(m, l0, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	m.G0 = b + 2288
	return
a:
	return
e:
	ae = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ae
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn10157(m, b+208, b+128, 216864, 5811288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9881(m, b+176, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = f + C
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	af = *(*float64)(unsafe.Add(a, uint32(n)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = af
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+F)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto g
	}
	h = 1
	j = base.F64_reinterpret_i64(c)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9951(m, b+160, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(k)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9424(m, b+160, b+80, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = T
	j = ah
	goto d
g:
	if c&4398046511104 == 0 {
		goto h
	}
	o = b + 160
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = R
	t = ag
i:
	if base.I32_wrap_i64(i) != 0 {
		h = i
		j = t
		goto d
	}
	goto b
h:
	i = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto i
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var v, a, w, x, e, d, y, z, A, B, C, D, E, F, G, H int32
	var I, J, f, g, K float64
	var h, L, N, O, i, j, P, Q, R, S, k, c, l, n, o, p int64
	var T, U, q, V, r, s, t, u int64
	v = m.G0
	a = v - 2400
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(w-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	I = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = I
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+288, a+176, 473728, 5837928)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if z != 72 {
		goto d
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+288))
	A = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(J))))
	g = base.F64_convert_i32_u(A)
e:
	if base.F64_gt(g, float64(1)) != 0 {
		goto c
	}
f:
	K = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = K
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	V = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	Fn10157(m, a+2384, a+112, 473728, 5838000)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	Fn9878(m, l0, a+96, a+80)
	b = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = a + 2400
		return
	}
a:
	return
c:
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	n = 4695456503677583360
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+272, a+64, a+48, a+32, a+16)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	Fn10015(m, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	C = Fn10149(m, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 1 {
		goto f
	}
	goto c
d:
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	Fn9872(m, a+2384, a+160)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	i = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4607182418800017408
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = j
	if i != j {
		goto g
	}
	g = f
	goto e
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, e, t, u, v, f, w, x int32
	var c, y, z, A, B, g, h, i, j, k, C, d, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa float64
	l = m.G0
	a = l - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	Fn10157(m, a+304, a+176, 587320, 4515792)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	Fn10157(m, a+288, a+160, 439728, 4515864)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	Fn10157(m, a+272, a+144, 584912, 4515936)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	e = s + l1
	W = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = W
	k = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	C = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn10157(m, a+256, a+128, 6328, 4516008)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9870(m, a+240, a+112, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if H != 1 {
		goto c
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if I != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	X = *(*float64)(unsafe.Add(b, uint32(a)+288))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+240))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_add(X, Y)
	f = 1
f:
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	Fn10157(m, a+208, a+32, 584920, 4516080)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if R != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	Z = *(*float64)(unsafe.Add(b, uint32(a)+224))
	aa = *(*float64)(unsafe.Add(b, uint32(a)+208))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(Z, aa)
e:
	m.G0 = a + 2384
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	Fn9558(m, a+224, a+64, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	f = base.B2i32(O == 1)
	goto f
d:
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	Fn9558(m, l0, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, i, e, g, z, c, j, A, B, C, D, E int32
	var F, G, H, I int32
	var d, k, J, K, L, N, O, l, P, Q, R, S, T, U, V, W int64
	var n, o, p, q, X, h, r, s, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, t, u, f float64
	v = m.G0
	b = v - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	ag = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	e = b + 192
	g = b + 152
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	Fn8721(m, c+32, c+16)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+192))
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
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(ah))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+240, 4)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn10157(m, b+224, b+120, 376, 4386768)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9306(m, b+176, b+104, b+88)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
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
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn9895(m, b+208, b+72, b+56, b+40, 1, b+168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2320
	return
j:
	if l == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	D = Fn10003(m, b+136)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	X = Fn9997(m, f)
	a = m.M
	h = X
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto o
}
func Fn5310(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, u, v, c, w, d, x, y, z, A, e, B, C, D, E int32
	var F, G, H, I int32
	var f, J float64
	var g, K, h, i, L, N, O, P, j, k, l, Q, R, S, n, o int64
	var p, T, U, V, q, r, s, W, X, Y, Z int64
	t = m.G0
	a = t - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+368)) < 131073 {
		goto b
	}
	Fn8678(m, a+368)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = Fn10114(m, l1, 1)
	b = m.M
	w = 0
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	x = Fn10113(m, d+8169, w)
	b = m.M
	f = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = K
	Fn10157(m, a+336, a+192, 376, 6121536)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	e = c + A
	B = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, c)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9136(m, a+304, a+176, a+160, a+144, z)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn10113(m, d+8170, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(D)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	k = 4694108227544023040
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	Fn9430(m, a+304, a+128, a+112, a+96)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, d+8171, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(F)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	o = 4694114962052743168
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	Fn9430(m, a+304, a+80, a+64, a+48)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn10113(m, d+8172, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(H)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	r = 4694108777299836928
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Fn9430(m, a+304, a+32, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		Z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Z
		J = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = J
		m.G0 = a + 2416
		return
	}
a:
	return
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t int32
	var d, e, f, u, v, w, x, y, z, A, B, g, C, D, E, F int64
	var G, c, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X int64
	var Y, Z float64
	_ = q
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if e == d {
		goto f
	}
	if e != 7 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto d
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	l = Fn10129(m, b+160, 667112, 9)
	a = m.M
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn10157(m, b+240, b+144, 3152, 5019360)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	if base.I32_wrap_i64(g) != 7 {
		goto h
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto e
	}
h:
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn10157(m, b+240, b+128, 3152, 5019432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	q = Fn10113(m, p+8386, l2)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn5615(m, b+224, b+112, l2, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2336
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	Fn10157(m, b+256, b+176, 139696, 5019288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	goto g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
j:
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, g, e, f, x, d, h, y, z, A, B int32
	var C, D, E, F, G int32
	var c, i, j, k, l, H, I, J, K, L, n, N, O, P, Q, R int64
	var S, T, U, o, p, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, q, r float64
	s = m.G0
	b = s - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	i = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	Fn8869(m, l0, b+216, b+200, b+184)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + l1
	ad = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ad
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	e = b + 256
	f = b + 168
	x = m.G0
	d = x - 48
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	Fn8721(m, d+32, d+16)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	Fn8779(m, e, d)
	a = m.M
d:
	m.G0 = d + 48
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(n+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
h:
	Fn9120(m, b+352, 4)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn10157(m, b+336, b+136, 376, 5273088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9306(m, b+240, b+120, b+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -2251799813685248
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn9895(m, b+320, b+88, b+72, b+56, 0, b+232)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn5620(m, b+240, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(ae))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(A)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if n == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	B = Fn10003(m, b+152)
	a = m.M
	if B != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, d, p, q, r, s, e, t, u, v, w int32
	var c, f, g, x, y, z, A, B, C, D, E, F, h, i, j, G int64
	var H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V float64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = o + l1
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = S
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	T = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = T
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9876(m, a+336, a+176, a+160, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	Fn10157(m, a+272, a+112, 210600, 5900424)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn9067(m, a+288, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+288))
	F = int64(*(*uint32)(unsafe.Add(b, uint32(a)+344)))
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if base.I32_wrap_i64(h) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	Fn9085(m, a+256, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	e = base.B2i32(G == 1)
e:
	if h != 1 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_add(U, V)
f:
	if F != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4607182418800017408
	e = 1
	goto e
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn9558(m, a+240, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Fn9166(m, a+192, a+32, 210600, a+16, 5900496, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn5682(m, l0, l1, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 2400
	return
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, e, q, r, s, t, f, d, u, g int32
	var v, w, x, y, z int32
	var c, A, B, C, D, h, E, F, G, H, I, J, K, i, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	Fn10157(m, b+304, b+192, 139696, 5293176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	o = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	aa = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn5778(m, l0, q, b+160, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+288, b+128, 139696, 5293248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	t = Fn10129(m, b+112, 596568, 6)
	a = m.M
	if t == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + u
	ab = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ab
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn10157(m, b+240, b+96, 188504, 5293320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ac
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn10157(m, b+224, b+80, 594416, 5293392)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn5778(m, b+208, x, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn6042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, j, d, e, E, f, h, F, k, l, n, G, H int32
	var I, J, K, L, N, o, p, q int32
	var g, O, P, Q, R, r, s, S, T, U, V, W, X, t, u, v int64
	var Y, Z, aa, ab int64
	var ac, ad, ae, c, w, i, x, y, z, A float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[59])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + F
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	ad = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9881(m, b+176, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if I != 9 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn8798(m, b+160, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if base.I32_wrap_i64(t) != 4 {
		goto j
	}
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+144, 6, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	y = ae
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto l
	}
	A = z
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2256
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(ac)
	goto e
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+144, b+112, 261408, 2982048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn10157(m, b+160, b+64, 46304, 2982120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
j:
	if t == 1 {
		o = b + 160
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9067(m, b+144, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = b + 144
n:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	y = base.F64_convert_i32_u(q & 1)
	goto k
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto q
	}
	w = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	x = i
s:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
q:
	q = p
	goto p
r:
	x = base.F64_add(i, w)
	goto s
l:
	A = float64(1)
	goto m
}
func Fn6045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, j, c, d, D, e, h, E, k, l, n, F int32
	var G, H, o, f, I, g, i, J, p, q, r, K, L int32
	var N, O, P, Q, R, S, s, t, T, U, u, V, W, X, Y, Z int64
	var aa, v, w, ab, ac int64
	var ad, ae, x, y, af, ag float64
	z = m.G0
	b = z - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9907(m, b+160, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto h
	}
	d = j
i:
	if d == 0 {
		e = j
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
j:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + E
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	ae = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ae
k:
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9881(m, b+128, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(u+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto d
	}
e:
	o = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[61])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	ag = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9881(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
p:
	m.G0 = b + 2224
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ad)
	goto i
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn9162(m, b+144, b+96, 267976, 3486120)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto p
l:
	if u == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	H = Fn10003(m, b+48)
	a = m.M
	if H == 0 {
		goto e
	}
	goto d
m:
	f = base.I32_trunc_sat_f64_u(af)
	goto n
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn9162(m, b+144, b+32, 304880, 3486192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, d, p, q, r, s, e, t, u, v, w int32
	var c, f, g, x, y, z, A, B, C, D, E, F, h, i, j, G int64
	var H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V float64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = o + l1
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = S
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	T = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = T
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9876(m, a+336, a+176, a+160, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	Fn10157(m, a+272, a+112, 210600, 5892936)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn9067(m, a+288, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+288))
	F = int64(*(*uint32)(unsafe.Add(b, uint32(a)+344)))
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if base.I32_wrap_i64(h) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	Fn9085(m, a+256, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	e = base.B2i32(G == 1)
e:
	if h != 1 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_add(U, V)
f:
	if F != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4607182418800017408
	e = 1
	goto e
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn9558(m, a+240, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Fn9166(m, a+192, a+32, 210600, a+16, 5893008, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn6058(m, l0, l1, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 2400
	return
}
func Fn6126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, i, D, l, n, o, E, F int32
	var G, p, f, H, g, j, I, q, r, s, J, K int32
	var h, L, N, O, P, t, u, Q, R, S, T, U, V, W, X, v int64
	var w, x, y, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	z = m.G0
	b = z - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[64])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	ad = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn9881(m, b+208, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9907(m, b+160, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto j
	}
	f = p
k:
	if f == 0 {
		g = p
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[65])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + I
	r = j & 65535
	s = r << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	af = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = 4682161964988760064
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 244960, 3496416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ae)
	goto k
d:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9162(m, b+160, b+64, 245008, 3496488)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, l, c, n, d, A, e, j, B, o, p, q, C int32
	var r, f, D, g, k, E, s, t, u, F, G, H int32
	var h, I, J, K, L, N, O, P, Q, R, S, T, v, w, i, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	n = c + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(n)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	ae = *(*float64)(unsafe.Add(a, uint32(n)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == 7 {
		goto e
	}
	d = l
f:
	if d == 0 {
		e = l
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
g:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + B
	p = j & 65535
	q = p << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	ag = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	r = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Q == 7 {
		goto i
	}
	f = r
j:
	if f == 0 {
		g = r
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
k:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[67])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + E
	t = k & 65535
	u = t << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	ai = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9876(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto m
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2272
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(af)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn9162(m, b+144, b+112, 214592, 3681600)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ah)
	goto j
d:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9162(m, b+144, b+96, 317016, 3681672)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto n
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, j, c, d, C, e, h, D, k, l, n, E int32
	var F, o, f, G, g, i, H, p, q, r, I, J int32
	var K, L, N, O float64
	var P, Q, R, S, s, t, u, v, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, w, x, ad, ae, af, ag, ah, ai int64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
f:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[68])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	L = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = L
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9933(m, b+192, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[69])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	O = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(K)
	goto h
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn9162(m, b+192, b+160, 244920, 3353424)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(N)
	goto l
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9162(m, b+192, b+64, 245008, 3353496)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, l, c, n, d, A, e, j, B, o, p, q, C int32
	var r, f, D, g, k, E, s, t, u, F, G, H int32
	var h, I, J, K, L, N, O, P, Q, R, S, T, v, w, i, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	n = c + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	ae = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == 7 {
		goto e
	}
	d = l
f:
	if d == 0 {
		e = l
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
g:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[70])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + B
	p = j & 65535
	q = p << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	ag = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	r = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Q == 7 {
		goto i
	}
	f = r
j:
	if f == 0 {
		g = r
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
k:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[71])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + E
	t = k & 65535
	u = t << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	ai = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9876(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto m
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2272
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(af)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn9162(m, b+144, b+112, 214592, 3680304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ah)
	goto j
d:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9162(m, b+144, b+96, 317016, 3680376)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto n
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, k, c, d, E, e, i, F, l, n, o, G, H int32
	var p, f, I, g, j, J, q, r, s, K, L int32
	var t, N, O, P, Q, u, v, R, S, T, U, V, W, w, x, h int64
	var y, z, X, Y, Z, aa, A int64
	var ab, ac, ad, ae float64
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
	Fn8678(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[72])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + F
	n = i & 65535
	o = n << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	ac = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9881(m, b+176, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto j
	}
	f = p
k:
	if f == 0 {
		g = p
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[73])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + J
	r = j & 65535
	s = r << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	ae = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ae
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	Fn9933(m, b+176, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ab)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn9162(m, b+176, b+128, 441728, 3776928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ad)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9162(m, b+176, b+80, 441968, 3777000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, h, d, e, p, f, g, q, i, j, k, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	var c, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af float64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = p
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[74])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + q
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ae = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ae
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 72 {
		goto i
	}
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(af))+12))
	if t == 0 {
		goto j
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn10157(m, b+192, b+80, 212544, 2983560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn9881(m, b+208, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
k:
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if z != 9 {
		goto m
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn8798(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = b + 2288
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(ad)
	goto f
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn9162(m, b+160, b+144, 261336, 2983488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn10157(m, b+176, b+128, 212544, 6198504)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9881(m, b+224, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
j:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn8734(m, b+208, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn10157(m, l0, b+16, 46304, 2983632)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, c, z, A, f, B, C, D, e, h, d, E, g int32
	var F, G, H, I, J int32
	var i, j, K, L, N, O, k, l, P, Q, n, o, R, S, T, U int64
	var p, q, V, W, r int64
	var s, t, X, u, v, Y, Z float64
	w = m.G0
	b = w - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	c = Fn10114(m, l1, 2)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(j+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
h:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn7308(m, b+144, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+144))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	e = D + c
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = X
	if uint32(base.I32_wrap_i64(k)) < 3 {
		d = e
		goto i
	}
	h = e
j:
	Fn10056(m, c)
	a = m.M
	d = h
i:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(l+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
f:
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
l:
	Fn10056(m, c)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn10113(m, I+2823, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	m.G0 = b + 2224
	return
a:
	return
b:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	f = A + c
	B = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	h = f
	goto j
g:
	if j == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	z = Fn10003(m, b+96)
	a = m.M
	if z != 0 {
		goto h
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 6 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn9293(m, b+160, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
n:
	p = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9233(m, b+144, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Z
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	goto l
k:
	if l == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	E = Fn10003(m, b+64)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
c:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	goto n
}
func Fn7585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, i, c, d, w, e, g, x, j, k, l int32
	var y, z, n, A, B, C, h, D int32
	var f, E, F, G, H, I, J, K, L, N, O, o, P, Q, R, p int64
	var q, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae float64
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
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn10157(m, b+256, b+160, 97528, 3636816)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	v = Fn10129(m, b+144, 98296, 11)
	a = m.M
	if v == 0 {
		goto e
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[75])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = g & 65535
	l = k << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	ad = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ad
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	h = b + 224
i:
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ae
	o = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+224, b+112, 376, 3636960)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn8763(m, b+192, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = 4687682887749730304
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9218(m, b+208, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = b + 208
	goto i
f:
	d = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn9162(m, b+240, b+128, 245696, 3636888)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, f, p, q, r, s, g, t, u, v int32
	var w, x int32
	var c, y, z, A, B, d, h, C, D, E, F, G, H, I, J, K int64
	var L, N, O, e, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac float64
	i = m.G0
	b = i - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn10157(m, b+336, b+192, 139696, 4769808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	n = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	f = o + l1
	ab = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ab
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+320, b+112, 139696, 4769880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	r = Fn10129(m, b+96, 596568, 6)
	a = m.M
	if r == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	ac = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn10157(m, b+272, b+80, 594416, 4769952)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9870(m, b+256, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if v == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9166(m, b+208, b+16, 594416, b, 4770024, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
}
func Fn7721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, j, c, d, D, e, h, E, k, l, n, F, G int32
	var o, f, H, g, i, I, p, q, r, J, K int32
	var L, N, O, P float64
	var Q, R, S, T, s, t, u, v, U, V, W, X, Y, Z, aa, ab int64
	var w, x, y, z, ac, ad, ae, af int64
	A = m.G0
	b = A - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[76])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + E
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	N = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[77])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + I
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	P = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = 4681596266256269312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(L)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9162(m, b+192, b+144, 277192, 3135336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(O)
	goto k
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn9162(m, b+192, b+64, 245008, 3135408)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, i, J, o, K, L, N, O, p, P, Q, R, c int32
	var q, S, j, r, k, s, T, U, V, d int32
	var e, W, X, Y, Z, aa, l, t, g, u, v, ab, ac, ad, ae, w int64
	var x, af, ag, ah, ai, aj, ak, al, am, y, an, ao, z, ap, aq, A int64
	var n, ar, B, f, as, at, au, C int64
	var av, aw, D, E, h, F float64
	_ = S
	G = m.G0
	b = G - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_wrap_i64(W)
	if uint32(i+-80) < 12 {
		g = e
		goto c
	}
	if i == 72 {
		g = 0
		goto c
	}
	if i == 195 {
		g = 0
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn9115(m, b+304, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10116(m, b+160)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = base.I32_trunc_sat_f64_u(av)
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = l & 4294967295
	if t != 0 {
		goto e
	}
	if o != 0 {
		goto e
	}
	g = l
c:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn9878(m, b+272, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn9878(m, b+240, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	y = g
h:
	if y != 0 {
		goto i
	}
	if p == 0 {
		goto j
	}
i:
	Fn10117(m)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9116(m, b+240, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	A = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	aw = Fn9548(m, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aw
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	B = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if B == n {
		goto k
	}
	D = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	if B != 1 {
		goto m
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		d = q
		goto b
	}
	S = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto n
	}
	h = E
o:
	if base.I32_wrap_i64(f) == 2 {
		goto p
	}
	C = f
q:
	j = base.I32_wrap_i64(C)
	r = j & -129
	if r != 67 {
		goto f
	}
	if j != 1 {
		goto f
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto g
	}
	d = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if d != 0 {
		goto r
	}
	F = float64(1)
s:
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
m:
	m.G0 = c + 32
	m.G0 = b + 2368
	return
a:
	return
e:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn9207(m, b+272, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn9207(m, b+240, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = base.B2i32(t == 0) | base.B2i32(o != 0)
	y = l
	goto h
k:
	D = float64(1)
	goto l
n:
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto o
g:
	s = base.I32_trunc_sat_f64_u(h)
	if s != 0 {
		goto t
	}
	d = 1
	goto b
f:
	k = 0
	if j != 1 {
		d = k
		goto b
	}
	if r != 67 {
		d = k
		goto b
	}
	if base.F64_ne(h, float64(0)) != 0 {
		d = k
		goto b
	}
	goto g
p:
	C = 1
	goto q
t:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U+s)))
	d = base.B2i32(V == T)
	goto b
r:
	F = float64(0)
	goto s
}
func Fn8138(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, u, v, c, w, d, x, y, z, A, e, B, C, D, E int32
	var F, G, H, I int32
	var f, J float64
	var g, K, h, i, L, N, O, P, j, k, l, Q, R, S, n, o int64
	var p, T, U, V, q, r, s, W, X, Y, Z int64
	t = m.G0
	a = t - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+368)) < 131073 {
		goto b
	}
	Fn8678(m, a+368)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = Fn10114(m, l1, 1)
	b = m.M
	w = 0
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	x = Fn10113(m, d+4455, w)
	b = m.M
	f = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = K
	Fn10157(m, a+336, a+192, 376, 4402968)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	e = c + A
	B = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, c)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9136(m, a+304, a+176, a+160, a+144, z)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn10113(m, d+4456, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(D)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	k = 4692563757304381440
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	Fn9430(m, a+304, a+128, a+112, a+96)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, d+4459, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(F)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	o = 4691377521696964608
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	Fn9430(m, a+304, a+80, a+64, a+48)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn10113(m, d+4460, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(H)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	r = 4692566506083450880
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Fn9430(m, a+304, a+32, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		Z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Z
		J = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = J
		m.G0 = a + 2416
		return
	}
a:
	return
}
func Fn8376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, l, c, d, z, e, j, A, n, o, p, B, q int32
	var f, C, g, k, D, r, s, t, E, F, G int32
	var h, H, I, J, K, L, N, O, P, Q, R, u, v, S, T, U int64
	var V, W, X, i, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah float64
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
	Fn8678(m, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 7 {
		goto f
	}
	d = l
g:
	if d == 0 {
		e = l
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[78])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + A
	o = j & 65535
	p = o << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	af = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	q = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto j
	}
	f = q
k:
	if f == 0 {
		g = q
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = C
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[79])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + D
	s = k & 65535
	t = s << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	ah = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ah
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ae)
	goto g
c:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn9162(m, b+176, b+144, 470656, 4249752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ag)
	goto k
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn9162(m, b+176, b+128, 470600, 4249824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, i, c, d, w, e, g, x, j, k, l int32
	var y, z, n, A, B, C, h, D int32
	var f, E, F, G, H, I, J, K, L, N, O, o, P, Q, R, p int64
	var q, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae float64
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
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn10157(m, b+256, b+160, 97528, 2974704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	v = Fn10129(m, b+144, 137248, 7)
	a = m.M
	if v == 0 {
		goto e
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[80])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = g & 65535
	l = k << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	ad = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ad
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	h = b + 224
i:
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ae
	o = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+224, b+112, 376, 2974848)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn8763(m, b+192, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = 4687682887749730304
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9218(m, b+208, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = b + 208
	goto i
f:
	d = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn9162(m, b+240, b+128, 244544, 2974776)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, b, n, Q, h, a0, e, R, a1, w, S, x, T, a2, a3, a4 int32
	var g, a5, c, a6, i, f, U, y, z, V, A, W, X, Y, o, B int32
	var a7, Z, aa, ab, ac, ad, C, ae, a8, af, D, E, ag, F, ah, ai int32
	var aj, p, G, a9, ak, al, am, an, ao, ap, aq, d, ba, j, H, ar int32
	var bb, as, at, au, av, aw, q, ax, r, bc, ay, az, bd, be, bf, bg int32
	var I, aA, k, aB, J, aC, s, bh, K, aD, bi, aE, L, N, aF, O int32
	var aG, aH, aI, t, P, bj, aJ, aK, aL, aM, aN, aO int32
	var bk, bl, aP, l, bm, bn, bo, aQ, aR, bp, aS, bq int64
	var aT, aU, u, aV, br, v, bs, aW, aX, bt, bu, bv, bw, aY float64
	_ = a1
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	n = b + 80
	Q = 32
	h = b + Q
	a0 = m.G0
	e = a0 - Q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if aP == 1 {
		goto e
	}
	aT = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(n))) = aT
	if aP != 1 {
		goto g
	}
	aU = *(*float64)(unsafe.Add(a, uint32(h)))
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	R = Fn10151(m, e+16, e)
	a = m.M
	if R != 2 {
		g = R
		goto a
	}
	a1 = base.B2i32(base.I32_wrap_i64(l) == 2)
	if base.I32_wrap_i64(l) == 2 {
		goto h
	}
	u = aU
i:
	if base.I32_wrap_i64(l) == 2 {
		goto j
	}
	aQ = l
k:
	w = base.I32_wrap_i64(aQ)
	S = w & -129
	if S != 67 {
		goto b
	}
	if w != 1 {
		goto b
	}
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	g = 0
a:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	if g != 0 {
		goto l
	}
	aV = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(n))) = aV
g:
	m.G0 = e + 32
	br = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(br, float64(0)) != 0 {
		aY = float64(59008)
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		goto o
	}
	bs = Fn10011(m, v, 0)
	a = m.M
	aW = bs
p:
	a5 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	i = Fn10049(m, a6, 195)
	a = m.M
	f = c + i
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	aX = base.F64_add(v, aW)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aX
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn8716(m, b+80, b+16)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = base.I32_trunc_sat_f64_u(bt)
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	if z < 1 {
		goto q
	}
	V = 2147483647
	if uint32(y) < uint32(V) {
		goto r
	}
	A = V
s:
	W = U + i
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto t
	}
	Y = X
u:
	o = Y
	B = A
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+o)+4)) = uint8(a7)
	Z = o + 1
	if Z < o {
		goto w
	}
	aa = Z
x:
	ab = B + 1
	if ab < z+A {
		o = aa
		B = ab
		goto v
	}
q:
	ac = z + U
	ad = 0
	if ad < ac {
		goto y
	}
	C = ad
z:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C + ae
	a8 = 32
	*(*uint8)(unsafe.Add(a, uint32(f+C)+4)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aX
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn8717(m, b+80, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+80))
	D = base.I32_trunc_sat_f64_u(bu)
	E = *(*int32)(unsafe.Add(a, uint32(c+D)))
	if E < ae {
		goto A
	}
	ag = 2147483647
	if uint32(D) < uint32(ag) {
		goto B
	}
	F = ag
C:
	ah = af + i
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto D
	}
	aj = ai
E:
	p = aj
	G = F
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(a9)
	ak = p + 1
	if ak < p {
		goto G
	}
	al = ak
H:
	am = G + 1
	if am < E+F {
		p = al
		G = am
		goto F
	}
A:
	an = E + af
	ao = 0
	if ao < an {
		goto I
	}
	ap = ao
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	aq = b + 64
	d = b + 80
	ba = m.G0
	j = ba - 32
	m.G0 = j
	bv = Fn10011(m, v, j)
	a = m.M
	H = base.I32_trunc_sat_f64_s(base.F64_div(bv, float64(60000)))
	if H < 0 {
		goto K
	}
	ar = 43
L:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ar)
	bb = 10272
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(bb)
	as = H >> 31
	at = H ^ as - as
	au = 60
	av = base.I32_div_u_s(at, au)
	aw = base.I32_rem_u_s(av, int32(100))
	q = 10
	ax = base.I32_div_u_s(aw, q)
	r = 48
	bc = ax | r
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bc)
	ay = at - av*au
	az = base.I32_div_u_s(ay&255, q)
	bd = az | r
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bd)
	be = aw - ax*q | r
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(be)
	bf = ay - az*q | r
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bg != 0 {
		goto M
	}
	I = 33554813
N:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aA != 0 {
		goto O
	}
	s = 7
d:
	bh = 41
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(bh)
	m.G0 = j + 32
	K = s + 1
	aD = Fn10121(m, K)
	a = m.M
	if K == 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, bi+aD+4, d, K)
P:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+64))
	L = base.I32_trunc_sat_f64_u(bw)
	N = *(*int32)(unsafe.Add(a, uint32(c+L)))
	if N < 1 {
		goto Q
	}
	aF = 2147483647
	if uint32(L) < uint32(aF) {
		goto R
	}
	O = aF
S:
	aG = aE + i
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto T
	}
	aI = aH
U:
	t = aI
	P = O
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+P))))
	*(*uint8)(unsafe.Add(a, uint32(c+t)+4)) = uint8(bj)
	aJ = t + 1
	if aJ < t {
		goto W
	}
	aK = aJ
X:
	aL = P + 1
	if aL < N+O {
		t = aK
		P = aL
		goto V
	}
Q:
	aM = N + aE
	aN = 0
	if aN < aM {
		goto Y
	}
	aO = aN
Z:
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	aY = base.F64_convert_i32_u(i)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 128
	return
e:
	aT = float64(1)
	goto f
h:
	u = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	goto i
c:
	T = base.I32_trunc_sat_f64_u(u)
	if T != 0 {
		goto aa
	}
	g = 1
	goto a
b:
	x = 0
	if w != 1 {
		g = x
		goto a
	}
	if S != 67 {
		g = x
		goto a
	}
	if base.F64_ne(u, float64(0)) != 0 {
		g = x
		goto a
	}
	goto c
j:
	aQ = 1
	goto k
aa:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+T)))
	g = base.B2i32(a4 == a2)
	goto a
l:
	aV = float64(0)
	goto m
o:
	aW = float64(0)
	goto p
r:
	A = y
	goto s
t:
	Y = W
	goto u
w:
	aa = 2147483647
	goto x
y:
	C = ac
	goto z
B:
	F = D
	goto C
D:
	aj = ah
	goto E
G:
	al = 2147483647
	goto H
I:
	ap = an
	goto J
K:
	ar = 45
	goto L
O:
	k = 7
	aB = aA
ab:
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(aB)
	J = k + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I+k+-6))))
	if aC == 0 {
		s = J
		goto d
	}
	if uint32(k) < 45 {
		k = J
		aB = aC
		goto ab
	}
	s = J
	goto d
M:
	I = j
	goto N
R:
	O = L
	goto S
T:
	aI = aG
	goto U
W:
	aK = 2147483647
	goto X
Y:
	aO = aM
	goto Z
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, au, av, b, j, c, e, A, aw, ax, ay, B, C, D, E, F int32
	var r, az, aA, aB, G, H, aC, h, I, aD, J, aE, aF, K, s, aG int32
	var aH, k, o, f, t, L, aI, aJ, aK, aL, aM, aN, N, aO, u, O int32
	var v, p, q, aP, P, aQ, Q, aR, aS, R, aT, S, T, aU, U, V int32
	var aV, aW, aX, W, X, Y, aY, d, l, Z, aa, ab, aZ, a0, ac, ad int32
	var ae, a1, a2, af, w, ag, ah, n, ai, aj, a3, ak, a4, a5, a6, al int32
	var am, a7, an, ao, a8, a9, ba, ap, bb, bc, x, bd, be, bf, y, bg int32
	var bh, aq, bi, bj, bk, g int32
	var bl, bm, bn, i, bo, bp float64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, ar, bA, bB, as, bC, bD int64
	var at, bE, bF int64
	_, _ = aw, aJ
	z = l3
	au = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(bl)
	e = j + c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&16 == au {
		B = A
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ax + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	B = ay
i:
	if B&2 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C|128 != 195 {
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(bm)
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto j
	}
	F = E
k:
	r = j + F
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az < 1 {
		goto c
	}
	if C == 67 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	G = aA
m:
	if 9 < uint32(G+-48) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 1
c:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if H != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	X = aC
o:
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	Y = 1
	aY = Fn9158(m, b+16, X+Y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d + Y
	l = j + aY + d*20
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ab = base.I32_trunc_sat_f64_s(i)
p:
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(z)
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bo))+4)))
	if a0&40 != 8 {
		goto q
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	ac = b + 80
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(b)))
	ae = ad + base.I32_trunc_sat_f64_u(bp)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if a1&40 != 8 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ad + a2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(af)+19)))
	ag = int32(int64(af) + int64(int32(20)<<(uint(w)%32)))
	ah = l2
r:
	n = ah & int32(int64(int32(2)<<(uint(w)%32))+int64(int32(-1)))
	if int32(1)<<(uint(w)%32) < 32769 {
		goto s
	}
	ai = 2
	aj = ag + int32(uint32(n)>>(uint(ai)%32))*20 + n<<(uint(ai)%32)&12
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d + 1
f:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(ac))) = at
q:
	if uint32(base.I32_wrap_i64(as)) < 3 {
		g = d
		goto a
	}
	if c == 0 {
		g = d
		goto a
	}
	a6 = 0
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	if al == a6 {
		g = d
		goto a
	}
	am = int32(uint32(c) >> 4)
	if uint32(c) < uint32(al) {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[85]))
	an = int32(uint32(c) >> 5)
	ao = a7 + an&134217472 + an&224
	bE = *(*int64)(unsafe.Add(a, uint32(ao)))
	bF = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if bE&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(bF^-1) == 0 {
		goto u
	}
t:
	a8 = *(*int32)(unsafe.Add(a, _consts[86]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>9)))) = uint8(a9)
u:
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ba+am))))
	if ap == 7 {
		g = d
		goto a
	}
	if ap == 246 {
		g = d
		goto a
	}
	bb = 7
	bc = *(*int32)(unsafe.Add(a, _consts[87]))
	x = int32(uint32(c) >> 13)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+x))))
	switch bd + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
d:
	g = d
a:
	m.G0 = b + 96
	return g
j:
	F = D
	goto k
l:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	G = aB
	goto m
n:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if 63 < uint32(h) {
		goto x
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	I = Fn9314(m, H, b+64, l2, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto y
	}
	if I != 0 {
		bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
		J = h + 1
		aE = Fn9158(m, b+48, J)
		a = m.M
		aF = 0
		*(*uint8)(unsafe.Add(a, uint32(j+aE+h+h<<3&448))) = uint8(aF)
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
		g = h
		goto a
	}
x:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	K = b + 80
	s = b + 32
	aG = 0
	aH = m.G0
	k = aH - 16
	m.G0 = k
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(s)))
	f = base.I32_trunc_sat_f64_u(bn)
	t = o + f
	L = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if L == aG {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aI&16 == 0 {
		goto z
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aK + 1
z:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[88]))
	aN = *(*int32)(unsafe.Add(a, uint32(o+aM+L*24)+8))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	bw = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bx
	aO = Fn9161(m, k)
	a = m.M
	if N == aL {
		goto A
	}
	u = aN
	O = N
	v = aO
B:
	p = o + v
	q = o + u
	aP = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	P = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(q+P)))
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aQ
	Q = 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+Q))))
	*(*uint8)(unsafe.Add(a, uint32(p+Q))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q+17))))
	*(*uint8)(unsafe.Add(a, uint32(p+18))) = uint8(aS)
	R = O + -1
	if R != 0 {
		u = u + P
		O = R
		v = v + 20
		goto B
	}
A:
	if f == 0 {
		goto b
	}
	aT = 0
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S == aT {
		goto b
	}
	T = int32(uint32(f) >> 4)
	if uint32(f) < uint32(S) {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, _consts[85]))
	U = int32(uint32(f) >> 5)
	V = aU + U&134217472 + U&224
	by = *(*int64)(unsafe.Add(a, uint32(V)))
	bz = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if by&(int64(1)<<(uint(base.I64_extend_i32_u(T))%64))&(bz^-1) == 0 {
		goto D
	}
C:
	aV = *(*int32)(unsafe.Add(a, _consts[86]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(f)>>9)))) = uint8(aW)
D:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aX+T))))
	if W == 7 {
		goto b
	}
	if W == 246 {
		goto b
	}
	Fn10053(m, f, 7)
	a = m.M
b:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(K))) = ar
	m.G0 = k + 16
	X = h
	goto o
y:
	return 0
e:
	if base.F64_lt(i, float64(0)) != 0 {
		goto E
	}
	Z = 2147483647
F:
	if base.F64_ne(i, i) != 0 {
		goto G
	}
	aa = Z
H:
	ab = aa
	goto p
E:
	Z = -2147483648
	goto F
G:
	aa = 0
	goto H
I:
	a5 = d + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(a5)
	goto f
g:
	ah = n + 1
	goto r
s:
	ak = ag + n>>3*20 + n<<1&14
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if a4 == 0 {
		goto I
	}
	goto g
h:
	bk = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>4)))) = uint8(bb)
	goto d
w:
	if c&8191 != 0 {
		goto d
	}
	goto h
v:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[89]))
	y = bf + x*12
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bg&8 == be {
		aq = x
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = bh
J:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bj = base.I32_rem_u_s(c-aq<<13, bi)
	if bj == 0 {
		goto h
	}
	goto d
	goto d
}
func Fn9166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aM, b, aN, aO, aP, d, c, e, n, H, s, I, J, K, L, aQ int32
	var N, O, aR, P, Q, aS, aT, aU, R, aV, aW, t, aX, aY, aZ, u int32
	var a0, a1, S, a2, a3, a4, a5, v, w, a6, a7, T, a8, h, a9, U int32
	var V, ba, W, X, Y, bb, bc, bd, Z, be, aa, ab, bf, bg, bh, ac int32
	var f, ad, ae, i, af, ag, ah, x, ai, g, y, aj, ak, al, am, an int32
	var z, j, A, ao, ap, aq, ar, B, o, k, as, at, au, C, D, av int32
	var aw, ax, ay, az, E, p, aA, aB, bi, aC, q, F, bj, aD, G, aE int32
	var aF, l, aG, aH, r, aI, aJ, bk int32
	var bl, bm, bn, bo float64
	var aK, bp, bq, br, bs, aL, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE int64
	aM = m.G0
	b = aM - 80
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aO
b:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(l2)
	ad = *(*int32)(unsafe.Add(a, uint32(f+l4)+64))
	if ad != 0 {
		aJ = ad
		goto i
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	ae = b + 48
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	af = i + l4
	ag = *(*int32)(unsafe.Add(a, uint32(af)+64))
	if ag != 0 {
		aI = ag
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ah == 5 {
		r = 0
		goto e
	}
	bo = *(*float64)(unsafe.Add(a, uint32(ae)))
	x = base.I32_trunc_sat_f64_u(bo)
	ai = 2147483647
	if uint32(x) < uint32(ai) {
		goto k
	}
	g = ai
l:
	y = *(*int32)(unsafe.Add(a, uint32(i+x)))
	if ah != 67 {
		goto m
	}
	aj = 1
	ak = y << (uint(aj) % 32)
	if aj <= ak {
		goto n
	}
	l = 374761393
d:
	aG = (int32(uint32(l)>>15) ^ l) * -2048144777
	aH = (int32(uint32(aG)>>13) ^ aG) * -1028477379
	r = int32(uint32(aH)>>16) ^ aH
e:
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = r
	aI = r
j:
	aJ = aI
i:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9035(m, l0, b+32, b+16, b, aJ, l4, l5)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto o
	}
f:
	m.G0 = b + 80
	return
h:
	aP = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bl)
	if c == aP {
		f = d
		goto b
	}
	e = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if n == 0 {
		f = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d+l4+n<<2&28)))
	if int32(uint32(s)>>16) != n {
		goto p
	}
	I = d + H
	J = s & 65535
	K = 3
	L = J << (uint(K) % 32)
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(I+L+s&65528+8))) = bm
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < uint32(K) {
		goto a
	}
	aQ = 0
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	if N == aQ {
		goto a
	}
	O = int32(uint32(c) >> 4)
	if uint32(c) < uint32(N) {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[85]))
	P = int32(uint32(c) >> 5)
	Q = aR + P&134217472 + P&224
	bp = *(*int64)(unsafe.Add(a, uint32(Q)))
	bq = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(O))%64))&(bq^-1) == 0 {
		goto r
	}
q:
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(c)>>9)))) = uint8(aT)
r:
	aU = *(*int32)(unsafe.Add(a, _consts[51]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aU+O))))
	if R == 7 {
		goto a
	}
	if R == 246 {
		goto a
	}
	aV = 7
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
	t = int32(uint32(c) >> 13)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+t))))
	switch aX + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
a:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto f
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[82]))
	v = l4 + 20
u:
	w = d + v
	a6 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if a6 != n {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if a7 == a5 {
		goto w
	}
v:
	T = v + 12
	if l4+44 <= T {
		f = d
		goto b
	}
	v = T
	goto u
g:
	a4 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(c)>>4)))) = uint8(aV)
	goto a
t:
	if c&8191 != 0 {
		goto a
	}
	goto g
s:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	u = aZ + t*12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if a0&8 == aY {
		S = t
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	S = a1
x:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a3 = base.I32_rem_u_s(c-S<<13, a2)
	if a3 == 0 {
		goto g
	}
	goto a
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a8 != 0 {
		f = d
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(a9&65535) <= uint32(h) {
		f = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+U)+4)))
	if base.B2i32(U == V)|int32(uint32(ba&16)>>4) == V {
		f = d
		goto b
	}
	W = d + H
	X = 3
	Y = h << (uint(X) % 32)
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(W+Y+h&65528+8))) = bn
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(W+h+Y&524224))) = uint8(aL)
	bb = h + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bc)
	if uint32(base.I32_wrap_i64(aL)) < uint32(X) {
		goto c
	}
	if c == 0 {
		goto c
	}
	bd = 0
	Z = *(*int32)(unsafe.Add(a, _consts[84]))
	if Z == bd {
		goto c
	}
	if uint32(c) < uint32(Z) {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, _consts[85]))
	aa = int32(uint32(c) >> 5)
	ab = be + aa&134217472 + aa&224
	bt = *(*int64)(unsafe.Add(a, uint32(ab)))
	bu = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if bt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bu^-1) == 0 {
		goto z
	}
y:
	bf = *(*int32)(unsafe.Add(a, _consts[86]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(c)>>9)))) = uint8(bg)
z:
	bh = *(*int32)(unsafe.Add(a, _consts[51]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(c)>>4)))))
	if ac == 7 {
		goto c
	}
	if ac == 246 {
		goto c
	}
	Fn10053(m, c, 7)
	a = m.M
c:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto f
k:
	g = x
	goto l
m:
	E = g + y
	if y < 4 {
		q = g
		F = 374761393
		goto A
	}
	p = g
	aA = 374761393
B:
	aB = p + 4
	bi = *(*int32)(unsafe.Add(a, uint32(i+4+p)))
	aC = base.I32_rotl(bi*-1028477379+aA, int32(17)) * 668265263
	if p+8 <= E {
		p = aB
		aA = aC
		goto B
	}
	q = aB
	F = aC
A:
	if E == q {
		G = F
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+q)+4))
	aD = -1
	G = base.I32_rotl(bj&int32(int64(aD<<(uint((E-q)<<3)%32))^int64(aD))*-1028477379+F, int32(17)) * 668265263
C:
	aE = (int32(uint32(G)>>15) ^ G) * -2048144777
	aF = (int32(uint32(aE)>>13) ^ aE) * -1028477379
	r = int32(uint32(aF)>>16) ^ aF
	goto e
n:
	al = g + ak
	am = 0
	an = am
	z = am
	j = g + 2
	A = 374761393
D:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i+j+2))))
	ap = int32(int64(ao&255<<(uint(z)%32)) | int64(an))
	aq = z + 8
	if aq != 32 {
		B = ap
		o = aq
		k = A
		goto E
	}
	ar = 0
	B = ar
	o = ar
	k = base.I32_rotl(ap*-1028477379+A, int32(17)) * 668265263
E:
	as = int32(uint32(ao) >> 8)
	if as == 0 {
		C = B
		D = o
		goto F
	}
	at = int32(int64(as<<(uint(o)%32)) | int64(B))
	au = o + 8
	if au == 32 {
		goto G
	}
	C = at
	D = au
F:
	if al <= j {
		goto H
	}
	ax = C
	ay = D
	az = k
I:
	an = ax
	z = ay
	j = j + 2
	A = az
	goto D
H:
	if D == 0 {
		l = k
		goto d
	}
	l = base.I32_rotl(C*-1028477379+k, int32(17)) * 668265263
	goto d
G:
	av = base.I32_rotl(at*-1028477379+k, int32(17)) * 668265263
	aw = 0
	if j < al {
		ax = aw
		ay = aw
		az = av
		goto I
	}
	l = av
	goto d
o:
	return
}
func Fn9287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, r, Z, aa, h, ab, A, i, B, C, D, ac, d, f, ad int32
	var ae, af, s, ag, E, t, j, ah, ai, F, aj, ak, al, am, G, H int32
	var u, k, an, ao, ap, I, aq, e, g, ar, as, at, v, au, J, w int32
	var l, av, aw, K, ax, ay, az, aA, n, L, N, x, y, O, aB, P int32
	var aC, aD, o, p, Q, q, z, aE, aF, aG, R, aH, S int32
	var aI, aJ, aK float64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, T, aU, aV, aW, aX, U, aY int64
	var aZ, a0, a1, c, V, W, X, a2, a3, a4, a5 int64
	_, _, _, _, _, _ = ae, aj, am, as, ax, aA
	Y = m.G0
	b = Y - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto k
	}
	if r == 67 {
		goto l
	}
	if r != 0 {
		goto f
	}
	Fn10017(m, 42, 47232)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = o + base.I32_trunc_sat_f64_u(aK)
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q < 1 {
		goto m
	}
	q = 0
	z = o
n:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aE) <= uint32(q) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aF) <= uint32(q) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = *(*int64)(unsafe.Add(a, uint32(z+aG)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9233(m, b+48, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	S = q + 1
	if Q != S {
		q = S
		z = z + 8
		goto n
	}
m:
	m.G0 = b + 80
	return
p:
	Fn10017(m, 42, 47232)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aC
	goto b
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL&4294967167 != 67 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
r:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aR
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 195 {
		o = h
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = h + base.I32_trunc_sat_f64_u(aJ)
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	B = i << 1
	C = B + 6
	if uint32(C) < 8193 {
		goto s
	}
	D = 67
	ac = m.G0
	d = ac - 32
	m.G0 = d
	f = C
g:
	ad = *(*int32)(unsafe.Add(a, _consts[84]))
	if ad != 0 {
		goto t
	}
	Fn10023(m)
	a = m.M
	goto g
k:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto p
	}
	goto f
a:
	return
q:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	Fn9072(m, b+64, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto r
e:
	L = h + n
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	if i == 0 {
		goto u
	}
	N = 4
	x = L + N
	y = A + N
	O = i
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aB)
	P = O + -1
	if P != 0 {
		x = x + 2
		y = y + 1
		O = P
		goto v
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(n)
	o = h
	goto b
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+13)>>3))+uint32(_consts[90]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[48]))))
	u = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if uint32(an) <= uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = k + H
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = 67
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(k)>>4)))) = uint8(ap)
	n = k
	goto e
x:
	n = F
	goto e
y:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aV = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aV) >> 20)
	al = *(*int32)(unsafe.Add(a, _consts[93]))
	am = Fn9991(m, al, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = j + E
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
t:
	ae = 0
	aS = *(*int64)(unsafe.Add(a, _consts[94]))
	aT = *(*int64)(unsafe.Add(a, _consts[95]))
	T = aS + aT
	aU = Fn10050(m)
	a = m.M
	if T < aU {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, T)
	a = m.M
A:
	if !(uint32(f) < 8193) {
		af = Fn10052(m, f, D)
		a = m.M
		F = af
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[90]))))
	ag = Fn10048(m, s)
	a = m.M
	if ag == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[48]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	if uint32(ah) <= uint32(j) {
		f = E
		goto g
	}
	goto z
w:
	I = 67
	aq = m.G0
	e = aq - 32
	m.G0 = e
	g = H
i:
	ar = *(*int32)(unsafe.Add(a, _consts[84]))
	if ar != 0 {
		goto B
	}
	Fn10023(m)
	a = m.M
	goto i
C:
	n = K
	goto e
D:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aZ = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aZ) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[93]))
	aA = Fn9991(m, az, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))) = l + J
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l)>>4)))) = uint8(I)
	K = l
	goto j
B:
	as = 0
	aW = *(*int64)(unsafe.Add(a, _consts[94]))
	aX = *(*int64)(unsafe.Add(a, _consts[95]))
	U = aW + aX
	aY = Fn10050(m)
	a = m.M
	if U < aY {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, U)
	a = m.M
F:
	if !(uint32(g) < 8193) {
		at = Fn10052(m, g, I)
		a = m.M
		K = at
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[90]))))
	au = Fn10048(m, v)
	a = m.M
	if au == 0 {
		goto D
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[48]))))
	w = v * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	if uint32(av) <= uint32(l) {
		g = J
		goto i
	}
	goto E
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	goto d
o:
	if c&4398046511104 != 0 {
		R = b + 48
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
}
func Fn9567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, aK, aL, T, aM, aN, aO, aP, U, aQ, aR, aS, aT, V, aU, aV int64
	var aW, aX, W, aY, aZ int64
	var B, C, c, a0, X, d, Y, e float64
	var Z, aa, b, D, ab, ac, ad, ae, f, af, ag, g, a1, s, E, a2 int32
	var ah, t, ai, aj, a3, h, n, a4, a5, a6, F, a7, ak, G, u, a8 int32
	var a9, al, ba, bb, bc, bd, am, an, be, i, o, bf, bg, bh, H, bi int32
	var ao, I, v, bj, bk, ap, bl, bm, bn, bo, aq, ar, J, w, bp, bq int32
	var br, as, bs, j, p, bt, bu, bv, K, bw, at, L, x, bx, by, au int32
	var bz, bA, bB, bC, k, N, av, aw, y, O, bD, ax, ay, az, aA, aB int32
	var aC, aD, P, z, bE, bF, bG, aE, bH, l, q, bI, bJ, bK, Q, bL int32
	var aF, R, A, bM, bN, aG, bO, bP, bQ, bR, r, aH, aI, aJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a1, a5, ba, bd, bg, bl, bo, bu, bz, bC, bJ, bO, bR
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.F64_sub(B, C)
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	b = base.I32_trunc_sat_f64_s(c)
p:
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(a0)
	ab = 2147483647
	if uint32(D) < uint32(ab) {
		goto q
	}
	ac = ab
r:
	X = base.F64_convert_i32_u(ac)
	d = base.F64_add(base.F64_add(B, B), X)
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	f = base.I32_trunc_sat_f64_s(d)
s:
	Y = base.F64_add(C, C)
	e = base.F64_add(Y, X)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	g = base.I32_trunc_sat_f64_s(e)
t:
	a1 = base.B2i32(f <= g)
	if f <= g {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	E = g
u:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+4+E))))
	if 255 < uint32(a2) {
		goto v
	}
	ah = E + 2
	if f <= ah {
		goto f
	}
	E = ah
	goto u
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	Z = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	aa = Z
z:
	b = aa
	goto p
w:
	Z = -2147483648
	goto x
y:
	aa = 0
	goto z
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	ad = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	ae = ad
D:
	f = ae
	goto s
q:
	ac = D
	goto r
A:
	ad = -2147483648
	goto B
C:
	ae = 0
	goto D
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	af = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	ag = af
H:
	g = ag
	goto t
E:
	af = -2147483648
	goto F
G:
	ag = 0
	goto H
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	if b < 1 {
		goto g
	}
	if t == 0 {
		goto g
	}
	aH = 4
	base.MemoryCopy(m, s+r+aH, s+base.I32_trunc_sat_f64_u(base.F64_add(Y, base.F64_convert_i32_u(D+aH))), t)
g:
	aI = 0
	if aI < b {
		goto I
	}
	aJ = aI
J:
	*(*int32)(unsafe.Add(a, uint32(s+r))) = aJ
	return
K:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[90]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[48]))))
	P = aC * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	if uint32(bE) <= uint32(z) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49]))) = z + aD
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	bG = 67
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(z)>>4)))) = uint8(bG)
	r = z
	goto a
f:
	am = b + 6
	if uint32(am) < 8193 {
		goto M
	}
	an = 195
	be = m.G0
	i = be - 32
	m.G0 = i
	o = am
h:
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	if bf != 0 {
		goto N
	}
	Fn10023(m)
	a = m.M
	goto h
v:
	t = b << 1
	ai = t + 6
	if uint32(ai) < 8193 {
		goto K
	}
	aj = 67
	a3 = m.G0
	h = a3 - 32
	m.G0 = h
	n = ai
i:
	a4 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a4 != 0 {
		goto O
	}
	Fn10023(m)
	a = m.M
	goto i
P:
	r = al
	goto a
Q:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aN = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(aN) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[93]))
	bd = Fn9991(m, bc, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49]))) = u + ak
	a9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(u)>>4)))) = uint8(aj)
	al = u
	goto j
O:
	a5 = 0
	aK = *(*int64)(unsafe.Add(a, _consts[94]))
	aL = *(*int64)(unsafe.Add(a, _consts[95]))
	T = aK + aL
	aM = Fn10050(m)
	a = m.M
	if T < aM {
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, T)
	a = m.M
S:
	if !(uint32(n) < 8193) {
		a6 = Fn10052(m, n, aj)
		a = m.M
		al = a6
		goto j
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[90]))))
	a7 = Fn10048(m, F)
	a = m.M
	if a7 == 0 {
		goto Q
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[48]))))
	G = F * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	if uint32(a8) <= uint32(u) {
		n = ak
		goto i
	}
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if f <= g {
		goto T
	}
	av = 2147483647
	if uint32(k) < uint32(av) {
		goto U
	}
	aw = av
V:
	y = aw
	O = g
W:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(N+4+O))))
	*(*uint8)(unsafe.Add(a, uint32(N+y)+4)) = uint8(bD)
	ax = y + 1
	if ax < y {
		goto X
	}
	ay = ax
Y:
	az = O + 2
	if az < f {
		y = ay
		O = az
		goto W
	}
T:
	aA = 0
	if aA < b {
		goto Z
	}
	aB = aA
aa:
	*(*int32)(unsafe.Add(a, uint32(N+k))) = aB
	return
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[90]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[48]))))
	J = aq * 12
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	if uint32(bp) <= uint32(w) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = w + ar
	bq = *(*int32)(unsafe.Add(a, _consts[51]))
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(w)>>4)))) = uint8(br)
	k = w
	goto b
ac:
	k = ap
	goto b
ad:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	aR = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(aR) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[93]))
	bo = Fn9991(m, bn, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))) = v + ao
	bk = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(v)>>4)))) = uint8(an)
	ap = v
	goto k
N:
	bg = 0
	aO = *(*int64)(unsafe.Add(a, _consts[94]))
	aP = *(*int64)(unsafe.Add(a, _consts[95]))
	U = aO + aP
	aQ = Fn10050(m)
	a = m.M
	if U < aQ {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, U)
	a = m.M
af:
	if !(uint32(o) < 8193) {
		bh = Fn10052(m, o, an)
		a = m.M
		ap = bh
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[90]))))
	bi = Fn10048(m, H)
	a = m.M
	if bi == 0 {
		goto ad
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[48]))))
	I = H * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	if uint32(bj) <= uint32(v) {
		o = ao
		goto h
	}
	goto ae
ab:
	as = 195
	bs = m.G0
	j = bs - 32
	m.G0 = j
	p = ar
l:
	bt = *(*int32)(unsafe.Add(a, _consts[84]))
	if bt != 0 {
		goto ag
	}
	Fn10023(m)
	a = m.M
	goto l
ah:
	k = au
	goto b
ai:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bA
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	aV = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(aV) >> 20)
	bB = *(*int32)(unsafe.Add(a, _consts[93]))
	bC = Fn9991(m, bB, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49]))) = x + at
	by = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(x)>>4)))) = uint8(as)
	au = x
	goto m
ag:
	bu = 0
	aS = *(*int64)(unsafe.Add(a, _consts[94]))
	aT = *(*int64)(unsafe.Add(a, _consts[95]))
	V = aS + aT
	aU = Fn10050(m)
	a = m.M
	if V < aU {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, V)
	a = m.M
ak:
	if !(uint32(p) < 8193) {
		bv = Fn10052(m, p, as)
		a = m.M
		au = bv
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[90]))))
	bw = Fn10048(m, K)
	a = m.M
	if bw == 0 {
		goto ai
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[48]))))
	L = K * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	if uint32(bx) <= uint32(x) {
		p = at
		goto l
	}
	goto aj
U:
	aw = k
	goto V
X:
	ay = 2147483647
	goto Y
Z:
	aB = b
	goto aa
L:
	aE = 67
	bH = m.G0
	l = bH - 32
	m.G0 = l
	q = aD
n:
	bI = *(*int32)(unsafe.Add(a, _consts[84]))
	if bI != 0 {
		goto al
	}
	Fn10023(m)
	a = m.M
	goto n
am:
	r = aG
	goto a
an:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	aZ = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(aZ) >> 20)
	bQ = *(*int32)(unsafe.Add(a, _consts[93]))
	bR = Fn9991(m, bQ, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49]))) = A + aF
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(A)>>4)))) = uint8(aE)
	aG = A
	goto o
al:
	bJ = 0
	aW = *(*int64)(unsafe.Add(a, _consts[94]))
	aX = *(*int64)(unsafe.Add(a, _consts[95]))
	W = aW + aX
	aY = Fn10050(m)
	a = m.M
	if W < aY {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, W)
	a = m.M
ap:
	if !(uint32(q) < 8193) {
		bK = Fn10052(m, q, aE)
		a = m.M
		aG = bK
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[90]))))
	bL = Fn10048(m, Q)
	a = m.M
	if bL == 0 {
		goto an
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[48]))))
	R = Q * 12
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	if uint32(bM) <= uint32(A) {
		q = aF
		goto n
	}
	goto ao
I:
	aJ = b
	goto J
}
func Fn9698(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, d, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, e, f, S, T, U, V, g, h, W, X int64
	var i, j float64
	k = m.G0
	a = k - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+336)) < 131073 {
		goto c
	}
	Fn8678(m, a+336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = z
	Fn10157(m, a+304, a+192, 1140976, 6344520)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	Fn9691(m, a+320, a+176)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+240, a+160, 1110312, 6344592)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = E
	if 1 < uint64(d+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+304))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn10157(m, a+240, a+96, 1110288, 6344736)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn10157(m, a+272, a+80, 1110392, 6344808)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	Fn9694(m, a+256, a+64, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	W = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Fn9878(m, l0, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = a + 2384
	return
a:
	return
b:
	H = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	Fn10157(m, a+288, a+128, 1110312, 6344664)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn9769(m, l0, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
e:
	if d == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	r = Fn10003(m, a+144)
	b = m.M
	if r == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn8954(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1236776, 6359648)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn8972(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9231(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1236808, 6360656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9205(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn8857(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1236760, 6360728)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn8815(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9566(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1236944, 6362168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9531(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9614(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1237000, 6362888)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9203(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9615(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = Fn9991(m, v, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+272, b+144, 1237032, 6363032)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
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
	Fn9875(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9204(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 10033 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, c, b, j, w, k, l, x, n, o, y, z, A, B, C int32
	var D, d, E, F, G, e, H, I, p, J, K, L, N, O, P, q int32
	var r, Q, s, t, R, S, T, u, U, V, f, W, X, Y, g, Z int32
	var aa, v, ab, ac, ad int32
	var ae, af, ag, ah int64
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l0
	if l2 != 0 {
		goto f
	}
	c = 12
g:
	b = *(*int32)(unsafe.Add(a, uint32(i+c)))
	if b != 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	j = 8
j:
	*(*int32)(unsafe.Add(a, uint32(i+j))) = l1
b:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O+l0+c))) = l1
	if l0 == N {
		goto a
	}
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q == P {
		goto a
	}
	r = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(q) {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	s = int32(uint32(l0) >> 5)
	t = Q + s&134217472 + s&224
	ag = *(*int64)(unsafe.Add(a, uint32(t)))
	ah = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(r))%64))&(ah^-1) == 0 {
		goto l
	}
k:
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l0)>>9)))) = uint8(S)
l:
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T+r))))
	if u == 32 {
		goto a
	}
	if u == 246 {
		goto a
	}
	U = 32
	V = *(*int32)(unsafe.Add(a, _consts[87]))
	f = int32(uint32(l0) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+f))))
	switch W + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(h+b)+24)) = l1
	w = 0
	k = *(*int32)(unsafe.Add(a, _consts[84]))
	if k == w {
		goto b
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	n = int32(uint32(b) >> 5)
	o = x + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(af^-1) == 0 {
		goto p
	}
o:
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(b)>>9)))) = uint8(z)
p:
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	d = int32(uint32(b) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	switch E + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	goto b
f:
	c = 20
	goto g
i:
	j = 16
	goto j
d:
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(b)>>4)))) = uint8(C)
	goto c
r:
	if b&8191 != 0 {
		goto c
	}
	goto d
q:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	e = G + d*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if H&8 == F {
		p = d
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = I
s:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	K = base.I32_rem_u_s(b-p<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l0)>>4)))) = uint8(U)
	goto a
n:
	if l0&8191 != 0 {
		goto a
	}
	goto e
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	g = Y + f*12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if Z&8 == X {
		v = f
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = aa
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ac = base.I32_rem_u_s(l0-v<<13, ab)
	if ac == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn17965(m *base.Module, l0 float64) float64 {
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
			x = Fn17955(m, l0, g)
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
