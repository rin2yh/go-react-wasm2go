package p305

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p304"
	"math"
	"unsafe"
)

func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, g, h, c, z, i, A, B, C, j, D, E, F int32
	var G, H, I, J float64
	var k, K, e, l, d, n, o, L, N, p, q, O, r, s, f, t int64
	var u, v, P, Q, R, S, T, U int64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 2)
	a = m.M
	c = g + h
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = g + z
	G = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = G
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn10157(m, b+304, b+176, 129072, 2723496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	l = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	n = 4681715013512069120
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	o = 4681721610581835776
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn9933(m, b+336, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = H
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto c
	}
	Fn10056(m, h)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	j = g + C
	I = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = I
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn10157(m, b+224, b+80, 129072, 2723568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	t = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto d
	}
	Fn10056(m, h)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2400
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto f
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, e, w, x int32
	var c, y, z, f, A, B, C, D, E, F, G, H, g, h, I, J int64
	var i, d, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var j, k, Y float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn522(m, b+2352, l1, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(f+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	e = v + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	Y = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9933(m, b+256, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2368
	return
a:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+288, b+176, 127160, 3787224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+272, b+160, 97528, 3787296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	t = Fn10129(m, b+144, 104040, 13)
	a = m.M
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto c
f:
	if f == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	q = Fn10003(m, b+192)
	a = m.M
	if q == 0 {
		goto b
	}
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto c
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, g, d, h, i, t, u, v, w, x, y, z, A int32
	var B, C int32
	var j, k, l, D, c, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, n, o, S, T, U, V, e, f, W, X, Y, Z, p int64
	var aa, ab float64
	q = m.G0
	a = q - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+368)) < 131073 {
		goto b
	}
	Fn8678(m, a+368)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	j = 37
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	d = g + l1
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(h)
	i = g + h
	k = int64(*(*uint8)(unsafe.Add(b, uint32(i)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	aa = *(*float64)(unsafe.Add(b, uint32(i)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(l1)
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	ab = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	Fn9870(m, a+352, a+208, a+192, a+176)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	Fn10157(m, a+320, a+160, 214592, 4113528)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	Fn10157(m, a+304, a+144, 129200, 4113600)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	Fn10157(m, a+288, a+128, 128032, 4113672)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+344))
	if x != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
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
	O = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	Fn9166(m, a+272, a+112, 128032, a+96, 4113744, 1)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	o = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = o
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	Fn9900(m, a+336, a+80, a+64)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	Fn10157(m, a+224, a+48, 435256, 4113816)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	Fn9870(m, a+224, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	m.G0 = a + 2416
	return
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 368, 3814656)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 444056, 3814512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 444072, 3814584)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, h, z, A, B, C, i, c, d, D, e, g int32
	var E, j, k, l, F, G int32
	var H, I, f, J, K, L, N, O, n, P, Q, R, S, T, U, V int64
	var W, o, p, q, r, X, Y, Z, aa, ab, ac, ad, ae, s int64
	var af, t, u, ag, ah float64
	v = m.G0
	b = v - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn10157(m, b+208, b+144, 127208, 4019784)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	if f == 0 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	h = base.I32_trunc_sat_f64_u(af)
	if f != 7 {
		goto g
	}
	if h == 0 {
		goto b
	}
g:
	if base.I32_wrap_i64(f) != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(A)
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(n+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2288
	return
a:
	return
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn9872(m, b+192, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	goto i
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto k
	}
	d = i
l:
	if d == 0 {
		e = i
		goto m
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
m:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + E
	k = g & 65535
	l = k << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	ah = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ah
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9924(m, b+176, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	if n == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	C = Fn10003(m, b+112)
	a = m.M
	if C == 0 {
		goto b
	}
	goto d
k:
	d = base.I32_trunc_sat_f64_u(ag)
	goto l
e:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9162(m, b+176, b+96, 451456, 4019856)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681955256802738176
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 185120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2171544, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 105048, 2790960)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 368, 2791032)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, h, t, u, v, w, x, e, y int32
	var z, i, A, B, C, D, E int32
	var F, G float64
	var j, H, I, J, k, l, K, L, N, O, f, P, Q, R, S, T int64
	var U, V, n, W, X, Y, Z, aa, ab, ac, o int64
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
	g = 2
	Fn9120(m, b+256, g)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = c + base.I32_trunc_sat_f64_u(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if h != 0 {
		goto c
	}
	t = Fn10115(m, 177640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9394(m, b+224, b+160, 2162976, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9304(m, b+224, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9166(m, b+224, b+80, 177664, b+64, 2758632, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	Fn9120(m, b+224, 2)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	G = *(*float64)(unsafe.Add(a, uint32(b)+256))
	e = c + base.I32_trunc_sat_f64_u(G)
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4684275501215252480
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if i != 0 {
		goto f
	}
	A = Fn10115(m, 177712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(A)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9394(m, b+224, b+48, 2163048, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	if T == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+224, b+16, 177664, b, 2758704, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto g
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681762292512063488
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 188656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2175216, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 102240, 2805720)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2805792)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var I, J, o, f, K, g, i, L, p, q, r, N, O, P int32
	var Q, R, s, t, S, T float64
	var U, V, W, X, u, v, Y, Z, w, aa, ab, ac, ad, x, ae, af int64
	var ag, ah, y, z, ai, aj, ak, al, A int64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+160)) < 131073 {
		goto d
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
i:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	R = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9881(m, b+112, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(w+-1) {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+112))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
l:
	o = 0
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + L
	q = i & 65535
	r = q << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	T = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = T
p:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9881(m, b+128, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto q
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
c:
	m.G0 = b + 2208
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(Q)
	goto h
e:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9162(m, b+128, b+96, 97816, 4135344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto r
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto c
k:
	if w == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	I = Fn10003(m, b+48)
	a = m.M
	if I != 0 {
		goto l
	}
	goto b
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto c
m:
	f = base.I32_trunc_sat_f64_u(S)
	goto n
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9162(m, b+128, b+32, 456824, 4135416)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto p
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto c
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681760093488807936
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 183552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2169888, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 102208, 2784696)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 368, 2784768)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, h, d, e, y, f, g, z, i, j, k, A, B int32
	var C, l, D, E, F, G int32
	var c, H, I, J, K, n, o, L, N, p, O, P, q, Q, R, S int64
	var r, s, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, t, u, ad float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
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
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + z
	j = g & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	ac = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ac
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn9881(m, b+208, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(p+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto b
	}
e:
	l = d + l1
	ad = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn10157(m, b+256, b+96, 376, 3580872)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn8763(m, b+192, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4688548340839743488
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn9218(m, b+240, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9881(m, l0, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	m.G0 = b + 2352
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ab)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn9162(m, b+224, b+160, 308720, 3580800)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto k
j:
	if p == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	C = Fn10003(m, b+112)
	a = m.M
	if C == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681517101419069440
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 179320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2165352, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 98672, 2765760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2765832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682000886535290880
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 195944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2181984, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 105712, 2832936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 368, 2833008)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681658938419052544
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 181504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2167656, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 100736, 2776056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2776128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681945361198088192
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 184416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2170896, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 104904, 2788368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2788440)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, k, y, l, z, A, B, C, n, D, o, E int32
	var F, G, H, I, J, p int32
	var c, K, L, d, N, O, P, e, Q, R, f, q, S, T, U, g int64
	var V, W, X, Y, Z, aa, ab, ac int64
	var h, r, ad, i, j, s, ae, t, af float64
	u = m.G0
	b = u - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn10157(m, b+208, b+112, 430584, 5494920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if d == 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto c
	}
e:
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+l))) = k
	r = base.F64_convert_i32_u(l)
f:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(r))))
	e = 1
	i = base.F64_convert_i32_u(A)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = i
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+144, b+80, 430584, 5494992)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if f != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto d
	}
h:
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+o))) = n
	s = base.F64_convert_i32_u(o)
i:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(s))))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(F)
	g = q
j:
	if base.I32_wrap_i64(e) == 4 {
		goto k
	}
	if g&4294967295 != 4 {
		goto l
	}
k:
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9070(m, l0, 1, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
m:
	m.G0 = b + 2272
	return
a:
	return
n:
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9872(m, b+192, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = P
	i = ad
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	if base.I32_wrap_i64(d) != 72 {
		goto n
	}
	r = h
	goto f
o:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn9872(m, b+160, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	g = U
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	if base.I32_wrap_i64(f) != 72 {
		goto o
	}
	s = j
	goto i
l:
	if e == 1 {
		t = i
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9067(m, b+144, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	t = ae
p:
	if g == 1 {
		p = b + 160
		goto q
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn9067(m, b+128, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = b + 128
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	af = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(t, af)
	goto m
}
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, l, c, d, y, e, h, z, n, o, p, A, B int32
	var q, f, C, g, i, D, r, s, t, E, F, G, H int32
	var I, J, K, L, N, O, j, k, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, u int64
	var aj, ak, al, am float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto f
	}
	d = l
g:
	if d == 0 {
		e = l
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + z
	o = h & 65535
	p = o << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ak = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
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
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + D
	s = i & 65535
	t = s << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	am = *(*float64)(unsafe.Add(a, uint32(r+t+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = am
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn10157(m, b+192, b+48, 268120, 6178416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn10157(m, b+176, b+32, 111736, 6178488)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9887(m, b+160, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9162(m, b+160, b+144, 872224, 6178272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(al)
	goto k
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn9162(m, b+160, b+64, 893128, 6178344)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, c, v, w, g, x, y, z, A int32
	var e, h, B, C, f, i, D, E, F, G, H, I, J, K, j, k int64
	var l, d, n, o, p, L, N, O, P, Q, R int64
	var q, r, S float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(c&-5) < 3 {
		goto c
	}
	if c&-129 == 67 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(h+-1) {
		goto h
	}
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto e
	}
a:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2416
	return
b:
	return
f:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	g = w + l1
	S = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = S
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn9870(m, b+336, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if G&4294967167 != 67 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4692483905272414208
	Fn10143(m, b+304, 3, b+224)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	p = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9118(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn10015(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if c == 6 {
		goto a
	}
	if c == 67 {
		goto a
	}
	if c == 195 {
		goto a
	}
	goto f
e:
	if c == 6 {
		goto a
	}
	if c == 67 {
		goto a
	}
	if c == 195 {
		goto a
	}
	goto f
h:
	if h == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	v = Fn10003(m, b+144)
	a = m.M
	if v != 0 {
		goto a
	}
	goto e
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9072(m, b+272, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, j, c, d, w, e, i, x, k, l, n, y, z int32
	var A, B, C, f, g, o, p, D, E, F int32
	var h, G, H, I, J, q, K, L, N, O, P, Q, R, S, T, U int64
	var V, r, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, s int64
	var ah, ai, aj float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
g:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + x
	l = i & 65535
	n = l << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	ai = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	if base.I32_wrap_i64(q) != 72 {
		goto i
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aj))+12))
	if z == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+240, b+96, 111680, 3075864)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2320
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ah)
	goto f
d:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn9162(m, b+208, b+176, 97064, 3075792)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+224, b+160, 111680, 6200016)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	f = Fn10049(m, C, 72)
	a = m.M
	g = c + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	o = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn10109(m, f, p, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(f)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn9301(m, b+208, b+o, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, c, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E float64
	var d, F, G, e, H, f, I, g, J, h, K, L, N, O, P, i int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	j = m.G0
	a = j - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	c = n + l1
	y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = y
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	F = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = F
	Fn10157(m, a+448, a+224, 316048, 4902288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = z
	G = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = G
	A = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = A
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	H = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+400, a+208, 624312, 4902360)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = B
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	I = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	Fn10157(m, a+368, a+192, 599480, 4902432)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = C
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	J = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	Fn10157(m, a+336, a+176, 459608, 4902504)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = D
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn10157(m, a+304, a+160, 597000, 4902576)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn10157(m, a+288, a+144, 596928, 4902648)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Fn10157(m, a+272, a+128, 263232, 4902720)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = E
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	Fn10157(m, a+240, a+112, 128032, 4902792)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	R = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	Fn5535(m, l0, w, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, x, y, z int32
	var A, h, i, B, j, k, C float64
	var d, l, D, E, F, n, G, H, o, e, I, J, K, L, N, g int64
	var O, P, Q, f, p, R, S, T, U, V, W, X, Y, Z int64
	q = m.G0
	b = q - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = A
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn9870(m, b+320, b+192, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(n+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+320))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	if 1 < uint64(g+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto c
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2400
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	B = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = B
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn9870(m, b+240, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	goto e
g:
	if n == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	v = Fn10003(m, b+144)
	a = m.M
	if v != 0 {
		goto e
	}
	goto b
c:
	C = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9870(m, b+304, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	if g == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	x = Fn10003(m, b+80)
	a = m.M
	if x != 0 {
		goto f
	}
	goto c
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto j
}
func Fn3281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, p, q, r, s, t, u, d, e, g int32
	var h, v, w, x, y int32
	var c, z, A, B, C, D, E, F, G, H, I, J, K, L, N, i int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad float64
	j = m.G0
	b = j - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 72 {
		goto d
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ad))+12))
	if p == o {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn10157(m, b+304, b+128, 111680, 4405128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10157(m, b+288, b+112, 3152, 4405200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2384
	return
a:
	return
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn10157(m, b+272, b+208, 111680, 6248904)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn10157(m, b+256, b+192, 3152, 6248976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn10157(m, b+320, b+48, 3152, 4405272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	d = Fn10049(m, u, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn9301(m, b+240, b+g, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var I, o, f, J, g, i, K, p, q, r, L, N int32
	var O, P, Q, R, S, T, s, t, u, v, U, V, w, W, X, Y int64
	var Z, aa, ab, x, y, ac, ad int64
	var ae, af, z, A, ag, ah float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	af = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(w+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
l:
	o = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
o:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[22])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + K
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	ah = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9881(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
p:
	m.G0 = b + 2256
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ae)
	goto h
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+160, b+112, 267832, 3379920)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto p
k:
	if w == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	I = Fn10003(m, b+48)
	a = m.M
	if I != 0 {
		goto l
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(ag)
	goto n
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9162(m, b+160, b+32, 293472, 3379992)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, f, u, v, w, x, d int32
	var e, g, h, y, z, A int32
	var c, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, j int64
	var af float64
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Fn10157(m, b+336, b+224, 214592, 3708312)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	Fn10157(m, b+320, b+208, 131160, 3708384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	q = Fn10129(m, b+192, 123944, 6)
	a = m.M
	if q == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	Fn10157(m, b+304, b+176, 431136, 3708456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if s != 72 {
		goto d
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(b)+304))
	u = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(af))+12))
	if u == t {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+288, b+96, 111680, 3708528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9870(m, b+256, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2400
	return
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn10157(m, b+272, b+160, 111680, 6213768)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	d = Fn10049(m, x, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(d)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9301(m, b+256, b+g, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, i, d, g, e, z, f, h, A, j, k int32
	var l, B, C, D, n, E, F, G int32
	var c, o, p, H, I, J, K, L, q, N, O, P, Q, R, r, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, s int64
	var ad, ae, t, af, ag float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == c {
		goto f
	}
	if o != 7 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto c
	}
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	y = Fn10129(m, b+112, 308888, 20)
	a = m.M
	if y == 0 {
		goto h
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	t = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = t
	if q == 7 {
		goto i
	}
	e = i
j:
	if e == 0 {
		f = i
		goto k
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
k:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + A
	k = h & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	af = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = af
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(d+C)))
	n = d + D
	ag = *(*float64)(unsafe.Add(a, uint32(n)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ag
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn10157(m, b+176, b+80, 303080, 3560352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn10157(m, b+160, b+64, 127912, 3560424)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn10157(m, b+144, b+128, 97528, 3560208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ae
	goto g
i:
	e = base.I32_trunc_sat_f64_u(t)
	goto j
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn9162(m, b+144, b+96, 245448, 3560280)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, n, c, e, C, f, j, D, o, p, q, E, r int32
	var s, g, F, h, k, G, t, u, v, H, I, w, J, K, L, N int32
	var d, O, P, Q, R, i, S, T, U, V, W, x, y, X, Y, Z int64
	var aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, l float64
	z = m.G0
	b = z - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = C
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[24])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + D
	p = j & 65535
	q = p << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	ah = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ah
k:
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	if i == 0 {
		goto e
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = base.I32_trunc_sat_f64_u(ai)
	if i != 7 {
		goto l
	}
	if r == 0 {
		goto e
	}
l:
	s = 0
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = F
o:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + G
	u = k & 65535
	v = u << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ak
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) != 195 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if ab != 1 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ge(l, float64(0)) == 0 {
		goto b
	}
	w = c + r
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(l, base.F64_convert_i32_s(J)) == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(l))+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
g:
	m.G0 = b + 2224
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ag)
	goto i
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn9162(m, b+112, b+96, 45304, 3013152)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
e:
	Fn10017(m, 42, 97192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(aj)
	goto n
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9162(m, b+112, b+80, 264768, 3013224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
b:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9869(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, h, i, e, d, j, r, s, t, u, v, w, x int32
	var y, z, A int32
	var f, k, l, c, B, C, D, E, n, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, g, S, T, U, V, W, X int64
	var Y, Z, aa, ab float64
	_ = r
	o = m.G0
	b = o - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 3
	e = Fn10114(m, l1, i)
	a = m.M
	d = h + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Y
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(i) {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = Z
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	r = Fn10113(m, j+4430, e)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn4098(m, b+256, b+192, s, b+176, b+160, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aa
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn4101(m, b+256, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn9551(m, b+304, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn10113(m, j+4433, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(w)
	ab = *(*float64)(unsafe.Add(a, uint32(b)+304))
	x = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ab))+12))
	if x == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+272, b+96, 167048, 4395480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9870(m, b+256, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2384
	return
a:
	return
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9190(m, b+256, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, j, c, d, E, e, h, F, k, l, n, G int32
	var H, o, f, I, g, i, J, p, q, r, K, L int32
	var N, O, P, Q, R, S, s, t, u, v, T, U, V, W, X, Y int64
	var Z, aa, w, x, y, z, ab, ac, ad, ae int64
	var af, ag, ah, ai float64
	A = m.G0
	b = A - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9907(m, b+224, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
h:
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
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	ag = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9876(m, b+208, b+128, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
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
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	ai = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = 4681615507709755392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(af)
	goto g
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn9162(m, b+208, b+144, 277192, 3121440)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ah)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn9162(m, b+208, b+64, 245008, 3121512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[29])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 127912, 3940224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 444056, 3940080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3940152)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, p, O int64
	var P, Q int64
	var R, S, T float64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(T)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872544)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+128, b+16, 2584752, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+128, b+96, 872200, 5927856)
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
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, d, r, s, t, u, v, w, x, y, z int32
	var A int32
	var c, e, B, C, D, f, g, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, h, i, X, Y, Z, aa, j int64
	var ab, k float64
	l = m.G0
	b = l - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if p != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = q + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ab = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	Fn10157(m, b+304, b+224, 376, 2965488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	Fn8763(m, b+272, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	g = 4687655399959035904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn9218(m, b+288, b+192, b+176, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn9933(m, b+240, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn10157(m, b+320, b+64, 127048, 2965560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn10157(m, b+240, b+48, 97528, 2965632)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	y = Fn10129(m, b+32, 98232, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	if y != 0 {
		goto d
	}
	k = float64(1)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	if v != 0 {
		goto f
	}
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	k = float64(0)
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9166(m, b+240, b+16, 133880, b, 2965704, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2384
	return
}
func Fn4485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, f, v, w, x, y, z int32
	var d, A, B, C, D, e, g, E, F, G, H, I, J, K, L, h int64
	var i, j, c, k, l, n, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y float64
	o = m.G0
	b = o - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch r {
	case 0:
		goto d
	default:
	case 2:
		goto b
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	s = Fn10129(m, b+192, 509032, 6)
	a = m.M
	if s != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	t = Fn10129(m, b+176, 509048, 4)
	a = m.M
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	Y = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = Y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn9870(m, b+384, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if H&4294967167 != 67 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
g:
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4692489127952646144
	Fn10143(m, b+352, 3, b+272)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9118(m, b+256, b+64, b+48, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn10015(m, b)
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
b:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn10004(m, l0, b+160, b+144)
	a = m.M
i:
	m.G0 = b + 2464
	return
d:
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto b
	}
	goto e
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn9072(m, b+320, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var o, f, D, g, i, E, p, q, r, F, G, H int32
	var s, I, J, K, L, t, u, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v int64
	var aj, ak, al, am float64
	w = m.G0
	b = w - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	ak = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ak
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + E
	q = i & 65535
	r = q << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	am = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10157(m, b+192, b+64, 268120, 6030672)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn9162(m, b+176, b+160, 872224, 6030528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(al)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9162(m, b+176, b+80, 885096, 6030600)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, n, c, e, D, f, i, E, o, p, q, F, G int32
	var r, g, H, h, j, I, s, t, u, J, K, L int32
	var d, N, O, P, Q, v, w, R, S, T, U, V, k, W, X, Y int64
	var x, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, y, z, l float64
	A = m.G0
	b = A - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto g
	}
	e = n
h:
	if e == 0 {
		f = n
		goto i
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = D
i:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + E
	p = i & 65535
	q = p << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	ae = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ae
j:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn10157(m, b+144, b+64, 222240, 3784056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto k
	}
	g = r
l:
	if g == 0 {
		h = r
		goto m
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = H
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[36])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + I
	t = j & 65535
	u = t << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ah
n:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	if 1 < uint64(k+-1) {
		goto o
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+128))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
p:
	l = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	if S != x {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ag, l)
f:
	m.G0 = b + 2224
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(ad)
	goto h
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9162(m, b+96, b+80, 441576, 3783984)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(af)
	goto l
e:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9162(m, b+96, b+48, 441560, 3784128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
b:
	l = float64(0)
	goto q
o:
	if k == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	K = Fn10003(m, b+32)
	a = m.M
	if K != 0 {
		goto p
	}
	goto b
r:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9558(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var o, f, D, g, i, E, p, q, r, F, G, H int32
	var s, I, J, K, L, t, u, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v int64
	var aj, ak, al, am float64
	w = m.G0
	b = w - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[37])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	ak = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ak
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + E
	q = i & 65535
	r = q << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	am = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10157(m, b+192, b+64, 268120, 6030456)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn9162(m, b+176, b+160, 872176, 6030312)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(al)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9162(m, b+176, b+80, 885096, 6030384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[39])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 111736, 3812640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 444056, 3812496)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3812568)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, k, c, e, A, f, i, B, l, n, o, C, p int32
	var g, D, h, j, E, q, r, s, F, G, H, I int32
	var d, J, K, L, N, O, P, Q, R, S, T, t, u, v, w, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah float64
	x = m.G0
	b = x - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	af = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto j
	}
	g = p
k:
	if g == 0 {
		h = p
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = D
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + E
	r = j & 65535
	s = r << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+192, b+96, 435528, 4245792)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = 4689836418711683072
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9870(m, b+176, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ae)
	goto g
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9162(m, b+160, b+128, 469920, 4245648)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ag)
	goto k
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+160, b+112, 469824, 4245720)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var I, o, f, J, g, i, K, p, q, r, L, N int32
	var s, O, P, Q, R, t, u, S, T, U, V, v, W, X, Y, Z int64
	var aa, ab, w, x, ac, ad, ae, af, ag, ah, y int64
	var ai, aj, z, A, ak, al float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto h
	}
	d = j
i:
	if d == 0 {
		e = j
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
j:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aj
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(v+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
e:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2272
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ai)
	goto i
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9162(m, b+176, b+144, 264544, 3082344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
b:
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[44])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + K
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = al
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
l:
	if v == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	I = Fn10003(m, b+80)
	a = m.M
	if I != 0 {
		goto e
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(ak)
	goto n
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn9162(m, b+176, b+64, 227976, 3082416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, e, f, q, r, s, t, u, g, d int32
	var v, h, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, i, X, Y, Z, aa, ab int64
	var ac, ad, ae float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn10157(m, b+304, b+192, 139696, 4758864)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	o = Fn10129(m, b+176, 102208, 10)
	a = m.M
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ac = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	if o == p {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn10157(m, b+272, b+160, 635040, 4758936)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+272, b+96, 635040, 4759008)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn10157(m, b+256, b+80, 594416, 4759080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = 2
	Fn9120(m, b+240, g)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(ae)
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693371692192366592
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if h != 0 {
		goto e
	}
	w = Fn10115(m, 635056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(w)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	Fn9394(m, b+224, b+16, 2387256, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto f
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w, x int32
	var c, g, y, z, A, B, C, h, D, e, E, F, G, H, i, I int64
	var J, j, f, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, k, l, ab float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == c {
		goto d
	}
	if g != 7 {
		goto f
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto d
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+288, b+176, 214592, 3681096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Z
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn10157(m, b+272, b+160, 317016, 3681168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	aa = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(i+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2368
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ab
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn9876(m, b+208, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	goto b
g:
	if i == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	u = Fn10003(m, b+96)
	a = m.M
	if u == 0 {
		goto b
	}
	goto e
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto i
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u, v, w, x, y, z, A int32
	var B, d int32
	var e, C, D, E, F, G, H, I, J, K, f, L, N, g, O, h int64
	var i, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, ab int64
	var ac, k, l, ad, ae float64
	n = m.G0
	b = n - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn10157(m, b+272, b+192, 183536, 6006912)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+256, b+176, 111736, 6006984)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	Fn9886(m, b+224, b+160, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(f+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
	d = l2
c:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2352
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ad = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn10157(m, b+208, b+112, 316048, 6007704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn5529(m, b+240, w, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn10157(m, b+288, b+64, 183536, 6007776)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn5675(m, b+208, z, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn9901(m, b+208, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = b + 240
	goto c
e:
	if f == 0 {
		d = l2
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	u = Fn10003(m, b+128)
	a = m.M
	if u == 0 {
		d = l2
		goto c
	}
	goto b
	goto b
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, e, r, s, t, u, v, w int32
	var x, f int32
	var c, y, z, A, B, C, D, E, F, G, H, g, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var h, Z, aa, ab, d float64
	i = m.G0
	a = i - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+336)) < 131073 {
		goto c
	}
	Fn8678(m, a+336)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	Fn10157(m, a+320, a+176, 139696, 5173224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	h = float64(0)
	n = Fn10129(m, a+160, 595872, 11)
	b = m.M
	if n == 0 {
		d = h
		goto b
	}
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	Fn10157(m, a+304, a+144, 594416, 5173296)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	Fn10157(m, a+288, a+128, 183536, 5173368)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	Fn10157(m, a+192, a+112, 268120, 5173440)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if g == 0 {
		d = h
		goto b
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+192))
	e = base.B2i32(g != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	if e == 1 {
		goto e
	}
	d = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2384
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	Fn10157(m, a+272, a+96, 594416, 5173512)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	Fn10157(m, a+256, a+80, 183536, 5173584)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	Fn10157(m, a+240, a+64, 268120, 5173656)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Q
	Fn10157(m, a+224, a+48, 244576, 5173728)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	Fn10157(m, a+208, a+32, 128040, 5173800)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if T != 1 {
		goto d
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if U != 1 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(b, uint32(l2)))
	ab = *(*float64)(unsafe.Add(b, uint32(a)+208))
	f = base.F64_ge(aa, ab)
f:
	d = base.F64_convert_i32_u(f)
	goto b
d:
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	w = Fn10149(m, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = base.B2i32(uint32(w) < 2)
	goto f
}
func Fn5934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, c, f, y, z, A, B, h, d, C, i, D int32
	var E int32
	var e, F, G, j, k, H, I, l, n, J, K, L, N, O, o, P int64
	var Q, R, S, p, q, g, T, U int64
	var r, V, s, W, X, Y, t float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = r
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(f)
	if f == 4 {
		goto e
	}
	if f == 1 {
		s = r
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn9067(m, b+2304, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	s = V
f:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+552)) = base.F64_add(s, float64(-5))
c:
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	X = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = X
	if n&127 != 67 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = K
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	o = base.I64_extend_i32_u(h)
	t = *(*float64)(unsafe.Add(a, uint32(c)+552))
	if o&127 != 67 {
		goto i
	}
	d = -32
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if C != base.I32_trunc_sat_f64_u(t) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = 0
k:
	i = d + 4
	if i != 0 {
		d = i
		goto j
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = o & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = t
	if h&127 != 67 {
		goto l
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4693146910783963136
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn10143(m, b+208, 5, b+96)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn5927(m, l0, l1, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	j = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn9070(m, b+2304, 1, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+552)) = W
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn9072(m, b+2304, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn9072(m, b+176, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A int32
	var c, e, B, C, f, D, E, F, G, g, H, I, d, J, K, L int64
	var h, N, O, i, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, j int64
	var af, k, l, n, o, ag float64
	p = m.G0
	b = p - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+208)) < 131073 {
		goto e
	}
	Fn8678(m, b+208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if e == c {
		goto b
	}
	if e != 7 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto b
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn10157(m, b+192, b+144, 129600, 2761152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(f+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
i:
	H = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn10157(m, b+160, b+112, 128088, 2761224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	if 1 < uint64(d+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto f
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn10157(m, b+176, b+80, 129600, 2761296)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9933(m, b+160, b+64, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
c:
	m.G0 = b + 2256
	return
a:
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto c
h:
	if f == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	t = Fn10003(m, b+128)
	a = m.M
	if t != 0 {
		goto i
	}
	goto b
l:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
f:
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if h == 0 {
		goto m
	}
	if h != 7 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto d
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto n
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
j:
	if d == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	w = Fn10003(m, b+96)
	a = m.M
	if w == 0 {
		goto d
	}
	goto f
n:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto c
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto c
}
func Fn6040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, k, c, e, A, f, i, B, l, n, o, C, p int32
	var g, D, h, j, E, q, r, s, F, G, H, I int32
	var d, J, K, L, N, O, P, Q, R, S, T, t, u, v, w, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah float64
	x = m.G0
	b = x - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	af = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto j
	}
	g = p
k:
	if g == 0 {
		h = p
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = D
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[49])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + E
	r = j & 65535
	s = r << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+192, b+96, 435528, 4245576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = 4689832020665171968
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9870(m, b+176, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ae)
	goto g
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9162(m, b+160, b+128, 469920, 4245432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ag)
	goto k
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+160, b+112, 469824, 4245504)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var I, o, f, J, g, i, K, p, q, r, L, N int32
	var O, P, Q, R, S, T, s, t, u, v, U, V, w, W, X, Y int64
	var Z, aa, ab, x, y, ac, ad int64
	var ae, af, z, A, ag, ah float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	af = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(w+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
l:
	o = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
o:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[51])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + K
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	ah = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9881(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
p:
	m.G0 = b + 2256
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ae)
	goto h
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+160, b+112, 267832, 3379776)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto p
k:
	if w == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	I = Fn10003(m, b+48)
	a = m.M
	if I != 0 {
		goto l
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(ag)
	goto n
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9162(m, b+160, b+32, 293424, 3379848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, e, u, v, g, f, w, x, d, y int32
	var z, A int32
	var c, B, C, D, E, h, F, i, G, H, j, I, J, K, L, N int64
	var O, P, Q, R, S, k, T, U, V, W, X int64
	var Y, l, n, Z float64
	o = m.G0
	b = o - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn10157(m, b+304, b+176, 183536, 5215416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn10157(m, b+288, b+160, 593888, 5215488)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	e = t + l1
	Y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Y
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	l = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn10157(m, b+256, b+144, 183536, 5215560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn10157(m, b+240, b+128, 593888, 5215632)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	n = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if i != 1 {
		goto e
	}
	d = base.B2i32(j == 1) & base.F64_eq(l, n)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn10157(m, b+224, b+48, 430584, 5216136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10157(m, b+192, b+32, 430584, 5216208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn6680(m, l0, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
e:
	g = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(i)
	if f&-129 != 67 {
		goto f
	}
	if g&-129 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
		w = Fn10130(m, b+80, b+64)
		a = m.M
		d = w
		goto b
	}
f:
	if f != g {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
	if f == 4 {
		N = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
		x = Fn10146(m, b+112, b+96)
		a = m.M
		d = base.B2i32(x == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var F, o, f, G, g, i, H, p, q, r, I, J, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, t, u, v, w, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn10157(m, b+176, b+112, 127912, 3870456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[53])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 443768, 3870384)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn9162(m, b+160, b+48, 444056, 3870528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, h, c, z, e, d, i, A, j, f, B, k int32
	var C, D, E, F, G, H, l, n, I, J int32
	var o, K, L, p, N, O, P, q, r, Q, R, S, T, U, V, W int64
	var X, s, g, Y, t, u int64
	var Z, aa, ab float64
	_ = y
	v = m.G0
	b = v - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	c = Fn10114(m, l1, 3)
	a = m.M
	z = Fn10113(m, h+4740, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + e
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(z)
	Fn10056(m, c)
	a = m.M
	A = Fn10113(m, h+4742, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(A)
	Fn10056(m, c)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	j = 2
	Fn9120(m, b+224, j)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = e + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 537016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9394(m, b+176, b+128, 2327280, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9304(m, b+176, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, h+4744, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn9166(m, b+240, b+48, 6328, b+32, 4466328, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	n = e + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3744)))
	aa = *(*float64)(unsafe.Add(a, uint32(n)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9881(m, b+176, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ab
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, h, c, z, e, d, i, A, j, f, B, k int32
	var C, D, E, F, G, H, l, n, I, J int32
	var o, K, L, p, N, O, P, q, r, Q, R, S, T, U, V, W int64
	var X, s, g, Y, t, u int64
	var Z, aa, ab float64
	_ = y
	v = m.G0
	b = v - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	c = Fn10114(m, l1, 3)
	a = m.M
	z = Fn10113(m, h+4684, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + e
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(z)
	Fn10056(m, c)
	a = m.M
	A = Fn10113(m, h+4686, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(A)
	Fn10056(m, c)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	j = 2
	Fn9120(m, b+224, j)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = e + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 534816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9394(m, b+176, b+128, 2324760, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9304(m, b+176, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, h+4688, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn9166(m, b+240, b+48, 6328, b+32, 4456248, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	n = e + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3632)))
	aa = *(*float64)(unsafe.Add(a, uint32(n)+3624))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9881(m, b+176, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ab
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, e, q, f, r, s, t, u, v, g int32
	var d, w, h, x, y int32
	var c, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, i, Y, Z, aa, ab, ac int64
	var ad, ae, af float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn10157(m, b+304, b+192, 139696, 4772688)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	o = Fn10129(m, b+176, 102208, 10)
	a = m.M
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	f = e + q
	D = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	ad = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	if o == p {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+272, b+160, 635040, 4772760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn10157(m, b+272, b+96, 635040, 4772832)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn10157(m, b+256, b+80, 594416, 4772904)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+224))
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = 2
	Fn9120(m, b+240, g)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(af)
	w = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693371692192366592
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if h != 0 {
		goto e
	}
	x = Fn10115(m, 635320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(x)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9394(m, b+224, b+16, 2387472, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto f
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x int32
	var c, d, e, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, f, g, T, U, V, W, X, Y, Z int64
	var aa, ab, ac int64
	var ad float64
	h = m.G0
	a = h - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	d = 4683471483337441280
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	Fn9900(m, a+320, a+208, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if l != 72 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	ad = *(*float64)(unsafe.Add(b, uint32(a)+320))
	p = *(*int32)(unsafe.Add(b, uint32(o+base.I32_trunc_sat_f64_u(ad))+12))
	if p == n {
		goto d
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	Fn10157(m, a+272, a+128, 212544, 4045128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	Fn9881(m, a+288, a+112, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = J
f:
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	Fn10157(m, a+224, a+64, 453800, 4045200)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = U
	Fn9881(m, a+224, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = W
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn10004(m, l0, a+16, a)
	b = m.M
h:
	m.G0 = a + 2384
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+256, a+176, 212544, 6228024)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	Fn9881(m, a+304, a+160, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	G = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn8734(m, a+288, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
	goto h
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, j, C, D, k, l, E, F, G, H, n, I int32
	var J, K, f, L, g int32
	var o, N, O, e, P, p, q, Q, R, S, T, U, V, W, r, X int64
	var Y int64
	var c, s, t, u, v, Z, h, aa, w, x, i, d float64
	_ = C
	y = m.G0
	b = y - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	B = Fn10129(m, b+80, 125840, 8)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto i
	}
	if e != 1 {
		goto j
	}
	j = base.F64_eq(c, float64(96))
	if j == 0 {
		goto k
	}
	if j != 0 {
		goto l
	}
	s = float64(0)
m:
	d = s
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2192
	return
c:
	return
i:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	L = Fn10129(m, b, 125856, 6)
	a = m.M
	if L != 0 {
		goto n
	}
	i = float64(39)
o:
	if e != 1 {
		goto p
	}
	g = base.F64_eq(c, i)
e:
	d = base.F64_convert_i32_u(g)
	goto a
f:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if P != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_add(Z, float64(1))
r:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 195 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if S != 1 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ge(h, float64(0)) == 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = H + base.I32_trunc_sat_f64_u(aa)
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(h, base.F64_convert_i32_s(I)) == G {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(h))+4)))
	x = base.F64_convert_i32_u(J)
s:
	f = base.F64_eq(x, float64(123))
g:
	d = base.F64_convert_i32_u(f)
	goto a
h:
	if base.I32_wrap_i64(e) != 1 {
		d = float64(0)
		goto a
	}
	l = base.I32_trunc_sat_f64_u(c)
	if l == 36 {
		goto f
	}
	if l == 36 {
		goto t
	}
	v = float64(0)
u:
	d = v
	goto a
k:
	k = base.F64_eq(c, float64(36))
	if k != 0 {
		goto f
	}
	if k != 0 {
		goto v
	}
	u = float64(0)
w:
	d = u
	goto a
j:
	C = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto h
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(c) == 96)
	if D == 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(c) == 96 {
		goto x
	}
	t = float64(0)
y:
	d = t
	goto a
l:
	s = float64(1)
	goto m
x:
	t = float64(1)
	goto y
v:
	u = float64(1)
	goto w
t:
	v = float64(1)
	goto u
q:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn9558(m, b+128, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto r
z:
	if base.I32_wrap_i64(r) != 1 {
		f = 0
		goto g
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(w) == 123)
	goto g
b:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn9869(m, b+96, b+32, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if r != 1 {
		goto z
	}
	x = w
	goto s
n:
	i = float64(34)
	goto o
p:
	if base.I32_wrap_i64(e) != 1 {
		g = 0
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(i))
	goto e
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, o, p, q, g, r, s, t, u, v, w int32
	var x, y int32
	var c, z, A, e, h, B, C, D, E, d, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V int64
	var i, W float64
	j = m.G0
	b = j - 4368
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+272) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	if uint32(f) <= uint32(b+2320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+2320)) < 131073 {
		goto c
	}
	Fn8678(m, b+2320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn10157(m, b+2320, b+144, 437944, 3758208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if e == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if e != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 4368
	return
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = q + l1
	W = *(*float64)(unsafe.Add(a, uint32(g)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = W
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn10157(m, b+224, b+128, 436208, 3758280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2320) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+2320)) < 131073 {
		goto e
	}
	Fn8678(m, b+2320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn10157(m, b+208, b+112, 437928, 3758352)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9870(m, b+192, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9166(m, b+176, b+48, 437944, b+32, 3758424, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	goto g
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto i
}
func Fn7395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, E, k, c, d, F, e, i, G, l, n int32
	var o, H, p, f, g, I, h, j, J, q, r, s, K, L int32
	var t, u, v, N, O, w, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var x, y, aj, ak, al, am float64
	z = m.G0
	b = z - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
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
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9906(m, b+160, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(w+-1) {
		goto h
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+160))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
d:
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto i
	}
	g = p
j:
	if g == 0 {
		h = p
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = I
k:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	q = f + J
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	am = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = am
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
l:
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9881(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9907(m, b+128, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto m
	}
	d = k
n:
	if d == 0 {
		e = k
		goto o
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
o:
	if e == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[58])))
	if int32(uint32(i)>>16) != e {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + G
	n = i & 65535
	o = n << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ak
p:
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	goto l
h:
	if w == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	D = Fn10003(m, b+80)
	a = m.M
	if D == 0 {
		goto d
	}
	goto c
m:
	d = base.I32_trunc_sat_f64_u(aj)
	goto n
g:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn9162(m, b+128, b+48, 304880, 3486264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
i:
	g = base.I32_trunc_sat_f64_u(al)
	goto j
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn9162(m, b+128, b+32, 304912, 3486336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, k, c, d, F, e, i, G, l, n, o, H, I int32
	var J, p, f, K, g, j, L, q, r, s, N, O int32
	var h, P, Q, R, S, t, u, v, w, T, U, x, V, W, X, Y int64
	var Z, aa, y, z, ab, ac, ad, ae int64
	var af, ag, A, B, ah, ai float64
	C = m.G0
	b = C - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
j:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + G
	n = i & 65535
	o = n << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	ag = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(x+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
e:
	m.G0 = b + 2240
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(af)
	goto i
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9162(m, b+144, b+112, 264544, 3081768)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
b:
	p = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + L
	r = j & 65535
	s = r << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	ai = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9881(m, b+144, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto e
l:
	if x == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	J = Fn10003(m, b+48)
	a = m.M
	if J != 0 {
		goto e
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(ah)
	goto n
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn9162(m, b+144, b+32, 267952, 3081840)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[61])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4687790090133438464
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[62])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 172984, 3859584)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 444072, 3859440)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3859512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, e, J, K, f, g, L, N, O, P, Q int64
	var R, S, T, U, V, h, i, j, W, X, k, Y, l, n, Z, aa int64
	var ab, ac, c int64
	var o, p, q, r, ad, ae, af, d float64
	s = m.G0
	b = s - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn9878(m, b+256, b+208, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	Fn8030(m, b+2320, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(e+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn9878(m, b+2320, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn8033(m, b+2320, b, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(j+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = ac
	d = af
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
j:
	m.G0 = b + 2336
	return
a:
	return
c:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn8035(m, l0, l1, b+144, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
h:
	if e == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	x = Fn10003(m, b+160)
	a = m.M
	if x == 0 {
		goto d
	}
	goto c
e:
	k = 1
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Y != k {
		goto k
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = k
	d = base.F64_add(ad, float64(1))
	goto g
i:
	if j == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	B = Fn10003(m, b+32)
	a = m.M
	if B == 0 {
		goto f
	}
	goto e
k:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9558(m, b+2320, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	c = ab
	d = ae
	goto g
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, i, j, d, e, y, f, g, z, k, l, n int32
	var A, B, C, o, h, D, E, c int32
	var p, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, W, X, q, r, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, s, t float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn10157(m, b+240, b+160, 97528, 3277392)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	i = Fn10129(m, b+144, 97848, 23)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
	if i == 0 {
		goto e
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto f
	}
	e = j
g:
	if e == 0 {
		f = j
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[63])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + z
	l = g & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	ah = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ah
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn10157(m, b+208, b+112, 128016, 3277536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn9870(m, b+176, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if r != 1 {
		goto j
	}
	c = base.B2i32(q == 1) & base.F64_eq(t, s)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
e:
	m.G0 = b + 2304
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ag)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9162(m, b+192, b+128, 262328, 3277464)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	o = base.I32_wrap_i64(q)
	h = base.I32_wrap_i64(r)
	if h&-129 != 67 {
		goto k
	}
	if o&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b))) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
		D = Fn10130(m, b+16, b)
		a = m.M
		c = D
		goto b
	}
k:
	if h != o {
		c = 0
		goto b
	}
	if h == 4 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
		E = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(E == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(s))
	goto b
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, g, h, i, j, u, v, w, x, c, d, k, y int32
	var z, A, B int32
	var e, C, D, l, E, F, n, G, H, I, J, K, L, N, O, o int64
	var P, Q, R, S, T, f, U, V, W, X, Y, Z, aa, ab, ac int64
	var p, q float64
	r = m.G0
	b = r - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10106(m, g, 2)
	a = m.M
	j = h + i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(i)
	u = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
c:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v == 0 {
		goto e
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	n = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn9303(m, b+240, b+176, b+160, -378767545)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn10157(m, b+256, b+48, 428544, 4033608)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	if 1 < uint64(f+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+256))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2352
	return
a:
	return
e:
	c = Fn10049(m, u, 72)
	a = m.M
	d = h + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn10109(m, c, k, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn9301(m, b+208, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	if f == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	A = Fn10003(m, b+32)
	a = m.M
	if A != 0 {
		goto c
	}
	goto d
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto i
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, c, t, u, v, w, x, y int32
	var d, g, h, z, A, B, C, D, E, F, G, i, H, I, J, K int64
	var f, L, N, j, k, e, O, P, Q, R, l, n, S, T int64
	var U, V, W, o, X, Y float64
	p = m.G0
	b = p - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	U = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn9876(m, b+288, b+208, b+192, b+176, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn9900(m, b+336, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto b
	}
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn10157(m, b+272, b+112, 183536, 6164088)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn10157(m, b+240, b+96, 111736, 6164160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if f == 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if f != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = o
f:
	X = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = X
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn9876(m, b+240, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9900(m, l0, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
b:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	goto f
}
func Fn8408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681862348070191104
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 196104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2182200, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 103696, 2833728)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 139696, 2833800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, j, c, d, w, e, i, x, k, l, n, y, z int32
	var A, B, C, f, g, o, p, D, E, F int32
	var h, G, H, I, J, q, K, L, N, O, P, Q, R, S, T, U int64
	var V, r, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, s int64
	var ah, ai, aj float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
g:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[69])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + x
	l = i & 65535
	n = l << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	ai = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	if base.I32_wrap_i64(q) != 72 {
		goto i
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aj))+12))
	if z == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+240, b+96, 111680, 3078888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2320
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ah)
	goto f
d:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn9162(m, b+208, b+176, 267592, 3078816)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+224, b+160, 111680, 6200160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	f = Fn10049(m, C, 72)
	a = m.M
	g = c + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	o = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn10109(m, f, p, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(f)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn9301(m, b+208, b+o, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, j, C, D, k, l, E, F, G, H, n, I int32
	var J, K, f, L, g int32
	var o, N, O, e, P, p, q, Q, R, S, T, U, V, W, r, X int64
	var Y int64
	var c, s, t, u, v, Z, h, aa, w, x, i, d float64
	_ = C
	y = m.G0
	b = y - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	B = Fn10129(m, b+80, 125840, 8)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto i
	}
	if e != 1 {
		goto j
	}
	j = base.F64_eq(c, float64(96))
	if j == 0 {
		goto k
	}
	if j != 0 {
		goto l
	}
	s = float64(0)
m:
	d = s
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2192
	return
c:
	return
i:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	L = Fn10129(m, b, 125856, 6)
	a = m.M
	if L != 0 {
		goto n
	}
	i = float64(39)
o:
	if e != 1 {
		goto p
	}
	g = base.F64_eq(c, i)
e:
	d = base.F64_convert_i32_u(g)
	goto a
f:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if P != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_add(Z, float64(1))
r:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 195 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if S != 1 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ge(h, float64(0)) == 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = H + base.I32_trunc_sat_f64_u(aa)
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(h, base.F64_convert_i32_s(I)) == G {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(h))+4)))
	x = base.F64_convert_i32_u(J)
s:
	f = base.F64_eq(x, float64(123))
g:
	d = base.F64_convert_i32_u(f)
	goto a
h:
	if base.I32_wrap_i64(e) != 1 {
		d = float64(0)
		goto a
	}
	l = base.I32_trunc_sat_f64_u(c)
	if l == 36 {
		goto f
	}
	if l == 36 {
		goto t
	}
	v = float64(0)
u:
	d = v
	goto a
k:
	k = base.F64_eq(c, float64(36))
	if k != 0 {
		goto f
	}
	if k != 0 {
		goto v
	}
	u = float64(0)
w:
	d = u
	goto a
j:
	C = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto h
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(c) == 96)
	if D == 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(c) == 96 {
		goto x
	}
	t = float64(0)
y:
	d = t
	goto a
l:
	s = float64(1)
	goto m
x:
	t = float64(1)
	goto y
v:
	u = float64(1)
	goto w
t:
	v = float64(1)
	goto u
q:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn9558(m, b+128, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto r
z:
	if base.I32_wrap_i64(r) != 1 {
		f = 0
		goto g
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(w) == 123)
	goto g
b:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn9869(m, b+96, b+32, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if r != 1 {
		goto z
	}
	x = w
	goto s
n:
	i = float64(34)
	goto o
p:
	if base.I32_wrap_i64(e) != 1 {
		g = 0
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(i))
	goto e
}
func Fn8661(m *base.Module, l0 float64) float64 {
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
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, j, k, Q, R, f, S, T, U, V, l, n, o, p, q int32
	var g, r, s, t, W, u, v, w, x, y, X, Y, z, Z, aa, A int32
	var B, C int32
	var ab, ac, ad, ae, d, D, h, E, c, e float64
	var af, i, ag, F, G, ah, ai, aj, H, ak, al, I, am, an, ao, J int64
	var K, ap, aq, L, N, ar, as, O int64
	P = m.G0
	b = P - 208
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = j + base.I32_trunc_sat_f64_u(ab)
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	f = R + -1
	if base.I32_wrap_i64(i) != 4 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(f)
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = F & 4294967295
	if G == 4 {
		H = G
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn9067(m, b+160, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	H = aj
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn9067(m, b+192, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	if base.I32_wrap_i64(I) != 4 {
		goto b
	}
	if H != 4 {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Fn9010(m, b+192, 6, ac, ad)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = ae
g:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	g = base.I32_trunc_sat_f64_s(c)
h:
	r = j + Q
	s = 2
	t = r + g<<(uint(s)%32)
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(W+1) < uint32(s) {
		z = t
		goto i
	}
	u = g
j:
	v = 1
	w = (u + v) & f
	x = 2
	y = r + w<<(uint(x)%32)
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(x) <= uint32(X+v) {
		u = w
		goto j
	}
	z = y
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z != 4 {
		goto k
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9070(m, b+144, 0, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	e = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	C = base.I32_trunc_sat_f64_s(e)
m:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	m.G0 = b + 208
	return
b:
	Fn10017(m, 42, 6552)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i == 1 {
		l = b + 144
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9067(m, b+192, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = b + 192
n:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
p:
	c = base.F64_convert_i32_s(o & f)
	goto g
a:
	return
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto q
	}
	D = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), D)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	E = h
s:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
q:
	o = n
	goto p
r:
	E = base.F64_add(h, D)
	goto s
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto t
	}
	p = 2147483647
u:
	if base.F64_ne(c, c) != 0 {
		goto v
	}
	q = p
w:
	g = q
	goto h
t:
	p = -2147483648
	goto u
v:
	q = 0
	goto w
k:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10147(m, b+144, b+48, b+32)
	a = m.M
	goto l
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto x
	}
	A = 2147483647
y:
	if base.F64_ne(e, e) != 0 {
		goto z
	}
	B = A
A:
	C = B
	goto m
x:
	A = -2147483648
	goto y
z:
	B = 0
	goto A
}
func Fn9584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, o, F, s, h, G, H, I, t, i, p, e, u, J, j int32
	var v, K, k, q, w, x, y, z, l, L, A, B, N int32
	var O, f, P, Q, d, g, R, n, c, C, r, D float64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am int64
	E = m.G0
	b = E - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 72 {
		goto j
	}
	if o == 81 {
		goto k
	}
	if o != 0 {
		goto l
	}
	Fn10017(m, 42, 64168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 144
	return
l:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9292(m, b+128, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
k:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa != 1 {
		goto m
	}
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = P
n:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto e
	}
	i = base.I32_trunc_sat_f64_u(g)
o:
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = p + base.I32_trunc_sat_f64_u(R)
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != -1 {
		l = u
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = J - j + p
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K&2147483647 == 2147483646 {
		l = 0
		goto d
	}
	n = float64(0)
	k = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	if k < 0 {
		c = n
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < q {
		goto p
	}
	if k < j {
		c = n
		goto c
	}
	w = k - j
	if 0 <= w {
		x = w
		goto f
	}
	c = n
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	l = base.I32_trunc_sat_f64_s(c)
d:
	if uint32(l) <= uint32(i) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
r:
	*(*uint8)(unsafe.Add(a, uint32(p+L+i)+4)) = uint8(B)
	goto a
j:
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto h
	}
	h = base.I32_trunc_sat_f64_u(f)
s:
	if 2147483646 < uint32(h) {
		goto i
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn10112(m, base.I32_trunc_sat_f64_u(O), h, b+48)
	a = m.M
	goto a
b:
	return
h:
	if base.F64_gt(f, float64(0)) != 0 {
		goto t
	}
	s = 0
u:
	h = s
	goto s
t:
	s = -1
	goto u
i:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9292(m, b+128, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H != 1 {
		goto v
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
w:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = Q
	goto n
v:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn9062(m, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto w
e:
	if base.F64_gt(g, float64(0)) != 0 {
		goto x
	}
	t = 0
y:
	i = t
	goto o
x:
	t = -1
	goto y
f:
	c = base.F64_convert_i32_u(x)
	goto c
p:
	if k < q+j {
		c = n
		goto c
	}
	x = q
	goto f
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	y = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	z = y
C:
	l = z
	goto d
z:
	y = -2147483648
	goto A
B:
	z = 0
	goto C
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		A = 0
		goto D
	}
	C = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	D = r
F:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
D:
	B = A
	goto r
E:
	D = base.F64_add(r, C)
	goto F
}
func Fn9752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 216, 6352016)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 1155656, 6351728)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 1234976, 6351800)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 1234960, 6351656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 1234992, 6351872)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn10157(m, b+224, b+112, 1235000, 6351944)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9424(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9424(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn10122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, az, q, g, k, V, d, c, r, s, l, h, W, X, aA, C int32
	var Y, Z, D, E, F, t, G, b, aa, ab, ac, aB, i, n, aC, aD int32
	var aE, H, aF, u, I, e, aG, aH, aI, ad, ae, af, aJ, aK, v, aL int32
	var aM, aN, aO, ag, ah, J, w, aP, aQ, aR, j, o, aS, aT, aU, K int32
	var aV, x, L, f, aW, aX, aY, ai, aj, ak, aZ, a0, y, a1, a2, a3 int32
	var a4, p, N, al, O, P, am, a5, an, ao, a6, a7, Q, ap, aq, z int32
	var A, R, ar, S, as, T, a8, at, a9 int32
	var ba, bb float64
	var bc, bd, U, au, B, be, bf, av, bg, bh, bi, bj, aw, bk, bl, ax int64
	_, _, _, _, _, _, _ = aD, aL, aO, aT, a1, a4, a6
	ay = 0
	az = m.G0
	q = az - 16
	m.G0 = q
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_trunc_sat_f64_u(ba)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(bb)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(V+k)))
	if d != 0 {
		goto k
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
l:
	m.G0 = q + 16
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(V+g)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	au = 67
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.B2i32(U == au) | base.B2i32(B == au)
	s = 0
	l = ay
	h = 8
m:
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	if W != 0 {
		goto n
	}
	if h == 8 {
		goto o
	}
	X = h
p:
	C = X
q:
	Y = l + 1
	if Y != 8 {
		s = s + 4
		l = Y
		h = C
		goto m
	}
	E = d + c
	F = 8
	t = C
	G = 1
f:
	if r != 0 {
		goto r
	}
	b = 195
s:
	aa = E<<1 + 16
	ab = aa << (uint(r) % 32)
	ac = int32(int64(ab) + int64(int32(4)))
	if uint32(ac) < 8193 {
		goto t
	}
	aB = m.G0
	i = aB - 32
	m.G0 = i
	n = ac
g:
	aC = *(*int32)(unsafe.Add(a, _consts[73]))
	if aC != 0 {
		goto u
	}
	Fn10023(m)
	a = m.M
	goto g
h:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	R = A + z + 4
	if r != 0 {
		goto v
	}
	if d == 0 {
		goto w
	}
	base.MemoryCopy(m, R+c, A+k+4, d)
w:
	ax = 195
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(z)
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a9+z))) = d + c
	goto l
y:
	Z = 0
	D = d + c
	if uint32(W) < uint32(D) {
		E = D
		F = l
		t = h
		G = Z
		goto f
	}
	if base.B2i32(U == 195)&base.B2i32(B == 67) != 0 {
		E = D
		F = l
		t = h
		G = Z
		goto f
	}
	z = g
	goto h
n:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	if aA == g {
		goto y
	}
	C = h
	goto q
o:
	X = l
	goto p
r:
	b = 67
	goto s
c:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	al = N + p + 4
	if U != 195 {
		goto i
	}
	if B != 67 {
		goto i
	}
	if c == 0 {
		goto d
	}
	O = al
	P = N + g + 4
	am = c
z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a5)
	an = am + -1
	if an != 0 {
		O = O + 2
		P = P + 1
		am = an
		goto z
	}
d:
	if G == 0 {
		ap = F
		goto A
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[74]))
	if t == 8 {
		goto B
	}
	Q = t
C:
	*(*int32)(unsafe.Add(a, _consts[74])) = Q
	ap = Q
A:
	aq = ap << 2
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72]))) = aa
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47]))) = p
	z = p
	goto h
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(ab)+int64(int32(11))))>>3))+uint32(_consts[75]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[76]))))
	J = ag * 12
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78])))
	if uint32(aP) <= uint32(w) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77]))) = w + ah
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(w)>>4)))) = uint8(b)
	p = w
	goto c
E:
	p = v
	goto c
F:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	bh = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bh) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[82]))
	aO = Fn9991(m, aN, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 32
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77]))) = e + u
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[79]))
	if b == 250 {
		goto H
	}
	ad = aH
I:
	if uint32(b) < 196 {
		goto J
	}
	ae = ad
K:
	if b != 0 {
		goto L
	}
	af = -2
M:
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(e)>>4)))) = uint8(af)
	if b != 0 {
		v = e
		goto a
	}
	if u == 0 {
		v = e
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aK+e, aJ, u)
	v = e
	goto a
u:
	aD = 0
	be = *(*int64)(unsafe.Add(a, _consts[83]))
	bf = *(*int64)(unsafe.Add(a, _consts[84]))
	av = be + bf
	bg = Fn10050(m)
	a = m.M
	if av < bg {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, av)
	a = m.M
N:
	if !(uint32(n) < 8193) {
		aE = Fn10052(m, n, b)
		a = m.M
		v = aE
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[75]))))
	aF = Fn10048(m, H)
	a = m.M
	if aF == 0 {
		goto F
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[76]))))
	I = H * 12
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	aG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	if uint32(aG) <= uint32(e) {
		n = u
		goto g
	}
	goto G
H:
	ad = b
	goto I
J:
	ae = b
	goto K
L:
	af = ae
	goto M
D:
	aR = m.G0
	j = aR - 32
	m.G0 = j
	o = ah
j:
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	if aS != 0 {
		goto O
	}
	Fn10023(m)
	a = m.M
	goto j
P:
	p = y
	goto c
Q:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	bl = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bl) >> 20)
	a3 = *(*int32)(unsafe.Add(a, _consts[82]))
	a4 = Fn9991(m, a3, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = j + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77]))) = f + x
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[79]))
	if b == 250 {
		goto S
	}
	ai = aX
T:
	if uint32(b) < 196 {
		goto U
	}
	aj = ai
V:
	if b != 0 {
		goto W
	}
	ak = -2
X:
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(f)>>4)))) = uint8(ak)
	if b != 0 {
		y = f
		goto b
	}
	if x == 0 {
		y = f
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, a0+f, aZ, x)
	y = f
	goto b
O:
	aT = 0
	bi = *(*int64)(unsafe.Add(a, _consts[83]))
	bj = *(*int64)(unsafe.Add(a, _consts[84]))
	aw = bi + bj
	bk = Fn10050(m)
	a = m.M
	if aw < bk {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, aw)
	a = m.M
Y:
	if !(uint32(o) < 8193) {
		aU = Fn10052(m, o, b)
		a = m.M
		y = aU
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[75]))))
	aV = Fn10048(m, K)
	a = m.M
	if aV == 0 {
		goto Q
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[76]))))
	L = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	if uint32(aW) <= uint32(f) {
		o = x
		goto j
	}
	goto R
S:
	ai = b
	goto T
U:
	aj = b
	goto V
W:
	ak = aj
	goto X
i:
	ao = c << (uint(r) % 32)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, al, N+g+4, ao)
	goto d
B:
	Q = a7
	goto C
v:
	if B != 67 {
		goto Z
	}
	ar = d << 1
	if ar == 0 {
		goto e
	}
	base.MemoryCopy(m, R+c<<1, A+k+4, ar)
e:
	ax = 67
	goto x
Z:
	S = A + k + 4
	as = d
	T = R + c<<1
aa:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(a8)
	at = as + -1
	if at != 0 {
		S = S + 1
		as = at
		T = T + 2
		goto aa
	}
	goto e
	goto e
}
func Fn10134(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, b, aT, o, aU, g, p, q, aV, O, aW, P, j, aX, Q, R int32
	var c, S, aY, T, r, aZ, U, V, a0, d, W, X, s, Y, Z, aa int32
	var a1, ab, t, a2, a3, ac, u, ad, v, a4, w, ae, a5, af, x, ag int32
	var y, ah, a6, z, a7, ai, a8, e, aj, ak, al, a9, am, A, ba, k int32
	var an, ao, B, ap, C, bb, D, aq, bc, ar, E, f, F, bd, as, at int32
	var au, G, av, H, aw, I, be, ax, ay, bf, az, aA, aB, aC, aD, J int32
	var aE, K, aF, L, bg, aG, h, N, bh, aH, l, bi, i int32
	var bj, n, aI, aJ, bk, bl, bm, aK, aL, bn, aM, aN, aO, bo, bp, bq int64
	var br, bs, bt, aP, aQ int64
	var aR, bu float64
	_, _, _ = aZ, a7, ba
	aS = m.G0
	b = aS - 176
	m.G0 = b
	aT = Fn10133(m, l0, b+168, b+164)
	a = m.M
	if aT == 0 {
		goto i
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	o = 0
	n = bj
j:
	aI = 10
	aJ = base.I64_div_u_s(n, aI)
	aU = base.I32_wrap_i64(n-aJ*aI) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+128+o))) = uint8(aU)
	g = o + 1
	if 9 < uint64(n) {
		o = g
		n = aJ
		goto j
	}
	p = b + 128 + g + -1
	q = 0
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(l1+q))) = uint8(aV)
	O = q + 1
	if g != O {
		p = p + -1
		q = O
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW + g + -1
	P = 1
	if g == P {
		i = P
		goto b
	}
	j = g
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+j))))
	if aX == 48 {
		goto m
	}
	i = j
b:
	m.G0 = b + 176
	return i
i:
	if uint64(base.I64_reinterpret_f64(l0)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto n
	}
	R = 1
o:
	c = R
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -1
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = l0
	S = b + 48
	aY = m.G0
	T = 16
	r = aY - T
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	aZ = Fn9980(m, b+128, 32, 33554749, S)
	a = m.M
	m.G0 = r + T
	U = 128
	V = b + U
	a0 = m.G0
	d = a0 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	W = d + 16
	Fn9847(m, W, 0)
	a = m.M
	X = 1
	Fn9850(m, d, W, X, X)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	aR = Fn17978(m, bl, bk)
	a = m.M
	m.G0 = d + 128
	if base.F64_eq(aR, l0) != 0 {
		k = c
		goto c
	}
	bm = int64(*(*int8)(unsafe.Add(a, uint32(b)+128)))
	aK = bm + -48
	if uint32(c) < 2 {
		aN = aK
		goto q
	}
	s = 1
	aL = aK
r:
	Y = 1
	bn = int64(*(*int8)(unsafe.Add(a, uint32(b+128+s+Y))))
	aM = aL*10 + bn + -48
	Z = s + Y
	if c != Z {
		s = Z
		aL = aM
		goto r
	}
	aN = aM
q:
	if base.F64_lt(aR, l0) != 0 {
		goto s
	}
	aO = -1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN + aO
	aa = b + 32
	a1 = m.G0
	ab = 16
	t = a1 - ab
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	a2 = Fn9980(m, b+96, 24, 33554490, aa)
	a = m.M
	m.G0 = t + ab
	if a2 != c {
		goto u
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b)+96)))
	ac = b + 128
	u = -1
v:
	ad = 1
	v = u + ad
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+u+ad))))
	if a4 != 0 {
		u = v
		goto v
	}
	if v != 0 {
		goto w
	}
	x = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 96 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	if 1 < uint32(c) {
		goto x
	}
	ag = 33555185
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	y = 16
	ah = b + y
	a6 = m.G0
	z = a6 - y
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	a7 = Fn9980(m, b+64, 32, 33554545, ah)
	a = m.M
	m.G0 = z + y
	ai = b + 64
	a8 = m.G0
	e = a8 - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	aj = e + 16
	Fn9847(m, aj, 0)
	a = m.M
	ak = 1
	Fn9850(m, e, aj, ak, ak)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(e)))
	bu = Fn17978(m, bp, bo)
	a = m.M
	m.G0 = e + 128
	if base.F64_eq(bu, l0) != 0 {
		goto z
	}
u:
	al = c + 1
	if al != 17 {
		c = al
		goto p
	}
A:
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	a9 = m.G0
	am = 16
	A = a9 - am
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	ba = Fn9980(m, b+128, 32, 33554743, b)
	a = m.M
	m.G0 = A + am
	k = 17
c:
	an = 1
	ao = b + 128
	B = -1
B:
	ap = 1
	C = B + ap
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao+B+ap))))
	if bb != 0 {
		B = C
		goto B
	}
	if C != 0 {
		goto C
	}
	E = 0
e:
	f = E + 1
D:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(F+-9) < 5 {
		goto f
	}
	switch F + -32 {
	case 0:
		goto f
	default:
		az = f
		aA = F
	case 11:
		goto E
	case 13:
		goto F
	}
G:
	aB = aA + -48
	if uint32(aB&255) <= 9 {
		goto H
	}
	N = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bh)
	aH = k + -1
	if aH == 0 {
		goto I
	}
	base.MemoryCopy(m, l1+1, b+128|2, aH)
I:
	if k < 2 {
		i = an
		goto b
	}
	l = k
J:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+l))))
	if bi == 48 {
		goto K
	}
	i = l
	goto b
m:
	Q = j + -1
	if 2 < j {
		j = Q
		goto l
	}
	i = Q
	goto b
n:
	R = 15
	goto o
z:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	if c != 17 {
		k = c
		goto c
	}
	goto A
s:
	aO = 1
	goto t
L:
	x = ae
	goto d
w:
	w = 0
M:
	ae = ac + w
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a5 == 101 {
		goto L
	}
	af = w + 1
	if v != af {
		w = af
		goto M
	}
	x = 0
	goto d
x:
	ag = 33554817
	goto y
N:
	E = aq
	goto e
C:
	D = 0
O:
	aq = ao + D
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bc == 101 {
		goto N
	}
	ar = D + 1
	if C != ar {
		D = ar
		goto O
	}
	E = 0
	goto e
a:
	N = h
	goto g
E:
	ay = f + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = ay
	aA = bf
	goto G
F:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	as = bd + -48
	if uint32(as&255) <= 9 {
		goto P
	}
	N = 0
	goto g
f:
	f = f + 1
	goto D
P:
	at = 0
	au = as
	G = f + 2
Q:
	av = -2147483648
	aP = base.I64_extend_i32_s(at) * 10
	H = base.I32_wrap_i64(aP)
	if base.I32_wrap_i64(int64(uint64(aP)>>32)) != H>>31 {
		h = av
		goto a
	}
	aw = au & 255
	I = H - aw
	if base.B2i32(0 < aw)^base.B2i32(I < H) != 0 {
		h = av
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ax = be + -48
	if uint32(ax&255) < 10 {
		at = I
		au = ax
		G = G + 1
		goto Q
	}
	h = I
	goto a
H:
	aC = 0
	aD = aB
	J = az + 1
R:
	aE = 2147483647
	aQ = base.I64_extend_i32_s(aC) * 10
	K = base.I32_wrap_i64(aQ)
	if base.I32_wrap_i64(int64(uint64(aQ)>>32)) != K>>31 {
		h = aE
		goto a
	}
	aF = aD & 255
	L = K + aF
	if base.B2i32(aF < 0)^base.B2i32(L < K) != 0 {
		h = aE
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aG = bg + -48
	if uint32(aG&255) < 10 {
		aC = L
		aD = aG
		J = J + 1
		goto R
	}
	h = L
	goto a
h:
	i = an
	goto b
K:
	if 2 < l {
		l = l + -1
		goto J
	}
	goto h
	goto h
}
func Fn17961(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
		j = 35128272
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 35128280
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
	Fn17967(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn17966(m, b, T, U, T, U)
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
	aC = 35128272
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
	h = 35128280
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
	aK = 35128272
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
	i = 35128280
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
	j = 35128288
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 35128296
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 35128296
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
	j = 35128288
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 35128280
	goto Q
N:
	aw = 35128280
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
	Fn17967(m, b+80, l3, d, 0, 4645181540655955968)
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
	Fn17967(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn17967(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn17967(m, b+112, l1, l2, ab, ab)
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
	h = 35128288
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 35128296
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 35128296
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
	h = 35128288
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 35128280
	goto ag
ad:
	aI = 35128280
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
	i = 35128288
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 35128296
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 35128296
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
	i = 35128288
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 35128280
	goto ar
ao:
	aQ = 35128280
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
	Fn17967(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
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
	Fn17967(m, b+48, l1, l2, ao, ao)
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
