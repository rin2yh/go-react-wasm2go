package p87

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p86"
	"math"
	"unsafe"
)

func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, d, q, r, s, e, t, u, v int32
	var w int32
	var x, y, z, A, B, c, C, D, E, F, f, g, G, H, I, J int64
	var K, L, N, O, h int64
	var P float64
	i = m.G0
	b = i - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+304)) < 131073 {
		goto b
	}
	Fn1427(m, b+304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3806(m, b+288, b+144, 84560, 1489184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn3806(m, b+272, b+128, 84576, 1489256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	d = p + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = Fn3674(m, o, 6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	e = r + s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 233
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn36(m, b+224, b+112, t, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 4686368421598724096
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn2469(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
d:
	m.G0 = b + 2352
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, d, q, r, s, e, t, u, v int32
	var w int32
	var x, y, z, A, B, c, C, D, E, F, f, g, G, H, I, J int64
	var K, L, N, O, h int64
	var P float64
	i = m.G0
	b = i - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+304)) < 131073 {
		goto b
	}
	Fn1427(m, b+304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3806(m, b+288, b+144, 84560, 1227608)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn3806(m, b+272, b+128, 84576, 1227680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	d = p + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = Fn3674(m, o, 6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	e = r + s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 233
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn36(m, b+224, b+112, t, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 4684749940482637824
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn2469(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
d:
	m.G0 = b + 2352
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, g, t, u, v, w, x, h, i, f, d int32
	var y, z, A, B, c, j, C, e, D, E, F int32
	var k, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, l, n, X, Y int64
	var Z float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	Fn914(m, b+208, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	g = s + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	if t != 7 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto d
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn98(m, l0, l1, b+144, b+128, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	m.G0 = b + 2272
	return
a:
	return
f:
	Fn3694(m, 42, 85048)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1559(m, b+192, b+80, 158224, b+64, 1421936, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	f = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(y) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + i
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(d)>>4)))) = uint8(A)
	c = d
h:
	j = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	e = C + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn3768(m, c, 0, b+48)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn3806(m, b+160, b+32, 158256, 1422008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn3806(m, b+176, b+16, 158104, 1422080)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn3771(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	goto e
g:
	B = Fn3696(m, i, 72)
	a = m.M
	c = B
	goto h
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, c, C, h, D, i, j, k, E, l, n, F int32
	var G int32
	var H, o, e, p, f, q, I, d, r, g, s, J, K, t, u, v float64
	var w, L, N, O, P, Q, R, x, S, T, U, V, W int64
	y = m.G0
	b = y - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	c = B + l1
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = H
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn3806(m, b+144, b+80, 123240, 1395800)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(h) & 255
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if N == 1 {
		i = b + 144
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn1523(m, b+112, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = b + 112
c:
	e = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
e:
	if h&255 == 1 {
		d = o
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn1523(m, b+96, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = I
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	K = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	t = float64(2.72629764e+08)
	if base.F64_ne(J, base.F64_convert_i32_s(n&k)) != 0 {
		goto i
	}
	u = float64(4.194308e+06)
j:
	if F != 1 {
		goto k
	}
	v = u
l:
	Fn1345(m, l0, l1, v, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		j = 0
		goto m
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), p)), e)
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	q = f
o:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
m:
	k = j
	goto e
n:
	q = base.F64_add(f, p)
	goto o
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto p
	}
	r = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	s = g
r:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
p:
	n = l
	goto h
q:
	s = base.F64_add(g, r)
	goto r
i:
	u = t
	goto j
k:
	v = t
	goto l
}
func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2240, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2224, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2192, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn97(m, b+2256, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, d, j, k, l, c, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, e, f, A, B, C, D, g, E, F, G, H, I int64
	var J, K, h int64
	var L float64
	i = m.G0
	b = i - 4288
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 4681174603547017216
	Fn3723(m, l1)
	a = m.M
	if uint32(d) <= uint32(b+2240) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	f = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn93(m, b+2240, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = L
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1345(m, b+2224, l1, float64(4), b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
e:
	m.G0 = b + 4288
	return
a:
	return
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681183949395853312
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn105(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T int64
	var U float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681199342558642176
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3806(m, b+2256, b+144, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn3806(m, b+2240, b+128, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn2464(m, b+2208, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn96(m, b+2272, l1, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681675980849283072
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1344(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681146016244695040
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1344(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681194394756317184
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2240, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2224, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn1343(m, b+128, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681170205500506112
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2240, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2224, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn103(m, b+128, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681147665512136704
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn107(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, d, j, k, l, c, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, e, f, A, B, C, D, g, E, F, G, H, I int64
	var J, K, h int64
	var L float64
	i = m.G0
	b = i - 4288
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	if uint32(d) <= uint32(b+2240) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	f = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn913(m, b+2240, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = L
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1339(m, b+2224, l1, float64(2048), b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
e:
	m.G0 = b + 4288
	return
a:
	return
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, l, n, o, g, p, q, r, s, t, u, v, w, x int32
	var y, c, d, e int32
	var h, z, A, B, C, i, j, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R int64
	var S float64
	k = m.G0
	b = k - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	g = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681197143535386624
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn3806(m, b+2256, b+112, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn3806(m, b+2240, b+96, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i
	j = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2464(m, b+2208, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn914(m, b+144, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3806(m, b+128, b+32, 149152, 1423592)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, l, n, o, g, p, q, r, s, t, u, v, w, x int32
	var y, c, d, e int32
	var h, z, A, B, C, i, j, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R int64
	var S float64
	k = m.G0
	b = k - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	g = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681171854767947776
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn3806(m, b+2256, b+112, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn3806(m, b+2240, b+96, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i
	j = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2464(m, b+2208, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn914(m, b+144, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3806(m, b+128, b+32, 149152, 1423880)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681147665512136704
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn107(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, d, j, k, l, c, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, e, f, A, B, C, D, g, E, F, G, H, I int64
	var J, K, h int64
	var L float64
	i = m.G0
	b = i - 4288
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	if uint32(d) <= uint32(b+2240) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	f = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn913(m, b+2240, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = L
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1339(m, b+2224, l1, float64(2048), b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
e:
	m.G0 = b + 4288
	return
a:
	return
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, l, n, o, g, p, q, r, s, t, u, v, w, x int32
	var y, c, d, e int32
	var h, z, A, B, C, i, j, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R int64
	var S float64
	k = m.G0
	b = k - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	g = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681197143535386624
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn3806(m, b+2256, b+112, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn3806(m, b+2240, b+96, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i
	j = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2464(m, b+2208, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn914(m, b+144, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3806(m, b+128, b+32, 149152, 1424456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681160309895856128
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2240, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2224, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2192, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn110(m, b+2256, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, l, n, o, g, p, q, r, s, t, u, v, w, x int32
	var y, c, d, e int32
	var h, z, A, B, C, i, j, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R int64
	var S float64
	k = m.G0
	b = k - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	g = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681171854767947776
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn3806(m, b+2256, b+112, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn3806(m, b+2240, b+96, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i
	j = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2464(m, b+2208, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn914(m, b+144, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3806(m, b+128, b+32, 149152, 1424744)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681675980849283072
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2240, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2224, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn101(m, b+128, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4304
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681146016244695040
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2256)) < 131073 {
		goto c
	}
	Fn1427(m, b+2256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2240, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2224, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2256, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn101(m, b+128, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4304
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = 4681194394756317184
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn3806(m, b+2256, b+128, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3806(m, b+2240, b+112, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2464(m, b+2208, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2272, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn99(m, b+144, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4320
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422440)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s, t, u, v int32
	var w, x, e, y float64
	var d, f, z, g, A, B, h, i, C, D, E, F, G, H, I, J int64
	var K, j int64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	c = o + l1
	w = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn2475(m, b+128, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = x
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
e:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn3806(m, b+2224, b+64, 159592, 1533752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	if h != i {
		goto f
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto b
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
a:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1559(m, b+2224, b+16, 159592, b, 1533824, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	r = Fn3800(m, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto d
	}
	goto b
	goto b
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, e, i, D, j, k, l, E int32
	var n, o, F int32
	var f, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var p, d, q, g, r, U, c, s, h, t, V, u float64
	v = m.G0
	b = v - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn3806(m, b+160, b+80, 86568, 1543472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	z = Fn3786(m, b+64, 162120, 10)
	a = m.M
	if z == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn3806(m, l0, b+48, 162200, 1543544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn3806(m, b+144, b+32, 171160, 1543616)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	e = C + l1
	p = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(i) & 255
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if P == 1 {
		j = b + 144
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn1523(m, b+112, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = b + 112
d:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if i&255 == 1 {
		c = p
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1523(m, b+96, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = U
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	if F != 1 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if base.F64_eq(V, base.F64_convert_i32_s(o&l)) != 0 {
		u = float64(0)
		goto j
	}
c:
	u = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2224
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto k
	}
	q = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), q)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto l
	}
	r = g
m:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
k:
	l = k
	goto f
l:
	r = base.F64_add(g, q)
	goto m
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto n
	}
	s = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	t = h
p:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
n:
	o = n
	goto i
o:
	t = base.F64_add(h, s)
	goto p
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, k, l, n, h, e, G, H, I, J, c, K, f int32
	var o, p, L, q, N, r, s, O, d, P, t, i, Q, R, S, T int32
	var u, U, v, V, W int32
	var g, w, x, y, X, Y, Z, aa, z, A, ab, ac, ad, B int64
	var ae, af, j, C, ag float64
	D = m.G0
	b = D - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E-(b+96)) < 131073 {
		goto d
	}
	Fn1427(m, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	h = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(G) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = e + n
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = 37
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(e)>>4)))) = uint8(I)
	c = e
g:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(K+c))) = l1
	f = c + 32
	o = 0
h:
	p = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	q = L + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = w
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	r = N + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = w
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(O+c)+4)) = 2
	d = k + c
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ae
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto i
	}
	Fn3723(m, c)
	a = m.M
i:
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = af
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto j
	}
	Fn3723(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	t = k + P
	i = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	j = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto k
	}
	C = float64(0)
	if base.F64_gt(j, C)|base.F64_lt(j, C) == 1 {
		goto b
	}
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2160
	return
a:
	return
f:
	J = Fn3696(m, n, 37)
	a = m.M
	c = J
	goto g
e:
	Fn3694(m, 42, 87936)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn3806(m, b+80, b+32, 172368, 1284488)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto e
	}
	if z != 7 {
		goto l
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto e
	}
l:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	u = Fn3674(m, S, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	v = u + U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 900
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(u)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn2491(m, b+2144, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
k:
	if i&255 == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Q = Fn3680(m, b+48)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v int32
	var e, w, x, j, y, z, A, c, B, C, l, D, E, F, G, n int64
	var f, H, I, J, g int64
	var k, K, d, L, N, h, O, i float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+144)) < 131073 {
		goto d
	}
	Fn1427(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3806(m, b+128, b+64, 86328, 1189880)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y != 1 {
		g = j
		i = k
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(K, float64(13)) != 0 {
		g = j
		i = k
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn3806(m, b+80, b+48, 149152, 1189952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn3806(m, b+112, b+32, 147936, 1190024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if base.I32_wrap_i64(l) != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		f = c
		h = d
		goto c
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn3806(m, b+96, b+16, 149152, 1190096)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	N = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = N
c:
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn3806(m, b+80, b, 155488, 1190168)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = J
	i = O
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2192
	return
a:
	return
}
func Fn366(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v int32
	var e, w, x, j, y, z, A, c, B, C, l, D, E, F, G, n int64
	var f, H, I, J, g int64
	var k, K, d, L, N, h, O, i float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+144)) < 131073 {
		goto d
	}
	Fn1427(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3806(m, b+128, b+64, 86328, 1190240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y != 1 {
		g = j
		i = k
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(K, float64(31)) != 0 {
		g = j
		i = k
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn3806(m, b+80, b+48, 149152, 1190312)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn3806(m, b+112, b+32, 147936, 1190384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if base.I32_wrap_i64(l) != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		f = c
		h = d
		goto c
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn3806(m, b+96, b+16, 149152, 1190456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	N = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = N
c:
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn3806(m, b+80, b, 155488, 1190528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = J
	i = O
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2192
	return
a:
	return
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, d, r, s, f, g, t, u int32
	var h, i, v, w, x, y, c, j, k, l, z, A, B, C, D, E int64
	var F, n int64
	var G, H, I, J float64
	o = m.G0
	b = o - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+288)) < 131073 {
		goto b
	}
	Fn1427(m, b+288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	d = e + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = G
	if i != 9 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn1998(m, b+256, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	H = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = H
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = e + f
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	J = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn488(m, b+144, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2336
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn3806(m, b+256, b+128, 48496, 1163816)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto f
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v int32
	var d, w, x, e, f, g, c, h, y, z, A, B, C, D, i, j int64
	var E, F, k int64
	var G float64
	l = m.G0
	a = l - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+240)) < 131073 {
		goto b
	}
	Fn1427(m, a+240)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn3806(m, a+224, a+128, 149520, 1251368)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto c
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto c
	}
d:
	f = 4679808460349505536
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn2095(m, a+208, a+112, a+96, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn1559(m, a+144, a+64, 149520, a+48, 1251440, 1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	Fn3806(m, a+144, a+32, 149520, 1251512)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn2492(m, a+144, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(b, uint32(l0))) = k
		m.G0 = a + 2288
		return
	}
a:
	return
e:
	Fn3694(m, 42, 85048)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, c, d, e, t, u, v, w, f, g, h int32
	var i, x, y, z, j, k, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, l, n, T, U, V, W int64
	var X, Y, Z float64
	o = m.G0
	b = o - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+240)) < 131073 {
		goto c
	}
	Fn1427(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3806(m, b+224, b+144, 86328, 1435040)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if z != 1 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(X, float64(6)) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	c = b + 128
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
		goto h
	}
e:
	e = b + 112
h:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
b:
	m.G0 = b + 2288
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn533(m, b+176, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn3806(m, b+208, b+80, 162696, 1435112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	Z = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, c, d, e, t, u, v, w, f, g, h int32
	var i, x, y, z, j, k, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, l, n, T, U, V, W int64
	var X, Y, Z float64
	o = m.G0
	b = o - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+240)) < 131073 {
		goto c
	}
	Fn1427(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn3806(m, b+224, b+144, 86328, 1435472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if z != 1 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(X, float64(6)) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	c = b + 128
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
		goto h
	}
e:
	e = b + 112
h:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
b:
	m.G0 = b + 2288
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn533(m, b+176, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn3806(m, b+208, b+80, 149504, 1435544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	Z = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, w, x, y float64
	var d, z, A, B, C, D, e, E, F, G, H, I, f, J, K, L int64
	var N, O, g, P, Q, R, S, T, h int64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn1427(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	c = l + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn1539(m, b+320, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1538(m, b+288, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn1539(m, b+272, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1538(m, b+288, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+1240))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = x
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1248)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn1539(m, b+240, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn1538(m, b+288, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn1539(m, b+208, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1538(m, b+288, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2384
		return
	}
a:
	return
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, c, d, e, s, h, t, i, u int32
	var j, v, w, x, y, k, l, z, A, B, C, n int64
	var f, g, D, E, F, G float64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+80)) < 131073 {
		goto c
	}
	Fn1427(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	c = r + l1
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(d) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	if e != 1 {
		goto e
	}
	if d&255 != 1 {
		goto a
	}
	if base.F64_eq(g, f) != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
g:
	m.G0 = b + 2160
	return
d:
	return
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(h)
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = D
	if uint32(h) < 3 {
		goto h
	}
	Fn3723(m, l1)
	a = m.M
h:
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = F
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn604(m, b+2128, l1, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(i)
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = G
	if uint32(i) < 3 {
		goto a
	}
	Fn3723(m, l1)
	a = m.M
	goto a
e:
	if e&127 != 67 {
		goto i
	}
	if d&127 == 67 {
		goto j
	}
i:
	if e != d&255 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(f) {
		goto b
	}
	goto a
j:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	s = Fn3787(m, b+48, b+32)
	a = m.M
	if s == 0 {
		goto a
	}
	goto b
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto g
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, g, c, d, u, e, f, v, h, i, j, w, x int32
	var y, z int32
	var k, A, B, C, D, l, n, o, p, E, F, G, H, I, J, K int64
	var L, N, O, q int64
	var P, Q float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + v
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn3806(m, b+144, b+80, 84912, 1088432)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4680567123372670976
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn3633(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn1554(m, b+128, b+96, 85112, 1088360)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
}
func Fn617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, e, c, f, x, y int32
	var g, h, z, A, i, B, C, j, D, E, F, G, H, I, k, l int64
	var n, o, d, p float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+128)) < 131073 {
		goto d
	}
	Fn1427(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	g = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1978(m, l0, b+80, -199021106)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn3806(m, b+112, b+64, 141552, 1149992)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(i+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2192
	return
c:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	e = w + l1
	d = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = d
	p = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if j != 1 {
		goto h
	}
	if c != 1 {
		goto b
	}
	if base.F64_eq(p, d) != 0 {
		goto a
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn3806(m, b+2176, b, 86568, 1150064)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto g
f:
	if i == 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	v = Fn3680(m, b+48)
	a = m.M
	if v == 0 {
		goto a
	}
	goto e
h:
	f = base.I32_wrap_i64(j)
	if f&-129 != 67 {
		goto i
	}
	if c&127 == 67 {
		goto j
	}
i:
	if f != c {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(d) {
		goto a
	}
	goto b
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	x = Fn3787(m, b+32, b+16)
	a = m.M
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn709(m *base.Module) {
	a := m.M
	var w, b, g, h, e, c, x, y, z, A, d, B, i, C, j, D int32
	var k, E, f, F, G, H, I, J, l, K, n, L, o, N, O, P int32
	var Q, R, S, p, T, U, V, q, r, s, t, W, X, Y, Z, u int64
	var v, aa, ab, ac, ad int64
	var ae, af float64
	_ = J
	w = m.G0
	b = w - 224
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[8]))))
	e = g * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(x) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = c + h
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>4)))) = uint8(z)
	d = c
c:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(B+d))) = 0
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	j = C + d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(D+d)+4)) = 1
	k = 2
	Fn1511(m, b+208, k)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	Fn1511(m, b+176, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = E + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = af
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(S)
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = Fn3774(m, 83960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(G)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn2020(m, b+144, b+96, 1052208, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, _consts[49])) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, _consts[50])) = r
	s = 4680505000965701632
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1777(m, b+144, b+64, b+48, -1057653075)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 8
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, _consts[51])) = W
	l = 0
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, _consts[52])) = X
	Y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	n = Fn3674(m, l, 6)
	a = m.M
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	o = n + L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(n)
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if N != 0 {
		goto d
	}
	Fn3694(m, 42, 85048)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = Fn3696(m, h, 37)
	a = m.M
	d = A
	goto c
a:
	return
d:
	u = 4680507749744771072
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1780(m, b+144, b+32, b+16, b, -1855019378)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = b + 224
	return
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, f, t, u, v, i, c, j, w, d int32
	var k, l, x, y, z, A, B, C, n, D, E, F, G int64
	var g, H, e, o, h, p float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = base.I32_wrap_i64(l)
	if f != 33 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1896(m, b+80, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	t = Fn3786(m, b+48, 26712, 6)
	a = m.M
	g = base.F64_convert_i32_s(t)
e:
	if base.F64_eq(g, float64(0)) != 0 {
		e = g
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = base.F64_convert_i32_u(base.B2i32(l&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(H) != 0))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) != 1 {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn3806(m, b+96, b+32, 86176, 1119680)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	i = v + l1
	h = *(*float64)(unsafe.Add(a, uint32(i)+312))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = h
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if n != 1 {
		goto h
	}
	d = base.B2i32(c == 1) & base.F64_eq(p, h)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 2176
	return
c:
	return
d:
	g = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto e
h:
	j = base.I32_wrap_i64(n)
	if j&-129 != 67 {
		goto i
	}
	if c&127 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b))) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
		w = Fn3787(m, b+16, b)
		a = m.M
		d = w
		goto a
	}
i:
	if j != c {
		d = 0
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(h))
	goto a
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, r, c, s, t, u, v, w int32
	var d, x, y, e, f, g, z, h, i, j, A, B, C, D, E, F int64
	var G, H, I, k int64
	var J, K, L, N float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	p = Fn3786(m, b+96, 154960, 7)
	a = m.M
	if p == 0 {
		goto d
	}
	Fn812(m, b+144, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	c = r + l1
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+2520)) = J
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2528)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
e:
	K = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+2552)) = K
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2560)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto f
	}
	Fn3723(m, l1)
	a = m.M
f:
	L = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn3806(m, b+160, b+80, 157208, 1204208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = N
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 4684638065174511616
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	Fn2469(m, b+128, b+64, b+48, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
h:
	m.G0 = b + 2240
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	u = Fn3786(m, b, 154864, 8)
	a = m.M
	if u == 0 {
		goto c
	}
	Fn812(m, b+144, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto h
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, c, q, r, s, t, e, u, v int32
	var d, w, x, y, f, g, z, A, B, C, D, E, h, i, F, G int64
	var H, I, J, K, j int64
	var L, N, O, P float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn3806(m, b+128, b+112, 149352, 1175048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y&4294967167 != 67 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	c = p + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = N
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn832(m, b+128, q, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn3806(m, b+128, b+96, 149504, 1175480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	e = t + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn2464(m, b+128, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, h, i, A, B, C, j, k, D, E, l, d, e, c, n int32
	var F, G, o, H, p, I, q, r, s, J, K, L, N, O, P, Q int32
	var R, t, u, f, v, w, S, g, T, U int32
	var x, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var y int64
	_, _, _, _, _ = C, E, F, L, O
	z = m.G0
	b = z - 2208
	m.G0 = b
	h = -1
	i = 0
g:
	if h == 1 {
		s = i
		goto b
	}
	if 33030144 <= uint32(b+160) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = k
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if j < D {
		p = k
		goto d
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	n = c
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	o = Fn1423(m, G, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = o
	if o != 0 {
		goto l
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
o:
	m.G0 = b + 2208
	return
e:
	goto m
a:
	R = int32(m.ExcTag)
	ah = int64(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if s != 0 {
		goto r
	}
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn3806(m, b+144, b+40, 162176, 1358576)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn2475(m, b+128, b+24, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = N + -1
	goto e
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	q = I + p*164 + -164
	r = b + 108
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto b
l:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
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
	P = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = P + -1
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	af = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ag = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn1376(m, b+112, l1, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
p:
	t = int32(ah)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 108
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == v {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto v
	}
	Fn21(m, f, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w int32
	var d, g, e, x, y, z, A, B, C, h, i, D, E, F, G, j int64
	var k, f, H, l, n float64
	o = m.G0
	b = o - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	c = r + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	k = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == 1 {
		l = k
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn1523(m, b+112, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+112))
	l = H
f:
	n = base.F64_add(l, float64(-1))
	if e != 1 {
		goto g
	}
	if base.F64_ne(f, n) != 0 {
		goto b
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+616)) = f
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2224
	return
a:
	return
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+616)) = f
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto d
	}
	Fn3723(m, l1)
	a = m.M
	goto d
b:
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn3806(m, b+144, b+64, 84560, 1099088)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn3806(m, b+128, b+48, 84576, 1099160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = 4680875536384262144
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2464(m, b+112, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
g:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	goto b
	goto b
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, i, j, A, B, C, k, l, D, E, n, e, f, c, o int32
	var F, G, p, H, q, I, r, s, t, J, K, L, N, O, P, Q int32
	var u, v, g, w, x, R, h, S, T int32
	var d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, y int64
	_, _, _, _, _ = C, E, F, K, N
	z = m.G0
	b = z - 2192
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		t = j
		goto b
	}
	if 33030144 <= uint32(b+144) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = l
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if k < D {
		q = l
		goto d
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	if n <= e {
		o = e
		goto h
	}
	f = e
i:
	if f != 0 {
		goto j
	}
	c = 8
k:
	if c < n {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	o = c
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	p = Fn1423(m, G, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	if p != 0 {
		goto l
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto n
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
o:
	m.G0 = b + 2192
	return
e:
	goto m
a:
	Q = int32(m.ExcTag)
	ac = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if t != 0 {
		goto r
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn2475(m, b+112, b+24, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = L + -1
	goto e
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	r = I + q*164 + -164
	s = b + 92
	if s == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
l:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	q = H
	goto d
j:
	c = f << 1
	goto k
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = O + -1
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	aa = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	ab = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1376(m, b+96, l1, b+72, b+56, b+40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
p:
	u = int32(ac)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 92
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == w {
		goto t
	}
	h = 0
u:
	if h != 0 {
		goto v
	}
	Fn21(m, g, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = h
	j = v
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = x
	goto u
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto o
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, d, e, f, s int32
	var t, u, v, w, x, y, g, h, c, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R int64
	var S float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3806(m, b+160, b+112, 178488, 1358720)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn3806(m, b+144, b+96, 162152, 1358792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l3))) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn2475(m, b+144, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn1559(m, b+144, b+48, 162160, b+32, 1358864, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		f = d
		goto f
	}
c:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 2240
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, c, p, q, r, s, t int32
	var e, u, v, w, d, x, y, z, A, B, C, D, f, E, F, G int64
	var H, I, g, J, K, h int64
	var L, i, N, O, P float64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+224)) < 131073 {
		goto c
	}
	Fn1427(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn3806(m, b+208, b+128, 86328, 1604960)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if w != 1 {
		goto d
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(L, float64(22)) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	c = o + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = i
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn3806(m, b+176, b+112, 91560, 1605032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn401(m, b+160, l1, b+96, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = N
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn401(m, b+144, l1, b+48, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	if s != 7 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if base.I32_trunc_sat_f64_u(O) != 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = P
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto b
	}
	Fn3723(m, l1)
	a = m.M
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2272
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1161(m, b+208, l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, c, t, u, v, w, x, y, z, A int32
	var B, d, e, C, D float64
	var f, E, g, F, G, h, i, j, k, l, H, n, I, J, K, o int64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	c = s + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn1165(m, b+2224, t, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(g+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto d
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 2240
	return
a:
	return
d:
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = C
	h = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 4685738126558101504
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = l
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn615(m, b+144, w, b+48, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn1166(m, b+96, y, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	v = Fn3680(m, b+64)
	a = m.M
	if v == 0 {
		goto b
	}
	goto d
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto g
}
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, d, E, F, y, l, ar, as, at, au, f, av int32
	var G, n, H, I, c, aw, J, K, z, o, ax, ay, az, aA, g, aB int32
	var L, p, N, O, aC, P, Q, A, q, aD, aE, aF, aG, h, aH, R int32
	var r, S, T, aI, U, V, B, s, aJ, aK, aL, aM, i, aN, W, t int32
	var X, Y, aO, Z, aa, C, u, aP, aQ, aR, aS, j, aT, ab, v, ac int32
	var ad, aU, ae, af, D, w, aV, aW, aX, aY, k, aZ, ag, x, ah, a0 int32
	var a1, a2 int32
	var ai, aj, e, ak, al, a3, a4, am int64
	var a5 float64
	an = m.G0
	b = an - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ao-(b+112)) < 131073 {
		goto a
	}
	Fn1427(m, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	aq = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[8]))))
	y = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(ar) <= uint32(l) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = l + F
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(l)>>4)))) = uint8(at)
	f = l
d:
	av = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	n = G + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	H = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	base.MemoryFill(m, G+H, int32(0), int32(32))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d+f))) = I
	c = d + l1
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = base.F64_convert_i32_u(f)
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = uint8(aw)
	Fn3723(m, l1)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[8]))))
	z = J * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(ax) <= uint32(o) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = o + K
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(o)>>4)))) = uint8(az)
	g = o
f:
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	p = L + g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	N = g + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d+g))) = O
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = base.F64_convert_i32_u(g)
	aC = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = uint8(aC)
	Fn3723(m, l1)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[8]))))
	A = P * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aD) <= uint32(q) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = q + Q
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(q)>>4)))) = uint8(aF)
	h = q
h:
	aH = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	r = R + h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	S = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	base.MemoryFill(m, R+S, int32(0), int32(32))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d+h))) = T
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = base.F64_convert_i32_u(h)
	aI = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = uint8(aI)
	Fn3723(m, l1)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[8]))))
	B = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if uint32(aJ) <= uint32(s) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = s + V
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = 72
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(s)>>4)))) = uint8(aL)
	i = s
j:
	aN = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	t = W + i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	X = i + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	base.MemoryFill(m, W+X, int32(0), int32(32))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d+i))) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = base.F64_convert_i32_u(i)
	aO = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(aO)
	Fn3723(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[8]))))
	C = Z * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if uint32(aP) <= uint32(u) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = u + aa
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = 72
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(u)>>4)))) = uint8(aR)
	j = u
l:
	aT = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	v = ab + j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	ac = j + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	base.MemoryFill(m, ab+ac, int32(0), int32(32))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d+j))) = ad
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = base.F64_convert_i32_u(j)
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(aU)
	Fn3723(m, l1)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[8]))))
	D = ae * 12
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	if uint32(aV) <= uint32(w) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9]))) = w + af
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(w)>>4)))) = uint8(aX)
	k = w
n:
	aZ = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	x = ag + k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ah = k + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	base.MemoryFill(m, ag+ah, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+k))) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = base.F64_convert_i32_u(k)
	a0 = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = uint8(a0)
	Fn3723(m, l1)
	a = m.M
	ai = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn1512(m, b+96, b+32, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = a5
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto o
	}
	Fn3723(m, l1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto p
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
q:
	m.G0 = b + 2160
	return
b:
	return
c:
	au = Fn3696(m, F, 72)
	a = m.M
	f = au
	goto d
e:
	aA = Fn3696(m, K, 72)
	a = m.M
	g = aA
	goto f
g:
	aG = Fn3696(m, Q, 72)
	a = m.M
	h = aG
	goto h
i:
	aM = Fn3696(m, V, 72)
	a = m.M
	i = aM
	goto j
k:
	aS = Fn3696(m, aa, 72)
	a = m.M
	j = aS
	goto l
m:
	aY = Fn3696(m, af, 72)
	a = m.M
	k = aY
	goto n
p:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto q
}
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685595190046490624
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685595190046490624
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, g, o, p, q, r, s, t, u, v, h, w, x, d, e int32
	var f int32
	var i, y, z, A, B, j, k, C, D, E, F, c, l, G, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var S, T float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	if uint32(g) <= uint32(b+2304) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+2304)) < 131073 {
		goto c
	}
	Fn1427(m, b+2304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn3806(m, b+2288, b+144, 84560, 1422224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, b+2272, b+128, 84576, 1422296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685595190046490624
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2464(m, b+2240, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	h = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = S
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2464(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn1411(m *base.Module, l0 float64) float64 {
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
func Fn1417(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var g, a, h, c, i, j, k, l, e, n, o, p, b, q float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d) < 1071644672 {
		goto d
	}
	g = float64(1)
	a = base.F64_mul(base.F64_sub(g, base.F64_abs(l0)), float64(0.5))
	h = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), g))
	c = base.F64_sqrt(a)
	if uint32(d) <= 1072640818 {
		goto e
	}
	i = base.F64_add(c, base.F64_mul(c, h))
	j = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(i, i), float64(-6.123233995736766e-17)))
	if f < 0 {
		goto f
	}
	k = j
g:
	return k
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return q
d:
	if uint32(d+-1048576) < 1044381696 {
		q = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
e:
	l = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	n = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	o = base.F64_add(base.F64_add(base.F64_sub(l, base.F64_add(e, e)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(n, n)), base.F64_mul(base.F64_add(c, c), h))), l)
	if f < 0 {
		goto h
	}
	p = o
i:
	q = p
	goto a
f:
	k = base.F64_neg(j)
	goto g
h:
	p = base.F64_neg(o)
	goto i
}
func Fn1426(m *base.Module, l0 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t int32
	var d, c, e, f, g, h, u, v, w, x, i, j, y, z, A, B int64
	var k, l, C, D, E, F int64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(o-(a+304)) < 131073 {
		goto b
	}
	Fn1427(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	f = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	Fn1520(m, l0, a+176, a+160, a+144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	h = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	u = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	w = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	Fn1780(m, a+224, a+128, a+112, a+96, 1512546099)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	y = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	A = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn1780(m, a+224, a+80, a+64, a+48, -1892672149)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 4680287297663401984
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	C = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	E = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1780(m, a+224, a+32, a+16, a, -1535856657)
	b = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, j, u, k, v int32
	var l, n, w, x, c, y, d, e, z, A, B, C, D, E, F, f int64
	var i, G, g, H, h float64
	o = m.G0
	b = o - 4192
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+80)) < 131073 {
		goto d
	}
	Fn1427(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n != 1 {
		goto h
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto e
	}
f:
	if 33030144 <= uint32(b+2144) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+2144)) < 131073 {
		goto g
	}
	Fn1427(m, b+2144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	j = base.I32_trunc_sat_f64_u(i)
	if uint32(t) <= uint32(j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	c = *(*int64)(unsafe.Add(a, uint32(u+j<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	h = base.F64_reinterpret_i64(c)
	f = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
j:
	m.G0 = b + 4192
	return
b:
	return
e:
	w = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto j
h:
	if base.I32_wrap_i64(n) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto f
	}
	goto e
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn2469(m, b+2144, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	h = H
	f = F
	goto c
i:
	if c&4398046511104 == 0 {
		goto k
	}
	k = b + 2128
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	G = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	g = G
	d = y
l:
	if d == 0 {
		goto a
	}
	if d != 7 {
		h = g
		f = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		h = g
		f = d
		goto c
	}
	goto a
k:
	g = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	d = int64(uint64(c)>>43) & 255
	goto l
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, e, q, r, s int32
	var t, u, v, w, f, x, y, z, A, B, C, D, E, g, c, F int64
	var G, H, I, J, d, K, L, N, O int64
	var h, i float64
	_, _ = n, o
	j = m.G0
	a = j - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+304)) < 131073 {
		goto b
	}
	Fn1427(m, a+304)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = 0
	t = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	o = 8
	u = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = u
	v = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = v
	w = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = w
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	z = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	A = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	Fn1759(m, a+256, a+160, a+144)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e != 33 {
		goto c
	}
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn1896(m, a+208, a+128)
	b = m.M
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	q = Fn3786(m, a+112, 81240, 8)
	b = m.M
	i = base.F64_convert_i32_s(q)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = i
	g = 2
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	Fn2469(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn2464(m, l0, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
c:
	if e == 6 {
		goto e
	}
	h = float64(0)
f:
	i = h
	goto d
e:
	h = float64(1)
	goto f
}
func Fn1533(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[3]))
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
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = K + 1
d:
	t = 0
	L = *(*int32)(unsafe.Add(a, _consts[98]))
	u = *(*int32)(unsafe.Add(a, uint32(e+L+s*24)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	v = Fn1553(m, f)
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
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	if z == Z {
		goto a
	}
	A = int32(uint32(b) >> 4)
	if uint32(b) < uint32(z) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[100]))
	B = int32(uint32(b) >> 5)
	C = aa + B&134217472 + B&224
	ar = *(*int64)(unsafe.Add(a, uint32(C)))
	as = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(as^-1) == 0 {
		goto h
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>9)))) = uint8(ac)
h:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ad+A))))
	if D == 7 {
		goto a
	}
	if D == 246 {
		goto a
	}
	ae = 7
	af = *(*int32)(unsafe.Add(a, _consts[102]))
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
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)))) = uint8(ae)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto c
i:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[3]))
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
	t = *(*int32)(unsafe.Add(a, _consts[3]))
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
	y = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1765(m, b+80, b+64, b+48)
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
	Fn1538(m, b+80, b+16, b)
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn1506(m, b+80, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1540(m *base.Module, l0 int32, l1 int32) {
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
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)+12))
	if F != 0 {
		goto g
	}
	Fn1880(m, b+128, 72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1759(m, b+144, b+48, b+32)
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
	w = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1759(m, b+128, b+112, b+96)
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
	r = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn1759(m, b+144, b+80, b+64)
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
	Fn1707(m, l0, b)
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
	K = Fn3680(m, b+16)
	a = m.M
	f = K
	goto d
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1777(m, b+112, b+48, b+32, 132808088)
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
	B = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn1769(m, b+96, b+16)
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
	Fn3694(m, 42, 25696)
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
	Fn1880(m, b+112, k)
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
	Fn1767(m, b+112, b)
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
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, c, t, f, u, d, g, v, w, h, i, j, k int32
	var x, y, z int32
	var l, n, A, B, e, C, D, E, F, G, o, H, I, J, K, L int64
	var N, O, P int64
	var Q, p, R float64
	q = m.G0
	b = q - 192
	m.G0 = b
	l = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1802(m, b+176, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(e) != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn2464(m, b+144, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c = base.I32_wrap_i64(o)
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto f
	}
e:
	if c&-129 == 67 {
		goto b
	}
	if c <= 5 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 192
	return
a:
	return
g:
	Fn3694(m, 42, 46880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 46808)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 9 {
		goto g
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = u + base.I32_trunc_sat_f64_u(R)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if v == f {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1737(m, l0, b+96, b+80, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	if g&33 == 0 {
		k = f
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if i < h {
		goto j
	}
	j = i
k:
	k = j
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1603(m, l0, b+64, b+48, 0, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	j = h
	goto k
}
func Fn1567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, u, v, f, w, x, y, z, A, B, l, C, D, n int64
	var d, o, p, q, E, F int64
	var G, b, H, g, r, I, e, J, c, s, K, t, h, L, N, O int32
	var P, Q, R, S, T int32
	var U, V, W, X, Y, Z float64
	i = 0
	G = m.G0
	b = G - 160
	m.G0 = b
	j = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1802(m, b+144, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	g = base.I32_trunc_sat_f64_u(U)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if f != 0 {
		goto e
	}
	if g != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679807910593691648
c:
	m.G0 = b + 160
	return
a:
	return
i:
	Fn3694(m, 42, 73080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 73032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = base.I32_wrap_i64(f)
	if r&-129 == 67 {
		goto d
	}
	if r < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f != 6 {
		goto f
	}
	if g != 73800 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1927(m, b+96, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4679807910593691648
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1759(m, b+128, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679807910593691648
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 96
	J = m.G0
	c = J - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 6 {
		goto k
	}
	if s != 33 {
		goto l
	}
	K = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	h = t + base.I32_trunc_sat_f64_u(X)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == K {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N != 0 {
		goto n
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	Fn1891(m, e, c)
	a = m.M
h:
	m.G0 = c + 48
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(Y))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[108]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+O)))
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
		Fn3675(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, f, g, j, k, h, d, x, y, z, A, c, B, l int32
	var e, n, o, C, D, i, p, E, F, G, H int32
	var I, J, q, r, K, L float64
	var N, O, P, Q, s, R, S, t, u, T, U, V, W, X, Y int64
	v = m.G0
	b = v - 160
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(I) == 0) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(J) == 0) != 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(x) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = d + k
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 72
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	c = d
h:
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	e = l + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	n = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	o = b + 144
	Fn3779(m, o, c, b+96)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn3779(m, o, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 33
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
a:
	m.G0 = b + 160
	return
d:
	Fn3694(m, 42, 26240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 26184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 26144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = Fn3696(m, k, 72)
	a = m.M
	c = A
	goto h
e:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(K) == 73776 {
		goto a
	}
	t = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1777(m, b+144, b+48, b+32, 132808088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if i&-129 == 67 {
		goto a
	}
	if i < 6 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	p = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != p) == p {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1786(m, b+112, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
i:
	if s == 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	C = Fn3680(m, b+64)
	a = m.M
	if C == 0 {
		goto a
	}
	goto e
b:
	return
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, h, c, i, s, j, k, t, u, l, e, n, d, v int32
	var w, x int32
	var y, f float64
	var z, A, o, B, C, D, E, F, G, H, p, I, J, K, L, N int64
	var O, P, Q, R, S, T, q int64
	_ = w
	r = m.G0
	b = r - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(y)
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(c)
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	i = Fn2101(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto c
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(i)
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	k = Fn2102(m, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+j+k<<2)))
	l = -1
	e = u + l
	f = base.F64_convert_i32_s(e)
	if l < e {
		d = e
		goto e
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto f
	}
	n = 0
g:
	d = n
e:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn3771(m, c, d, b+48)
	a = m.M
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 240
	return
a:
	return
c:
	if c == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn3779(m, b+224, c, b+32)
	a = m.M
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	w = Fn1590(m, b+16, b, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = -1
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn1764(m, b+224, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, f, B, k, e, g, d, C, D, E, F, G, H, l, h, n int32
	var o, I, J, p, q, r, b, K, c, s, t, L, N, i, j int32
	var O, u, v, w float64
	var x, y, P, Q, R, S, T, U, V, W, z int64
	_, _ = I, J
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(O))+23)))
	if B == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 2
e:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	u = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_ne(u, float64(0)) != 0 {
		w = u
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[8]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(C) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + e
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = -2
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	if e == 0 {
		l = d
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, G+d, F, e)
	h = d
h:
	*(*int64)(unsafe.Add(a, _consts[112])) = 195
	n = 2147483647
	if uint32(h) < uint32(n) {
		goto i
	}
	o = n
j:
	v = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[109])) = v
	w = v
f:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, _consts[113])) = x
	J = 8
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, _consts[114])) = y
	*(*int64)(unsafe.Add(a, _consts[115])) = x
	*(*int64)(unsafe.Add(a, _consts[116])) = y
	p = base.I32_trunc_sat_f64_u(w)
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto k
	}
	r = q
l:
	b = f + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if 0 < l5 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = -1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -1
	s = -1
	i = s
	j = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
a:
	h = l
	goto h
g:
	H = Fn3696(m, e, 0)
	a = m.M
	l = H
	goto a
i:
	o = h
	goto j
k:
	r = p
	goto l
t:
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = W
	t = -1
	if uint32(l5) < 9 {
		i = t
		j = t
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = N
	j = L
	goto c
u:
	V = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = V
	if l5 != 7 {
		goto t
	}
	goto s
v:
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
	if 6 < uint32(l5) {
		goto u
	}
	goto r
w:
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = T
	if l5 != 5 {
		goto v
	}
	goto q
x:
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	if 4 < uint32(l5) {
		goto w
	}
	goto p
y:
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	if l5 != 3 {
		goto x
	}
	goto o
z:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Q
	if 2 < uint32(l5) {
		goto y
	}
	goto n
m:
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	c = f + K
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	if l5 != 1 {
		goto z
	}
	goto b
	goto b
}
func Fn1631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s int32
	var d, t, u, v, w, f, x, y, z, A, B, C int64
	var e, D, E, g, h, i, F, G, j, H, I, c, k, l float64
	n = m.G0
	b = n - 112
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(d) != 1 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 1 {
		goto d
	}
	g = e
	h = e
e:
	i = base.F64_sub(h, g)
	if base.F64_eq(i, i) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 112
	return
f:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = F
h:
	if base.F64_gt(base.F64_abs(j), float64(8.64e+15)) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1523(m, b+96, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn1523(m, b+80, b+32)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)+80))
		g = E
		h = D
		goto e
	}
b:
	return
g:
	if base.I32_wrap_i64(f) != 1 {
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
k:
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = G
	goto h
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn1514(m, b+96, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 1 {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = H
m:
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1514(m, b+96, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = I
	goto m
n:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = c
		goto a
	}
	l = base.F64_trunc(c)
	if base.F64_ne(l, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn1672(m *base.Module, l0 int32, l1 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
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
	z = Fn3801(m, c+16, c)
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
	Fn1514(m, b+32, b+16)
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
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn1673(m *base.Module, l0 int32, l1 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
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
	z = Fn3801(m, c+16, c)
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
	Fn1514(m, b+32, b+16)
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
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = Fn3801(m, c+16, c)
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
	A = Fn3801(m, e+16, e)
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
	Z = Fn3787(m, b+80, b+64)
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
	Fn1523(m, b+96, b+32)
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
	Fn1523(m, b+96, b+48)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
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
	al = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, C, aa, ab, ac, ad, p, c, d, D, E, ae, F, G, q int32
	var i, af, ag, ah, ai, e, H, I, r, s, j, k, l, aj, J, ak int32
	var K, al, am, t, u, L, v, w, N, an, O, x, P, ao, ap, aq int32
	var ar, Q, R, S, y, n, as, at, au, z, T, av int32
	var aw, ax, ay, az, aA, f, g, U, V, h, W, X, o, A float64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, Y, B int64
	Z = m.G0
	b = Z - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch C {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if C == 67 {
		goto d
	}
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB&4294967167 != 67 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
k:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aH
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 195 {
		goto d
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(ax)
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, uint32(c+p)))
	D = d << 1
	E = D + 6
	if uint32(E) < 8193 {
		goto l
	}
	ae = Fn3696(m, E, 67)
	a = m.M
	e = ae
e:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto f
	}
	H = d & 3
	if uint32(d) < 4 {
		u = 0
		goto m
	}
	I = 0
	r = e
	s = p
n:
	j = c + r
	k = 4
	l = c + s
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(aj)
	J = 6
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+J))) = uint16(ak)
	K = 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+J))))
	*(*uint16)(unsafe.Add(a, uint32(j+K))) = uint16(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(am)
	t = I + k
	if d&-4 != t {
		I = t
		r = r + K
		s = s + k
		goto n
	}
	if H == 0 {
		goto f
	}
	u = t
m:
	L = 4
	v = u + p + c + L
	w = e + u<<1 + c + L
	N = H
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(an)
	O = N + -1
	if O != 0 {
		v = v + 1
		w = w + 2
		N = O
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
d:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(ay)
	ao = *(*int32)(unsafe.Add(a, uint32(x+P)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 1 {
		goto p
	}
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = az
q:
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		h = g
		goto b
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	h = f
b:
	Y = 0
	W = base.F64_convert_i32_s(ao)
	if base.F64_lt(h, float64(0)) != 0 {
		goto s
	}
	X = math.Float64frombits(uint64(0x8000000000000000))
t:
	o = base.F64_add(h, X)
	if base.F64_lt(o, float64(0)) != 0 {
		A = g
		B = Y
		goto g
	}
	if base.F64_ge(o, W) != 0 {
		A = g
		B = Y
		goto g
	}
	ar = 1
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	R = 67
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(ar)%32))+uint32(_consts[8]))))
	y = Q * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	as = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(as) <= uint32(n) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = n + S
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(n)>>4)))) = uint8(R)
	z = n
v:
	T = x + z
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	av = int32(*(*uint16)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(o, o), base.F64_convert_i32_u(P))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(av)
	A = base.F64_convert_i32_u(z)
	B = 67
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 48
	return
i:
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto c
	}
	Fn3694(m, 42, 54864)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 54864)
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
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn1506(m, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+13)>>3))+uint32(_consts[119]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[8]))))
	q = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if !(uint32(af) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = i + G
		ag = *(*int32)(unsafe.Add(a, _consts[11]))
		ah = 67
		*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(i)>>4)))) = uint8(ah)
		e = i
		goto e
	}
	ai = Fn3696(m, G, 67)
	a = m.M
	e = ai
	goto e
p:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1514(m, b+32, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+32))
	f = aA
	goto q
r:
	U = float64(0)
	V = base.F64_trunc(f)
	if base.F64_eq(V, U) != 0 {
		h = U
		goto b
	}
	h = V
	goto b
s:
	X = W
	goto t
u:
	au = Fn3696(m, S, R)
	a = m.M
	z = au
	goto v
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, x, S, T, U, V, n, d, e, y, z, W, A, B, o int32
	var h, X, Y, Z, aa, f, C, D, p, q, i, j, k, ab, E, ac int32
	var F, ad, ae, r, s, G, t, u, H, af, I, v, J, ag, ah, ai int32
	var l, K int32
	var aj, ak, al, am, an, g, w, L, N, c, O, P float64
	var ao, ap, aq, ar, as, at, au, av, aw, Q int64
	R = m.G0
	b = R - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch x {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if x == 67 {
		goto e
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao&4294967167 != 67 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 195 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ak)
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	y = e << 1
	z = y + 6
	if uint32(z) < 8193 {
		goto m
	}
	W = Fn3696(m, z, 67)
	a = m.M
	f = W
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
	}
	C = e & 3
	if uint32(e) < 4 {
		s = 0
		goto n
	}
	D = 0
	p = f
	q = n
o:
	i = d + p
	j = 4
	k = d + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	*(*uint16)(unsafe.Add(a, uint32(i+j))) = uint16(ab)
	E = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+E))) = uint16(ac)
	F = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+E))))
	*(*uint16)(unsafe.Add(a, uint32(i+F))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(ae)
	r = D + j
	if e&-4 != r {
		D = r
		p = p + F
		q = q + j
		goto o
	}
	if C == 0 {
		goto g
	}
	s = r
n:
	G = 4
	t = s + n + d + G
	u = f + s<<1 + d + G
	H = C
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(af)
	I = H + -1
	if I != 0 {
		t = t + 1
		u = u + 2
		H = I
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(al)
	ag = *(*int32)(unsafe.Add(a, uint32(v+J)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != 1 {
		goto q
	}
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = am
r:
	w = float64(0)
	if base.F64_gt(g, w)|base.F64_lt(g, w) != 1 {
		c = w
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	c = g
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto t
	}
	O = base.F64_convert_i32_s(ag)
	if base.F64_ge(c, O) == 0 {
		goto u
	}
t:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
c:
	m.G0 = b + 48
	return
j:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto d
	}
	Fn3694(m, 42, 19728)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 19728)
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
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn1506(m, b+32, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+13)>>3))+uint32(_consts[119]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	o = A * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if !(uint32(X) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = h + B
		Y = *(*int32)(unsafe.Add(a, _consts[11]))
		Z = 67
		*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(h)>>4)))) = uint8(Z)
		f = h
		goto f
	}
	aa = Fn3696(m, B, 67)
	a = m.M
	f = aa
	goto f
q:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1514(m, b+32, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = an
	goto r
s:
	L = float64(0)
	N = base.F64_trunc(g)
	if base.F64_eq(N, L) != 0 {
		c = L
		goto b
	}
	c = N
	goto b
u:
	P = base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(J))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(P))+4)))
	if l&64512 != 55296 {
		goto h
	}
	if base.F64_ge(base.F64_add(c, float64(1)), O) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto c
v:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(base.F64_add(P, float64(2))))+4)))
	if K&64512 != 56320 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l<<10 + K + -56613888)
	goto c
}
func Fn1739(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = *(*float64)(unsafe.Add(a, _consts[120]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[121]))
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
	cg = *(*float64)(unsafe.Add(a, _consts[122]))
	C = c + B<<3
	ai = bw
	bg = cg
p:
	cl = *(*int64)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(bg))))
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[121]))
	aj = (by + 1) << 3
	D = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bA = Fn3696(m, d, 0)
	a = m.M
	k = bA
b:
	am = 2147483647
	if uint32(k) < uint32(am) {
		goto w
	}
	F = am
x:
	bh = *(*float64)(unsafe.Add(a, _consts[122]))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto f
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[121]))
	an = bJ << 3
	if an == bI {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ao+F, ao+base.I32_trunc_sat_f64_u(bh), an)
f:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	bK = 0
	*(*float64)(unsafe.Add(a, _consts[122])) = base.F64_convert_i32_u(F)
	*(*int32)(unsafe.Add(a, _consts[123])) = d
q:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[121]))
	bi = *(*float64)(unsafe.Add(a, _consts[122]))
	ap = bM<<3 + base.I32_trunc_sat_f64_u(bi)
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto y
	}
	ar = aq
z:
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = cl
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[121]))
	as = 1
	*(*int32)(unsafe.Add(a, _consts[121])) = bO + as
	at = ai + as
	bj = *(*float64)(unsafe.Add(a, _consts[120]))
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
	aH = Fn1607(m, aG, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[121]))
	K = ca - b
	aI = K + b
	if K < aG {
		goto B
	}
	cb = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	ci = *(*float64)(unsafe.Add(a, _consts[122]))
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
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	cj = *(*float64)(unsafe.Add(a, _consts[122]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = T
	ck = *(*float64)(unsafe.Add(a, _consts[120]))
	be = c + aH*24 + base.I32_trunc_sat_f64_u(ck)
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = T - b
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = b
	w = aH
a:
	m.G0 = f + 16
	return w
l:
	b8 = *(*int32)(unsafe.Add(a, _consts[121]))
	b = b8
	goto A
o:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[121]))
	av = (bR + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bT = Fn3696(m, e, 0)
	a = m.M
	l = bT
c:
	ay = 2147483647
	if uint32(l) < uint32(ay) {
		goto U
	}
	I = ay
V:
	bk = *(*float64)(unsafe.Add(a, _consts[122]))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto k
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[121]))
	az = b2 << 3
	if az == b1 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, aA+I, aA+base.I32_trunc_sat_f64_u(bk), az)
k:
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	b3 = 0
	*(*float64)(unsafe.Add(a, _consts[122])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[123])) = e
O:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[121]))
	ch = *(*float64)(unsafe.Add(a, _consts[122]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = b7 + 1
	bl = *(*float64)(unsafe.Add(a, _consts[120]))
	V = bl
	J = base.I32_trunc_sat_f64_u(bl)
	goto d
e:
	bz = Fn3683(m, o)
	a = m.M
	ak = bz
	goto t
r:
	o = base.F64_convert_i32_s(D)
	goto s
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[119]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[8]))))
	E = al * 12
	g = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	if uint32(bB) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9]))) = g + q
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if q == bC {
		k = g
		goto b
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bG+g, bF, q)
	k = g
	goto b
Y:
	bH = Fn3696(m, q, 0)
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
	bS = Fn3683(m, p)
	a = m.M
	aw = bS
	goto R
P:
	p = base.F64_convert_i32_s(G)
	goto Q
T:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[119]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[8]))))
	H = ax * 12
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	if uint32(bU) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = h + r
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	bX = 254
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(h)>>4)))) = uint8(bX)
	if r == bV {
		l = h
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bZ+h, bY, r)
	l = h
	goto c
Z:
	b0 = Fn3696(m, r, 0)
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
func Fn1751(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	if f <= c {
		e = l0
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, _consts[127]))
	if base.F64_eq(aa, float64(0)) != 0 {
		goto f
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*float64)(unsafe.Add(a, _consts[128]))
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
	Fn1752(m, b+32)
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
	O = *(*int32)(unsafe.Add(a, _consts[126]))
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	Q = *(*int32)(unsafe.Add(a, _consts[129]))
	R = *(*int32)(unsafe.Add(a, _consts[130]))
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
	ae = *(*float64)(unsafe.Add(a, _consts[128]))
	z = g + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, _consts[127]))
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
	*(*int32)(unsafe.Add(a, _consts[125])) = d + 1
	k = Z
d:
	B = Fn1607(m, 10, k)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, _consts[120]))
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
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*float64)(unsafe.Add(a, _consts[128]))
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
	*(*int32)(unsafe.Add(a, _consts[125])) = v
	w = v
	x = V
	goto e
j:
	t = 1
	K = 0
	u = c + t
	*(*int32)(unsafe.Add(a, _consts[125])) = u
	d = u
	h = f
	i = K
	j = t
	goto c
i:
	r = 1
	s = c + r
	*(*int32)(unsafe.Add(a, _consts[125])) = s
	w = s
	x = r
	goto e
b:
	return 0
k:
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if T&144 == S {
		e = l0
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = 4676432959652233216
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1718(m, l0, b)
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
func Fn1813(m *base.Module) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[132]))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[132])) = 1
	e = 4679800763768111104
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn1767(m, a+304, a+160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4678548420024074240
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	i = 4679814507663458304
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
	Fn1531(m, a+240, a+144, a+128, a+112, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 4679813957907644416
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
	A = *(*int64)(unsafe.Add(b, _consts[106]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn1814(m, a+240, a+96, a+80, a+64, a+48, 3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4645322278144311296
	t = Fn1815(m)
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
	Fn1531(m, a+240, a+32, a+16, a, 0)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = a + 320
	return 73696
a:
	return 0
}
func Fn1819(m *base.Module) int32 {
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
	q = *(*int32)(unsafe.Add(b, _consts[133]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[133])) = 1
	d = 4679801863279738880
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1767(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4678076729535758336
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4679844194477408256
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
	Fn1531(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4678077829047386112
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4679844744233222144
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
	Fn1531(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4645322278144311296
	u = Fn1820(m)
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
	Fn1531(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 73712
a:
	return 0
}
func Fn1840(m *base.Module) int32 {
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
	q = *(*int32)(unsafe.Add(b, _consts[134]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[134])) = 1
	d = 4679809010105319424
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1767(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4678627584861274112
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4680227924035502080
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
	Fn1531(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4678629783884529664
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4680228473791315968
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
	Fn1531(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4645322278144311296
	u = Fn1841(m)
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
	Fn1531(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 73816
a:
	return 0
}
func Fn1885(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, j, v, b, f, k, w, x, y, z, l, A, c, n, B, C int32
	var D, E, g, o, d, F, G, H, p, q, I, J, K, L, N, r int32
	var h, O, P, X, Q, i, s, Y, R, t, S, T, U, e, V, W int32
	var Z float64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 5 {
		U = 0
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = base.I32_trunc_sat_f64_u(Z)
	v = 2147483647
	if uint32(j) < uint32(v) {
		goto c
	}
	b = v
d:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(f+j)))
	if u != 67 {
		goto e
	}
	w = 1
	x = k << (uint(w) % 32)
	if w <= x {
		goto f
	}
	e = 374761393
a:
	V = (int32(uint32(e)>>15) ^ e) * -2048144777
	W = (int32(uint32(V)>>13) ^ V) * -1028477379
	return int32(uint32(W)>>16) ^ W
b:
	return U
c:
	b = j
	goto d
e:
	r = b + k
	if k < 4 {
		i = b
		s = 374761393
		goto g
	}
	h = b
	O = 374761393
h:
	P = h + 4
	X = *(*int32)(unsafe.Add(a, uint32(f+4+h)))
	Q = base.I32_rotl(X*-1028477379+O, int32(17)) * 668265263
	if h+8 <= r {
		h = P
		O = Q
		goto h
	}
	i = P
	s = Q
g:
	if r == i {
		t = s
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+i)+4))
	R = -1
	t = base.I32_rotl(Y&int32(int64(R<<(uint((r-i)<<3)%32))^int64(R))*-1028477379+s, int32(17)) * 668265263
i:
	S = (int32(uint32(t)>>15) ^ t) * -2048144777
	T = (int32(uint32(S)>>13) ^ S) * -1028477379
	U = int32(uint32(T)>>16) ^ T
	goto b
f:
	y = x + b
	z = 0
	l = z
	A = z
	c = b + 2
	n = 374761393
j:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f+c+2))))
	C = int32(int64(B&255<<(uint(l)%32)) | int64(A))
	D = l + 8
	if D != 32 {
		g = D
		o = C
		d = n
		goto k
	}
	E = 0
	g = E
	o = E
	d = base.I32_rotl(C*-1028477379+n, int32(17)) * 668265263
k:
	F = int32(uint32(B) >> 8)
	if F == 0 {
		p = g
		q = o
		goto l
	}
	G = int32(int64(F<<(uint(g)%32)) | int64(o))
	H = g + 8
	if H == 32 {
		goto m
	}
	p = H
	q = G
l:
	if y <= c {
		goto n
	}
	K = p
	L = q
	N = d
o:
	l = K
	A = L
	c = c + 2
	n = N
	goto j
n:
	if p == 0 {
		e = d
		goto a
	}
	e = base.I32_rotl(q*-1028477379+d, int32(17)) * 668265263
	goto a
m:
	I = base.I32_rotl(G*-1028477379+d, int32(17)) * 668265263
	J = 0
	if c < y {
		K = J
		L = J
		N = I
		goto o
	}
	e = I
	goto a
}
func Fn1886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, k, y, b, l, z, A, B, C, D, n, d, o int32
	var E, F, G, H, p, g, e, I, J, K, q, r, L, N, O, P int32
	var Q, s, h, R, S, aa, T, i, t, ab, U, u, V, W, f, X int32
	var Y, j, Z int32
	var ac float64
	c = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, q, g, i, f, R, S, T, U, V, W, r, h, s, b, X int32
	var t, Y, j, u, v, Z, e, aa, w, ab, k, x, y, z, ac, A int32
	var B, ad, C, D, ae, af, ag, ah, ai, aj, l, ak, al, am, n, an int32
	var ao, E, ap, aq, ar int32
	var c, d float64
	var F, G, H, I, J, o, K, L, N, O, P, p, as, at, au int64
	Q = l2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[8]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(R) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = f + g
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = -2
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	if g == 0 {
		r = f
		goto d
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, V+f, U, g)
	h = f
k:
	s = 2147483647
	if uint32(h) < uint32(s) {
		goto l
	}
	b = s
m:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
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
	o = I
e:
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Z + b
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto r
	}
	O = N
s:
	p = O
f:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	as = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	if h == z {
		goto a
	}
	ac = 0
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	if A == ac {
		goto a
	}
	B = int32(uint32(b) >> 4)
	if uint32(b) < uint32(A) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	C = int32(uint32(b) >> 5)
	D = ad + C&67108608 + C&224
	at = *(*int64)(unsafe.Add(a, uint32(D)))
	au = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(B))%64))&(au^-1) == 0 {
		goto u
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(b)>>9)))) = uint8(af)
u:
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+B))))
	switch ah + -246 {
	case 0, 2:
		goto a
	default:
	}
	ai = 248
	aj = *(*int32)(unsafe.Add(a, _consts[102]))
	l = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+l))))
	switch ak + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
a:
	return b
d:
	h = r
	goto k
j:
	W = Fn3696(m, g, 0)
	a = m.M
	r = W
	goto d
l:
	b = h
	goto m
b:
	o = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
y:
	o = base.I64_extend_i32_u(v) | -2212217395085312
	goto e
o:
	I = 9221120237041090560
	goto p
g:
	X = 0
	t = Fn3674(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	j = t + Y
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto z
	}
	u = 2
A:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = t
	goto y
z:
	u = 1
	goto A
c:
	p = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
C:
	p = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
r:
	O = 9221120237041090560
	goto s
h:
	aa = 0
	w = Fn3674(m, aa, 4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	k = w + ab
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	y = w
	goto C
D:
	x = 1
	goto E
i:
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(b)>>4)))) = uint8(ai)
	goto a
w:
	if b&8191 != 0 {
		goto a
	}
	goto i
v:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[103]))
	n = am + l*12
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if an&8 == al {
		E = l
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = ao
F:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aq = base.I32_rem_u_s(b-E<<13, ap)
	if aq == 0 {
		goto i
	}
	goto a
	goto a
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var y, a, z, A, B, C, h, i, j, D, E, k, l, n int32
	var o, p, F, G, H, I, J, K, q, L, N, O, P, Q, R int64
	var r, S, c, s, f, t, u, d, v, g, w, x, e float64
	y = m.G0
	a = y - 160
	m.G0 = a
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	if 4294965248 <= uint32(l3+-57344) {
		goto c
	}
	e = float64(0)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 160
	return
c:
	if 56319 < uint32(l3) {
		goto d
	}
	r = base.F64_convert_i32_s(l2 + 1)
	z = *(*int32)(unsafe.Add(b, _consts[3]))
	S = *(*float64)(unsafe.Add(b, uint32(l1)))
	A = *(*int32)(unsafe.Add(b, uint32(z+base.I32_trunc_sat_f64_u(S))))
	if base.F64_ne(r, base.F64_convert_i32_s(A)) != 0 {
		goto e
	}
	e = float64(1)
	goto a
d:
	if l2 != 0 {
		goto f
	}
	e = float64(1)
	goto a
e:
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = r
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn1654(m, a+144, a+32, a+16)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if I == 1 {
		h = a + 144
		goto g
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn1523(m, a+112, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = a + 112
g:
	c = *(*float64)(unsafe.Add(b, uint32(h)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if j&64512 != 56320 {
		goto j
	}
	u = float64(0)
k:
	e = u
	goto a
b:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		i = 0
		goto l
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto m
	}
	t = f
n:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
l:
	j = i
	goto i
m:
	t = base.F64_add(f, s)
	goto n
j:
	u = float64(1)
	goto k
f:
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_s(l2 + -1)
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	Fn1654(m, a+144, a+80, a+64)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if P == 1 {
		k = a + 144
		goto o
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	Fn1523(m, a+112, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = a + 112
o:
	d = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
q:
	if n&64512 != 55296 {
		goto r
	}
	x = float64(0)
s:
	e = x
	goto a
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto t
	}
	v = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), v)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto u
	}
	w = g
v:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
t:
	n = l
	goto q
u:
	w = base.F64_add(g, v)
	goto v
r:
	x = float64(1)
	goto s
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[99]))
	if aI != 0 {
		goto j
	}
	Fn3698(m)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[119]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	z = R * 12
	e = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aV) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = e + p
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bq = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bq) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[138]))
	aU = Fn3668(m, aT, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = d + o
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = -2
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(d)>>4)))) = uint8(aO)
	if o == 0 {
		y = d
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, aQ+d, aP, o)
	y = d
	goto b
j:
	aJ = 0
	bm = *(*int64)(unsafe.Add(a, _consts[139]))
	bn = *(*int64)(unsafe.Add(a, _consts[140]))
	ap = bm + bn
	I = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	bo = *(*int64)(unsafe.Add(a, _consts[142]))
	if bo < 51 {
		K = I
		goto w
	}
	bp = *(*int64)(unsafe.Add(a, _consts[143]))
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
	au = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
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
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, ap)
	a = m.M
H:
	if uint32(i) < 8193 {
		goto I
	}
	aK = Fn3718(m, i, 0)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[119]))))
	aL = Fn3716(m, w)
	a = m.M
	if aL == 0 {
		goto u
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[99]))
	if a0 != 0 {
		goto J
	}
	Fn3698(m)
	a = m.M
	goto g
K:
	k = C
	goto a
L:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	bv = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bv) >> 20)
	bb = *(*int32)(unsafe.Add(a, _consts[138]))
	bc = Fn3668(m, bb, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = g + q
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	a6 = -2
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(g)>>4)))) = uint8(a6)
	if q == 0 {
		C = g
		goto c
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, a8+g, a7, q)
	C = g
	goto c
J:
	a1 = 0
	br = *(*int64)(unsafe.Add(a, _consts[139]))
	bs = *(*int64)(unsafe.Add(a, _consts[140]))
	ay = br + bs
	L = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	bt = *(*int64)(unsafe.Add(a, _consts[142]))
	if bt < 51 {
		O = L
		goto N
	}
	bu = *(*int64)(unsafe.Add(a, _consts[143]))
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
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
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
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, ay)
	a = m.M
Y:
	if uint32(j) < 8193 {
		goto Z
	}
	a2 = Fn3718(m, j, 0)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[119]))))
	a3 = Fn3716(m, A)
	a = m.M
	if a3 == 0 {
		goto L
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	B = A * 12
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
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
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn3694(m, 42, 49680)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 49624)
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
	C = Fn2123(m, b+96, b+80, g)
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
	Fn3633(m, b+112, b+64, b+48, b+32, b+16, b)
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
func Fn2273(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u, v int32
	var w, f float64
	var d, g, x, y, c, z, A, h, e, i, j, k, l, B, C int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(o-(a+208)) < 131073 {
		goto c
	}
	Fn1427(m, a+208)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if q != 0 {
		goto d
	}
	w = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	x = *(*int64)(unsafe.Add(b, _consts[144]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, _consts[145]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn2464(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	m.G0 = a + 2336
	return
a:
	return
b:
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = h
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = i
	j = 4690644697197051904
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = e
	l = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	Fn1518(m, a+2320, a+160, a+144, a+128, a+112)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	Fn3692(m, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*float64)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	switch s {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn1909(m, l0, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto b
	}
	goto e
h:
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, h, i, g, d, s, t, u, v, c, w, j int32
	var e, k, x, y, z, l, A, B, C, D, E int32
	var f, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, n, W int64
	var X float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2272(m, b+176, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	g = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(s) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + i
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = 72
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(d)>>4)))) = uint8(u)
	c = d
e:
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	e = j + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, j+k, int32(0), int32(32))
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn3806(m, b+128, b+80, 401904, 1713608)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 0 {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn3806(m, b+160, b+64, 401904, 1713680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	l = 0
	A = Fn3786(m, b+48, l, l)
	a = m.M
	if A != 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn3806(m, b+144, b+32, 401904, 1713752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	C = 0
	Fn3771(m, c, C, b+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn2270(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
d:
	v = Fn3696(m, i, 72)
	a = m.M
	c = v
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4690170945124433920
	goto g
}
func Fn2309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, h, i, g, d, s, t, u, v, c, w, j int32
	var e, k, x, y, z, l, A, B, C, D, E int32
	var f, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, n, W int64
	var X float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2272(m, b+176, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	g = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(s) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + i
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = 72
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(d)>>4)))) = uint8(u)
	c = d
e:
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	e = j + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, j+k, int32(0), int32(32))
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn3806(m, b+128, b+80, 401912, 1713824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 0 {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn3806(m, b+160, b+64, 401912, 1713896)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	l = 0
	A = Fn3786(m, b+48, l, l)
	a = m.M
	if A != 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn3806(m, b+144, b+32, 401912, 1713968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	C = 0
	Fn3771(m, c, C, b+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn2270(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
d:
	v = Fn3696(m, i, 72)
	a = m.M
	c = v
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4690176305243619328
	goto g
}
func Fn2311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, h, i, g, d, s, t, u, v, c, w, j int32
	var e, k, x, y, z, l, A, B, C, D, E int32
	var f, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, n, W int64
	var X float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2272(m, b+176, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	g = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(s) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + i
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = 72
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(d)>>4)))) = uint8(u)
	c = d
e:
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	e = j + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, j+k, int32(0), int32(32))
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn3806(m, b+128, b+80, 401952, 1714616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 0 {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn3806(m, b+160, b+64, 401952, 1714688)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	l = 0
	A = Fn3786(m, b+48, l, l)
	a = m.M
	if A != 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn3806(m, b+144, b+32, 401952, 1714760)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	C = 0
	Fn3771(m, c, C, b+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn2270(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
d:
	v = Fn3696(m, i, 72)
	a = m.M
	c = v
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4690666412551700480
	goto g
}
func Fn2349(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var r, s, f, g, h, i, t, u, v, w, c, d, e, x, y, z int64
	var A, B, C, D, E int64
	j = m.G0
	a = j - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+320)) < 131073 {
		goto b
	}
	Fn1427(m, a+320)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(b, _consts[148]))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = *(*int64)(unsafe.Add(b, _consts[149]))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	Fn1511(m, a+288, 2)
	b = m.M
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	g = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = 4692276784769531904
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	Fn1777(m, a+240, a+160, a+144, 132808088)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	Fn1786(m, a+256, a+128, a+112)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	d = 4692276784769531904
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	Fn2318(m, a+256, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn2224(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2368
		return
	}
a:
	return
}
func Fn2382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, e int32
	var f, g, v, w, x, y, z, h, A, B, C, D, E, c, F, G int64
	var H, I, J, K, i, d, L int64
	var N, O, j, k float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4649966615260037120
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != g {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(N, float64(768)) == 0 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2224
	return
a:
	return
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	F = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn2475(m, b+144, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn2471(m, b+2208, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	j = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	e = base.I32_wrap_i64(i) | base.I32_trunc_sat_f64_u(j)
	if e != 0 {
		goto h
	}
	d = 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	if e != 0 {
		goto j
	}
	k = float64(230)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4650942981585502208
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A != h {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(O, float64(879)) != 0 {
		goto b
	}
	goto e
f:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	p = Fn3800(m, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	goto d
l:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	r = Fn3800(m, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto e
	}
	goto b
h:
	d = i
	goto i
j:
	k = j
	goto k
}
func Fn2445(m *base.Module, l0 int32, l1 int32) int64 {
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
	o = Fn2438(m, l0)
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
	t = Fn2438(m, l0)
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
	B = Fn2438(m, l0)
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
	H = Fn2438(m, l0)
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
	O = Fn2438(m, l0)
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
func Fn2452(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, v, w, d, x, y, z, A, e, h, b, f, B, C, i int32
	var D, E, F, j, k, G, c, l, n, H, I, o, J, K, L, p int32
	var q, N, r int32
	var O, s, P, t int64
	_, _, _, _ = E, K, O, P
	if l0 != 0 {
		goto c
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[152]))
	if u == g {
		d = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	w = Fn2452(m, v)
	a = m.M
	d = w
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	if y == x {
		e = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	A = Fn2452(m, z)
	a = m.M
	e = A | d
e:
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	if h == 0 {
		n = e
		goto f
	}
	b = h
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == C {
		c = f
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, i, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		goto h
	}
	c = -1
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l != 0 {
		b = l
		f = c
		goto g
	}
	n = c
f:
	return n
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == I {
		goto b
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, o)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto b
	}
	return -1
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == k {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = m.T0[G].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(j-k), 1)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	c = f
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(p-q), 1)
	a = m.M
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t
	return r
}
func Fn2479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, t, I, g, J, e, i, p, h, u, K, v, w int32
	var q, j, L, N, O, P, f, x, r, y, z, k, s, d, l, A int32
	var B, C, Q, R, S, T, D, E, U, V, W, n, X, Y int32
	var o, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, c int64
	var an, ao, ap, aq int64
	var ar, as float64
	_ = Y
	F = m.G0
	b = F - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 195 {
		goto h
	}
	if t != 67 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn2217(m, l0, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = b + 2304
	return
a:
	return
j:
	W = m.G0
	n = W - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561850
	X = *(*int32)(unsafe.Add(a, _consts[138]))
	Y = Fn3668(m, X, 33561868, n)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn3806(m, b+176, b+112, 497368, 1723336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R == 6 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn2474(m, b+160, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto d
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	g = b + 144
	J = m.G0
	e = J - 32
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*float64)(unsafe.Add(a, uint32(g)))
	p = base.I32_trunc_sat_f64_u(ar)
	h = *(*int32)(unsafe.Add(a, uint32(i+p)))
	u = h + 6
	if uint32(u) < 8193 {
		goto l
	}
	K = Fn3696(m, u, 195)
	a = m.M
	f = K
f:
	*(*int32)(unsafe.Add(a, uint32(i+f))) = h
	if h < 1 {
		goto m
	}
	x = 2147483647
	if uint32(p) < uint32(x) {
		goto n
	}
	r = x
o:
	y = 2147483647
	if uint32(f) < uint32(y) {
		goto p
	}
	z = y
q:
	k = z
	s = r
r:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+s))))
	if uint32(d) < 97 {
		l = d
		goto b
	}
	if uint32(d) <= 122 {
		goto s
	}
	if uint32(d) < 224 {
		goto t
	}
	switch d + -247 {
	case 0:
		l = d
		goto b
	default:
	case 8:
		goto u
	}
s:
	l = d + -32
b:
	*(*uint8)(unsafe.Add(a, uint32(i+k)+4)) = uint8(l)
	A = k + 1
	if A < k {
		goto v
	}
	B = A
w:
	C = s + 1
	if C < r+h {
		k = B
		s = C
		goto r
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
g:
	m.G0 = e + 32
	goto d
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[119]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[8]))))
	q = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if !(uint32(L) <= uint32(j)) {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = j + w
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = 195
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(j)>>4)))) = uint8(O)
		f = j
		goto f
	}
	P = Fn3696(m, w, 195)
	a = m.M
	f = P
	goto f
n:
	r = p
	goto o
p:
	z = f
	goto q
t:
	if d == 223 {
		goto x
	}
	if d != 181 {
		l = d
		goto b
	}
x:
	af = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	Fn1687(m, l0, e+16, 1)
	a = m.M
	goto g
u:
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	Fn1687(m, l0, e, 1)
	a = m.M
	goto g
v:
	B = 2147483647
	goto w
k:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = base.I32_trunc_sat_f64_u(as)
	E = *(*int32)(unsafe.Add(a, uint32(T+D)))
	if 2646 <= uint32(E) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	U = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[155])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(D), b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, r, J, g, l, f, s, K, t, u, n, h, L int32
	var N, O, P, e, v, o, w, x, p, i, d, y, z, A, q, B int32
	var C, D, Q, R, S, T, E, F, U, V, W, j, X, Y int32
	var k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, c, aj, ak, al, am int64
	var an, ao float64
	_ = Y
	G = m.G0
	b = G - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 195 {
		goto g
	}
	if r != 67 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn2076(m, l0, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = b + 2304
	return
a:
	return
i:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561850
	X = *(*int32)(unsafe.Add(a, _consts[138]))
	Y = Fn3668(m, X, 33561868, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn3806(m, b+176, b+112, 497384, 1723408)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R == 6 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn2474(m, b+160, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto c
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*float64)(unsafe.Add(a, uint32(b+144)))
	l = base.I32_trunc_sat_f64_u(an)
	f = *(*int32)(unsafe.Add(a, uint32(g+l)))
	s = f + 6
	if uint32(s) < 8193 {
		goto k
	}
	K = Fn3696(m, s, 195)
	a = m.M
	e = K
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(g+e))) = f
	if f < 1 {
		goto l
	}
	v = 2147483647
	if uint32(l) < uint32(v) {
		goto m
	}
	o = v
n:
	w = 2147483647
	if uint32(e) < uint32(w) {
		goto o
	}
	x = w
p:
	p = o
	i = x
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+p))))
	if 90 < uint32(d) {
		goto r
	}
	if 64 < uint32(d) {
		goto s
	}
	y = d
t:
	q = y
f:
	*(*uint8)(unsafe.Add(a, uint32(g+i)+4)) = uint8(q)
	B = i + 1
	if B < i {
		goto u
	}
	C = B
v:
	D = p + 1
	if D < o+f {
		p = D
		i = C
		goto q
	}
l:
	goto c
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[119]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	n = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if !(uint32(L) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = h + u
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = 195
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(h)>>4)))) = uint8(O)
		e = h
		goto e
	}
	P = Fn3696(m, u, 195)
	a = m.M
	e = P
	goto e
m:
	o = l
	goto n
o:
	x = e
	goto p
r:
	if uint32(d) < 192 {
		q = d
		goto f
	}
	if d != 215 {
		goto w
	}
	z = d
x:
	if uint32(d) < 223 {
		goto y
	}
	A = d
z:
	q = A
	goto f
s:
	y = d + 32
	goto t
w:
	z = d + 32
	goto x
y:
	A = z
	goto z
u:
	C = 2147483647
	goto v
j:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+176))
	E = base.I32_trunc_sat_f64_u(ao)
	F = *(*int32)(unsafe.Add(a, uint32(T+E)))
	if 2646 <= uint32(F) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	U = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[155])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(E), b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, f, g, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, c, H, I, J, K int64
	var L float64
	_ = w
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn3806(m, b+176, b+112, 497416, 1724344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if p == 6 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2474(m, b+160, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
d:
	m.G0 = b + 2304
	return
a:
	return
h:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	w = Fn3668(m, v, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn1953(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn2003(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = base.I32_trunc_sat_f64_u(L)
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if 2646 <= uint32(g) {
		goto h
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[155])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, v, Q, R, q, i, w, d, x, y, z, e, r int32
	var A, j, s, B, f, g, t, k, h, C, S, D, E, u, l, T int32
	var U, V, W, n, F, G, H, I, J, X, Y, Z, aa, K, L, ab int32
	var ac, ad, o, ae, af int32
	var p, ag, ah, ai, aj, ak, al, am, an, ao, ap, c, aq, ar, as, at int64
	var au, av float64
	_ = af
	N = m.G0
	b = N - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+192)) < 131073 {
		goto d
	}
	Fn1427(m, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 195 {
		goto j
	}
	if v != 67 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn2218(m, l0, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 2304
	return
a:
	return
l:
	ad = m.G0
	o = ad - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561850
	ae = *(*int32)(unsafe.Add(a, _consts[138]))
	af = Fn3668(m, ae, 33561868, o)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn3806(m, b+176, b+112, 497456, 1724704)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y == 6 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn2474(m, b+160, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto e
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = base.I32_trunc_sat_f64_u(au)
	w = q + i
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d < 1 {
		f = d
		g = R
		goto b
	}
	x = 2147483647
	if uint32(i) < uint32(x) {
		goto n
	}
	y = x
o:
	z = y + q
	e = 0
p:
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
		goto q
	}
	f = d
	g = e
b:
	if g != 0 {
		t = f
		k = g
		goto g
	}
	if f == d {
		J = i
		goto r
	}
	t = f
	k = g
g:
	h = t - k
	C = h + 6
	if uint32(C) < 8193 {
		goto s
	}
	S = Fn3696(m, C, 195)
	a = m.M
	n = S
h:
	F = q + n
	if h == 0 {
		goto t
	}
	G = 4
	base.MemoryCopy(m, F+G, w+k+G, h)
t:
	H = 0
	if H < h {
		goto u
	}
	I = H
v:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = n
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto e
n:
	y = i
	goto o
q:
	j = d
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z+3+j))))
	if uint32(s+-9) < 5 {
		goto i
	}
	if s == 160 {
		goto i
	}
	if s != 32 {
		f = j
		g = e
		goto b
	}
i:
	B = j + -1
	if e < B {
		j = B
		goto w
	}
	f = e
	g = e
	goto b
x:
	t = d
	k = d
	goto g
c:
	A = e + 1
	if d != A {
		e = A
		goto p
	}
	goto x
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[119]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	u = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if !(uint32(T) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = l + E
		U = *(*int32)(unsafe.Add(a, _consts[11]))
		V = 195
		*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l)>>4)))) = uint8(V)
		n = l
		goto h
	}
	W = Fn3696(m, E, 195)
	a = m.M
	n = W
	goto h
u:
	I = h
	goto v
m:
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = base.I32_trunc_sat_f64_u(av)
	L = *(*int32)(unsafe.Add(a, uint32(aa+K)))
	if 2646 <= uint32(L) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	ab = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[155])))
	m.T0[ab].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(K), b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, n, P, g, o, p, Q, q, R, h, r, s, S int32
	var t, T, i, u, v, U, V int32
	var c, d, e float64
	var w, x, y, z, A, j, B, C, D, E, F, k, G, H, I, J int64
	var K, l, f, W, X, Y, Z int64
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 33 {
		goto k
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	j = z
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	k = E
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	l = J
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn2513(m, l0, b+32, b+16, b, 3, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	m.G0 = b + 96
	return
k:
	Fn3694(m, 42, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
u:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
v:
	j = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
m:
	z = 9221120237041090560
	goto n
h:
	O = 0
	n = Fn3674(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	g = n + P
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto w
	}
	o = 2
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto v
w:
	o = 1
	goto x
b:
	k = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
z:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
p:
	E = 9221120237041090560
	goto q
i:
	Q = 0
	q = Fn3674(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	h = q + R
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto A
	}
	r = 2
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto z
A:
	r = 1
	goto B
c:
	l = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
D:
	l = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
s:
	J = 9221120237041090560
	goto t
j:
	S = 0
	t = Fn3674(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	i = t + T
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto E
	}
	u = 2
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto D
E:
	u = 1
	goto F
g:
	return
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2513(m, l0, b+80, b+64, b+48, c, j)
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
	n = Fn1421(m, A+16, 4)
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
	Fn2513(m, l0, b+32, b+16, b, c, d)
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
	ag = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156]))) = h
z:
	goto b
g:
	l = c
	goto h
i:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = 48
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
	ah = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158]))) = h
	goto d
}
func Fn3703(m *base.Module, l0 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, _consts[159]))
	if br == bq {
		P = bq
		goto a
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[160]))
	H = int32(uint32(eg) >> 6)
	eh = *(*int32)(unsafe.Add(a, _consts[136]))
	bs = int32(uint32(eh) >> 19)
	if uint32(bs) < uint32(H) {
		goto k
	}
	bt = bs - H + 1
	I = H<<3 + 34169936
	aD = 0 - H<<6
T:
	as = *(*int64)(unsafe.Add(a, uint32(I)))
	if as == 0 {
		goto U
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = br + -1
	*(*int64)(unsafe.Add(a, uint32(I))) = (as + -1) & as
	bu = base.I32_wrap_i64(base.I64_ctz(as)) - aD
	*(*int32)(unsafe.Add(a, _consts[160])) = bu + 1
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))))
	if bX == 0 {
		goto W
	}
	bY = bX
X:
	bZ = bY + -1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))) = uint8(bZ)
	en = *(*int32)(unsafe.Add(a, uint32(k<<5+34235520+bZ&255<<2)))
	aO = 0
Y:
	r = en + aO
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(r+ep))) = uint8(eo)
	b0 = int32(uint32(r)>>3) & 536870904
	e8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[162]))) = int64(1)<<(uint(base.I64_extend_i32_u(r))%64) | e8
	eq = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = eq + 1
	er = *(*int32)(unsafe.Add(a, _consts[160]))
	if uint32(er) <= uint32(r) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = r
Z:
	b1 = aO + 1
	if k != b1 {
		aO = b1
		goto Y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[159]))
	if b5 == b4 {
		X = b4
		goto b
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[160]))
	Q = int32(uint32(et) >> 6)
	eu = *(*int32)(unsafe.Add(a, _consts[136]))
	b6 = int32(uint32(eu) >> 19)
	if uint32(b6) < uint32(Q) {
		goto m
	}
	b7 = b6 - Q + 1
	R = Q<<3 + 34169936
	aP = 0 - Q<<6
ab:
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	if at == 0 {
		goto ac
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = b5 + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = (at + -1) & at
	b8 = base.I32_wrap_i64(base.I64_ctz(at)) - aP
	*(*int32)(unsafe.Add(a, _consts[160])) = b8 + 1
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
	fg = *(*int64)(unsafe.Add(a, _consts[163]))
	dN = fg + F
	G = *(*int64)(unsafe.Add(a, _consts[143]))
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
	fh = *(*int64)(unsafe.Add(a, _consts[164]))
	dR = *(*int64)(unsafe.Add(a, _consts[165]))
	dS = *(*int64)(unsafe.Add(a, _consts[166]))
	dT = *(*int64)(unsafe.Add(a, _consts[167]))
	dU = *(*int64)(unsafe.Add(a, _consts[168]))
	dV = *(*int64)(unsafe.Add(a, _consts[169]))
	dW = *(*int64)(unsafe.Add(a, _consts[170]))
	dX = *(*int64)(unsafe.Add(a, _consts[171]))
	dY = *(*int64)(unsafe.Add(a, _consts[172]))
	if uint64(dY) < uint64(G) {
		goto ah
	}
	dZ = G
ai:
	eC = 0
	j = *(*int64)(unsafe.Add(a, _consts[173]))
	fi = *(*int64)(unsafe.Add(a, _consts[174]))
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
	fj = *(*int64)(unsafe.Add(a, _consts[175]))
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
	fk = *(*int64)(unsafe.Add(a, _consts[176]))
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
	fl = *(*int64)(unsafe.Add(a, _consts[177]))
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
	fm = *(*int64)(unsafe.Add(a, _consts[178]))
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
	fn = *(*int64)(unsafe.Add(a, _consts[179]))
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
	fo = *(*int64)(unsafe.Add(a, _consts[180]))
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
	fp = *(*int64)(unsafe.Add(a, _consts[181]))
	if j-fp < 8 {
		goto aL
	}
	d7 = aA
aM:
	fq = *(*int64)(unsafe.Add(a, _consts[142]))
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
	eE = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(eE) < 1073741825 {
		aa = eD
		goto h
	}
	aa = base.B2i32(67108864 < dN)
h:
	if aa == 0 {
		goto aP
	}
	Fn3704(m, 0)
	a = m.M
	if l0 != 1 {
		goto aQ
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[159]))
	if cD == cC {
		ai = cC
		goto c
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[160]))
	ab = int32(uint32(eG) >> 6)
	eH = *(*int32)(unsafe.Add(a, _consts[136]))
	cE = int32(uint32(eH) >> 19)
	if uint32(cE) < uint32(ab) {
		goto n
	}
	cF = cE - ab + 1
	ac = ab<<3 + 34169936
	a0 = 0 - ab<<6
aR:
	aB = *(*int64)(unsafe.Add(a, uint32(ac)))
	if aB == 0 {
		goto aS
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = cD + -1
	*(*int64)(unsafe.Add(a, uint32(ac))) = (aB + -1) & aB
	cG = base.I32_wrap_i64(base.I64_ctz(aB)) - a0
	*(*int32)(unsafe.Add(a, _consts[160])) = cG + 1
	y = cG
i:
	if y != 0 {
		ar = y
		goto g
	}
aP:
	c9 = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint64(F+base.I64_extend_i32_u(c9)) < 134217729 {
		D = c9
		goto aT
	}
	Fn3704(m, 0)
	a = m.M
	if l0 != 1 {
		goto aU
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[159]))
	if db == da {
		aq = da
		goto d
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[160]))
	aj = int32(uint32(eO) >> 6)
	eP = *(*int32)(unsafe.Add(a, _consts[136]))
	dc = int32(uint32(eP) >> 19)
	if uint32(dc) < uint32(aj) {
		goto o
	}
	dd = dc - aj + 1
	ak = aj<<3 + 34169936
	bb = 0 - aj<<6
aV:
	aC = *(*int64)(unsafe.Add(a, uint32(ak)))
	if aC == 0 {
		goto aW
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = db + -1
	*(*int64)(unsafe.Add(a, uint32(ak))) = (aC + -1) & aC
	de = base.I32_wrap_i64(base.I64_ctz(aC)) - bb
	*(*int32)(unsafe.Add(a, _consts[160])) = de + 1
	C = de
j:
	if C != 0 {
		ar = C
		goto g
	}
	eV = 0
	dH = *(*int32)(unsafe.Add(a, _consts[136]))
	if 134217728 < uint64(F+base.I64_extend_i32_u(dH)) {
		dJ = eV
		goto aX
	}
	D = dH
aT:
	bm = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(bm) <= uint32(D) {
		E = D
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(D+l0<<13) <= uint32(eW) {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = bm
	E = bm
p:
	bp = F + base.I64_extend_i32_u(E)
	fF = *(*int64)(unsafe.Add(a, _consts[184]))
	if uint64(bp) <= uint64(fF) {
		goto aY
	}
	ed = bp&70368743129088 + 1048576
	if 134217729 <= uint64(bp) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[184])) = ed
aY:
	dI = 13
	*(*int32)(unsafe.Add(a, _consts[136])) = E + l0<<(uint(dI)%32)
	ar = int32(uint32(E) >> (uint(dI) % 32))
g:
	eX = 0
	fG = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, _consts[163])) = fG + F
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
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	if bx == 0 {
		goto q
	}
	by = bx + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint8(by)
	ej = *(*int32)(unsafe.Add(a, uint32(l0<<5+by&255<<2)+uint32(_consts[185])))
	P = ej
	goto a
k:
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = bw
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
	bz = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(bz) < uint32(l0) {
		P = ek
		goto a
	}
	bA = 0
	aE = *(*int32)(unsafe.Add(a, _consts[186]))
	el = *(*int32)(unsafe.Add(a, _consts[99]))
	o = int32(uint32(el) >> 13)
	if uint32(o) < uint32(aE) {
		goto a0
	}
	bB = o
a1:
	em = *(*int32)(unsafe.Add(a, _consts[136]))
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
	e1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[162])))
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
	e3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[162])))
	if e3 == 0 {
		goto a8
	}
a7:
	e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[162])))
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
	e5 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[162])))
	dL = -2
	*(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[162]))) = e5 & base.I64_rotl(dL, base.I64_extend_i32_u(q))
	bT = q + 1
	bU = int32(uint32(bT)>>(uint(bQ)%32)) & bR
	e6 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[162]))) = e6 & base.I64_rotl(dL, base.I64_extend_i32_u(bT))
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
	e7 = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[162]))) = e7 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aN))
be:
	*(*int32)(unsafe.Add(a, _consts[159])) = bz - l0
bc:
	*(*int32)(unsafe.Add(a, _consts[186])) = O + l0
	l = O
	goto e
a0:
	bB = aE
	goto a1
a2:
	p = bB
	goto a3
s:
	e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[162])))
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
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	if cb == 0 {
		goto x
	}
	cc = cb + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint8(cc)
	ew = *(*int32)(unsafe.Add(a, uint32(l0<<5+cc&255<<2)+uint32(_consts[185])))
	X = ew
	goto b
m:
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = ca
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
	cd = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(cd) < uint32(l0) {
		X = ex
		goto b
	}
	ce = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[186]))
	ey = *(*int32)(unsafe.Add(a, _consts[99]))
	s = int32(uint32(ey) >> 13)
	if uint32(s) < uint32(aQ) {
		goto bh
	}
	cf = s
bi:
	ez = *(*int32)(unsafe.Add(a, _consts[136]))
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
	e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3))+uint32(_consts[162])))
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
	fb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[162])))
	if fb == 0 {
		goto bp
	}
bo:
	fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&536870904)+uint32(_consts[162])))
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
	fd = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[162])))
	dM = -2
	*(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[162]))) = fd & base.I64_rotl(dM, base.I64_extend_i32_u(u))
	cx = u + 1
	cy = int32(uint32(cx)>>(uint(cu)%32)) & cv
	fe = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[162]))) = fe & base.I64_rotl(dM, base.I64_extend_i32_u(cx))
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
	ff = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[162]))) = ff & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aZ))
bv:
	*(*int32)(unsafe.Add(a, _consts[159])) = cd - l0
bt:
	*(*int32)(unsafe.Add(a, _consts[186])) = W + l0
	Y = W
	goto f
bh:
	cf = aQ
	goto bi
bj:
	t = cf
	goto bk
z:
	fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&536870904)+uint32(_consts[162])))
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
	eY = *(*int32)(unsafe.Add(a, _consts[138]))
	eZ = m.G0
	dK = 16
	bn = eZ - dK
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = n
	e0 = Fn3653(m, eY, 33561988, n)
	a = m.M
	m.G0 = bn + dK
	Fn3666(m)
	a = m.M
	Fn2436(m)
	a = m.M
	Fn2413(m, 1)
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
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	if cJ == 0 {
		goto E
	}
	cK = cJ + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint8(cK)
	eJ = *(*int32)(unsafe.Add(a, uint32(l0<<5+cK&255<<2)+uint32(_consts[185])))
	ai = eJ
	goto c
n:
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = cI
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
	cL = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(cL) < uint32(l0) {
		ai = eK
		goto c
	}
	cM = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[186]))
	eL = *(*int32)(unsafe.Add(a, _consts[99]))
	v = int32(uint32(eL) >> 13)
	if uint32(v) < uint32(a1) {
		goto by
	}
	cN = v
bz:
	eM = *(*int32)(unsafe.Add(a, _consts[136]))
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
	fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[162])))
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
	ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3))+uint32(_consts[162])))
	if ft == 0 {
		goto bG
	}
bF:
	fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870904)+uint32(_consts[162])))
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
	fv = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[162])))
	eb = -2
	*(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[162]))) = fv & base.I64_rotl(eb, base.I64_extend_i32_u(x))
	c5 = x + 1
	c6 = int32(uint32(c5)>>(uint(c2)%32)) & c3
	fw = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[162]))) = fw & base.I64_rotl(eb, base.I64_extend_i32_u(c5))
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
	fx = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[162]))) = fx & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
bM:
	*(*int32)(unsafe.Add(a, _consts[159])) = cL - l0
bK:
	*(*int32)(unsafe.Add(a, _consts[186])) = ah + l0
	y = ah
	goto i
by:
	cN = a1
	goto bz
bA:
	w = cN
	goto bB
G:
	fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&536870904)+uint32(_consts[162])))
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
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	if dh == 0 {
		goto L
	}
	di = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint8(di)
	eR = *(*int32)(unsafe.Add(a, uint32(l0<<5+di&255<<2)+uint32(_consts[185])))
	aq = eR
	goto d
o:
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = dg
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
	dj = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(dj) < uint32(l0) {
		aq = eS
		goto d
	}
	dk = 0
	bc = *(*int32)(unsafe.Add(a, _consts[186]))
	eT = *(*int32)(unsafe.Add(a, _consts[99]))
	z = int32(uint32(eT) >> 13)
	if uint32(z) < uint32(bc) {
		goto bP
	}
	dl = z
bQ:
	eU = *(*int32)(unsafe.Add(a, _consts[136]))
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
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3))+uint32(_consts[162])))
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
	fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3))+uint32(_consts[162])))
	if fA == 0 {
		goto bX
	}
bW:
	fB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&536870904)+uint32(_consts[162])))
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
	fC = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[162])))
	ec = -2
	*(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[162]))) = fC & base.I64_rotl(ec, base.I64_extend_i32_u(B))
	dD = B + 1
	dE = int32(uint32(dD)>>(uint(dA)%32)) & dB
	fD = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[162]))) = fD & base.I64_rotl(ec, base.I64_extend_i32_u(dD))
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
	fE = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[162]))) = fE & base.I64_rotl(int64(-2), base.I64_extend_i32_u(bl))
b3:
	*(*int32)(unsafe.Add(a, _consts[159])) = dj - l0
b1:
	*(*int32)(unsafe.Add(a, _consts[186])) = ap + l0
	C = ap
	goto j
bP:
	dl = bc
	goto bQ
bR:
	A = dl
	goto bS
N:
	fz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870904)+uint32(_consts[162])))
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
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, d, z, k, b, g, l, e, f, A, B, C, D, h, n int32
	var i, o, E, F, p, j, G, c, q, H, I, r, J, K, s int32
	var t, u, L, v, N, O, P, w, Q int64
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	d = y + l0<<8&134217472
	t = *(*int64)(unsafe.Add(a, uint32(d)+16))
	u = t & 1
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	k = z + l0*12
	b = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l1 == x {
		goto c
	}
	if base.I32_wrap_i64(u) == 0 {
		L = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = L + base.I64_extend_i32_u(b)<<13
		return
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t & -2
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.I32_wrap_i64(v)&1 != 0 {
		goto d
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(g)
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N & -2
	if b == g {
		goto a
	}
	l = b & 3
	if uint32(b) < 4 {
		n = g
		goto e
	}
	e = 0
f:
	f = 0
	A = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(A+l0+e))) = uint8(f)
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(B+l0+e+1))) = uint8(f)
	C = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(C+l0+e+2))) = uint8(f)
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(D+l0+e+3))) = uint8(f)
	h = e + 4
	if b&-4 != h {
		e = h
		goto f
	}
	if l == 0 {
		goto g
	}
	n = h
e:
	i = n + l0
	o = l
h:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(E)
	p = o + -1
	if p != 0 {
		i = i + 1
		o = p
		goto h
	}
g:
	if 15 <= uint32(b+-2) {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))))
	if 7 < uint32(j) {
		goto b
	}
	G = j + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b<<5+j<<2)+uint32(_consts[185]))) = l0
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v & -2
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	w = base.I64_extend_i32_u(b) << 13
	*(*int64)(unsafe.Add(a, uint32(l3))) = P + w
	if u == 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q + w
	goto a
b:
	c = l0
	q = b
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*uint8)(unsafe.Add(a, uint32(I+c))) = uint8(H)
	r = int32(uint32(c)>>3) & 536870904
	O = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))) = int64(1)<<(uint(base.I64_extend_i32_u(c))%64) | O
	J = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = J + 1
	K = *(*int32)(unsafe.Add(a, _consts[160]))
	if uint32(K) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = c
j:
	s = q + -1
	if s != 0 {
		c = c + 1
		q = s
		goto i
	}
	goto a
	goto a
}
func Fn3784(m *base.Module, l0 int32, l1 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[99]))
	if aB != 0 {
		goto k
	}
	Fn3698(m)
	a = m.M
	goto e
a:
	if v != 0 {
		goto l
	}
	aw = 195
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	m.G0 = t + 16
	return
h:
	b = 67
	goto i
d:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	W = B + q
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	if j == a4 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B+c)+4))
	base.MemoryCopy(m, W+4, B+a5+12, j)
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a7+c)+8)) = q
	if c == a6 {
		goto a
	}
	a8 = 0
	X = *(*int32)(unsafe.Add(a, _consts[99]))
	if X == a8 {
		goto a
	}
	Y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(X) {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	Z = int32(uint32(c) >> 5)
	aa = a9 + Z&134217472 + Z&224
	bz = *(*int64)(unsafe.Add(a, uint32(aa)))
	bA = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bA^-1) == 0 {
		goto p
	}
o:
	ba = *(*int32)(unsafe.Add(a, _consts[101]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
p:
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = bc + Y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 58 {
		goto a
	}
	if ac == 246 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[102]))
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[119]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aO) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = n + S
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
t:
	q = l
	goto d
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bt = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[138]))
	aN = Fn3668(m, aM, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = d + k
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, aJ+d, aI, k)
	l = d
	goto b
k:
	aC = 0
	bp = *(*int64)(unsafe.Add(a, _consts[139]))
	bq = *(*int64)(unsafe.Add(a, _consts[140]))
	ae = bp + bq
	E = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	br = *(*int64)(unsafe.Add(a, _consts[142]))
	if br < 51 {
		G = E
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, _consts[143]))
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
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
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
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, ae)
	a = m.M
N:
	if uint32(h) < 8193 {
		goto O
	}
	aD = Fn3718(m, h, b)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[119]))))
	aE = Fn3716(m, w)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[99]))
	if aR != 0 {
		goto P
	}
	Fn3698(m)
	a = m.M
	goto f
Q:
	q = p
	goto d
R:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(by) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[138]))
	a3 = Fn3668(m, a2, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = e + o
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, aZ+e, aY, o)
	p = e
	goto c
P:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[139]))
	bv = *(*int64)(unsafe.Add(a, _consts[140]))
	an = bu + bv
	H = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	bw = *(*int64)(unsafe.Add(a, _consts[142]))
	if bw < 51 {
		J = H
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, _consts[143]))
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
	as = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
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
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, an)
	a = m.M
ak:
	if uint32(i) < 8193 {
		goto al
	}
	aT = Fn3718(m, i, b)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[119]))))
	aU = Fn3716(m, z)
	a = m.M
	if aU == 0 {
		goto R
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[8]))))
	A = z * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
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
	bg = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, c, b, j, y, k, l, z, n, o, A, B, C, p, D int32
	var E, d, F, G, H, e, I, J, q, K, L, N, O, P, Q, r int32
	var s, R, t, u, S, T, U, v, w, V, f, W, X, Y, g, Z int32
	var aa, x, ab, ac, ad int32
	var ae, af, ag, ah int64
	h = *(*int32)(unsafe.Add(a, _consts[3]))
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
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(P+l0+c))) = l1
	if l0 == O {
		goto a
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	if r == Q {
		goto a
	}
	s = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(r) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	t = int32(uint32(l0) >> 5)
	u = R + t&134217472 + t&224
	ag = *(*int64)(unsafe.Add(a, uint32(u)))
	ah = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(ah^-1) == 0 {
		goto k
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l0)>>9)))) = uint8(T)
k:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	v = U + s
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 32 {
		goto a
	}
	if w == 246 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[102]))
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
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	if k == y {
		goto b
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, _consts[100]))
	n = int32(uint32(b) >> 5)
	o = z + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(af^-1) == 0 {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(b)>>9)))) = uint8(B)
o:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	p = C + l
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch D + -246 {
	case 0, 2:
		goto b
	default:
	}
	E = *(*int32)(unsafe.Add(a, _consts[102]))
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
	H = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn3825(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, l, I, n, J, K, L, g, N, O, o, P, Q, R, S, p int32
	var T, U, V, W, X, h, d, Y, q, r, e, Z, aa, ab, i, ac int32
	var j, s, t, ad, ae, af, f, ag, ah, ai, c, u, aj, ak, al, am int32
	var an, v, w, ao, ap, aq, x, y, ar, as, at, z, A, au, av, aw int32
	var ax, ay, B, az int32
	var b float64
	var C, D, E, F, G, k int64
	_, _, _, _, _, _ = I, L, O, Y, ad, aw
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[187]))
	if l == H {
		goto d
	}
	I = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[187])) = n
	J = *(*int32)(unsafe.Add(a, _consts[192]))
	K = *(*int32)(unsafe.Add(a, uint32(J+n<<2)))
	d = K
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	E = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(E) {
		goto g
	}
	F = E
h:
	k = F
b:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(ae+d<<3))) = k
	af = *(*int32)(unsafe.Add(a, _consts[191]))
	f = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(af+d<<2))) = f
	if f < 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(f) < uint32(ag) {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	c = f<<1 + 1024
	u = 3
	aj = Fn1423(m, ai, c<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[194]))
	al = Fn1423(m, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[194])) = al
	am = *(*int32)(unsafe.Add(a, _consts[195]))
	an = Fn1423(m, am, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[195])) = an
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = (c - v) << (uint(u) % 32)
	if w == ah {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[90]))
	base.MemoryFill(m, ap+v<<3, ao, w)
k:
	aq = 0
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	y = c - x
	if y == aq {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[194]))
	base.MemoryFill(m, as+x, ar, y)
l:
	at = 0
	z = *(*int32)(unsafe.Add(a, _consts[87]))
	A = (c - z) << 2
	if A == at {
		goto m
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[195]))
	base.MemoryFill(m, av+z<<2, au, A)
m:
	*(*int32)(unsafe.Add(a, _consts[87])) = c
j:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[195]))
	ay = *(*int32)(unsafe.Add(a, _consts[193]))
	B = ax + ay<<2
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
i:
	return d
d:
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[188]))
	N = *(*int32)(unsafe.Add(a, _consts[189]))
	if g != N {
		h = g
		goto n
	}
	O = 0
	o = g<<1 + 256
	*(*int32)(unsafe.Add(a, _consts[189])) = o
	P = *(*int32)(unsafe.Add(a, _consts[190]))
	Q = Fn1423(m, P, o<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[190])) = Q
	R = *(*int32)(unsafe.Add(a, _consts[191]))
	S = *(*int32)(unsafe.Add(a, _consts[189]))
	p = 2
	T = Fn1423(m, R, S<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[191])) = T
	U = *(*int32)(unsafe.Add(a, _consts[192]))
	V = *(*int32)(unsafe.Add(a, _consts[189]))
	W = Fn1423(m, U, V<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[192])) = W
	X = *(*int32)(unsafe.Add(a, _consts[188]))
	h = X
n:
	*(*int32)(unsafe.Add(a, _consts[188])) = h + 1
	d = h
	goto e
a:
	k = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
p:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto b
g:
	F = 9221120237041090560
	goto h
c:
	Y = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Z) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + r
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(e)>>4)))) = uint8(q)
	i = e
r:
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	j = i + ac
	G = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(b, float64(0))
	if uint64(G) < 4294967296 {
		goto s
	}
	s = 2
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	t = i
	goto p
q:
	ab = Fn3696(m, r, q)
	a = m.M
	i = ab
	goto r
s:
	s = 1
	goto t
}
func Fn3827(m *base.Module, l0 int32) {
	a := m.M
	var E, l, F, n, G, H, c, I, J, o, e, K, L, N, O, P int32
	var f, g, Q, p, q, d, R, S, T, h, U, i, r, s, V, W int32
	var t, j, X, Y, u, v, Z, w, x, y, aa, ab int32
	var b float64
	var z, A, B, C, D, k int64
	_, _, _, _, _, _, _ = F, I, L, Q, V, Y, aa
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[196]))
	if l == E {
		goto d
	}
	F = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[196])) = n
	G = *(*int32)(unsafe.Add(a, _consts[199]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	g = H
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
	k = C
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(W+g<<3))) = k
	t = *(*int32)(unsafe.Add(a, _consts[200]))
	j = *(*int32)(unsafe.Add(a, _consts[201]))
	X = *(*int32)(unsafe.Add(a, _consts[202]))
	if j != X {
		w = t
		x = j
		goto i
	}
	Y = 0
	u = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[202])) = u
	v = Fn1423(m, t, u<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[200])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[201]))
	w = v
	x = Z
i:
	y = w + x<<4
	*(*int64)(unsafe.Add(a, uint32(y))) = 15
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[201])) = ab + 1
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = base.F64_convert_i32_u(g)
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[197]))
	if c&(c+-1) != 0 {
		f = c
		goto j
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[198]))
	o = 1
	if c != 0 {
		goto k
	}
	e = o
l:
	K = Fn1423(m, J, e<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[198])) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[199]))
	O = Fn1423(m, N, e<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[199])) = O
	P = *(*int32)(unsafe.Add(a, _consts[197]))
	f = P
j:
	*(*int32)(unsafe.Add(a, _consts[197])) = f + 1
	g = f
	goto e
k:
	e = c << (uint(o) % 32)
	goto l
a:
	k = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
n:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
g:
	C = 9221120237041090560
	goto h
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(R) <= uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	h = d
p:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	i = h + U
	D = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(D) < 4294967296 {
		goto q
	}
	r = 2
r:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	s = h
	goto n
o:
	T = Fn3696(m, q, p)
	a = m.M
	h = T
	goto p
q:
	r = 1
	goto r
}
