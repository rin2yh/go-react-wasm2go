package p301

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p300"
	"unsafe"
)

func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, d, t, u, v, w, x, y, e, z, A, f int32
	var c, g, B, C, h, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int64
	var j, k, ae, af, l int64
	var ag, n, o float64
	p = m.G0
	a = p - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+384)) < 131073 {
		goto c
	}
	Fn8678(m, a+384)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	d = s + l1
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	ag = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = ag
	if g != 6 {
		goto e
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	Fn8778(m, a+288, a+176)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(h+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+288))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	Fn9881(m, a+336, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
h:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	j = 4676957426698682368
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	e = Fn10151(m, a+48, a+32)
	b = m.M
	if e != 2 {
		f = e
		goto i
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	ae = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	l = 4676957426698682368
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	z = Fn9093(m, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(f)
	m.G0 = a + 2432
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn10157(m, a+304, a+240, 96720, 6222696)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	Fn9870(m, a+352, a+224, a+208, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+320, a+144, 96720, 3901848)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn9870(m, a+336, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	t = Fn10003(m, a+160)
	b = m.M
	if t == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, d, t, u, v, w, x, y, e, z, A, f int32
	var c, g, B, C, h, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int64
	var j, k, ae, af, l int64
	var ag, n, o float64
	p = m.G0
	a = p - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+384)) < 131073 {
		goto c
	}
	Fn8678(m, a+384)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	d = s + l1
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	ag = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = ag
	if g != 6 {
		goto e
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	Fn8778(m, a+288, a+176)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(h+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+288))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	Fn9881(m, a+336, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
h:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	j = 4676947531094032384
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	e = Fn10151(m, a+48, a+32)
	b = m.M
	if e != 2 {
		f = e
		goto i
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	ae = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	l = 4676947531094032384
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	z = Fn9093(m, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(f)
	m.G0 = a + 2432
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn10157(m, a+304, a+240, 96720, 6222768)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	Fn9870(m, a+352, a+224, a+208, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+320, a+144, 96720, 3901920)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn9870(m, a+336, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	t = Fn10003(m, a+160)
	b = m.M
	if t == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, d, w, x, g, y, z, h, A, B, e int32
	var f, i, j, C, D, E, k, F, G int32
	var c, H, I, l, J, K, L, N, O, P, Q, n, R, S, T, o int64
	var U, V, W, X, Y, p, Z, aa, ab, ac, ad, ae, af, q int64
	var ag, ah, ai, aj float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 72 {
		goto d
	}
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ag))+12))
	if w == v {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+336, b+128, 111680, 2979888)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = d + l1
	ah = *(*float64)(unsafe.Add(a, uint32(g)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ah
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn10157(m, b+288, b+112, 245976, 2979960)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2400
	return
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Fn10157(m, b+272, b+208, 111680, 6197856)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	aj = *(*float64)(unsafe.Add(a, uint32(k)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn10157(m, b+256, b+192, 245976, 6197928)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	h = d + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+320)))
	ai = *(*float64)(unsafe.Add(a, uint32(h)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn10157(m, b+320, b+48, 245976, 2980032)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = Fn10049(m, B, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	i = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10109(m, e, j, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn9301(m, b+304, b+i, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var s, a, t, u, v, d, e, w, x, h, y, z, A, f, g, B int32
	var C, D int32
	var c, i, E, F, G, H, I, J, K, L, j, k, N, O, l, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var n, ad, o, ae, af, p, ag, ah, ai, q, r float64
	s = m.G0
	a = s - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(t-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	u = m.ExcPending
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	d = v + l1
	n = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = base.I64_extend_i32_u(e)
	if e == 4 {
		goto c
	}
	i = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if i&4294967295 == 4 {
		goto c
	}
	if e == 1 {
		o = n
		goto e
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = F
	Fn9067(m, a+240, a+176)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+240))
	o = ad
e:
	if i == 1 {
		h = l4
		goto f
	}
	G = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	Fn9067(m, a+208, a+160)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = a + 208
f:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 1
	ae = *(*float64)(unsafe.Add(b, uint32(h)))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_sub(o, ae)
	f = a + 272
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	af = *(*float64)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_div(af, float64(6))
g:
	p = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = p
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = base.I64_extend_i32_u(g)
	if g != 4 {
		goto h
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = U
	Fn9070(m, a+208, 3, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+208))
	r = ag
i:
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_add(r, float64(0.5))
	D = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn10004(m, l0, a+16, a)
	b = m.M
k:
	m.G0 = a + 2352
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	Fn9070(m, a+272, 1, a+144, a+128)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if base.I32_wrap_i64(j) != 4 {
		goto l
	}
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	l = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	Fn9070(m, a+256, 3, a+96, a+80)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
l:
	if j == 1 {
		f = a + 272
		goto d
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	Fn9067(m, a+240, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = a + 240
	goto d
h:
	ah = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if g == 1 {
		q = p
		goto m
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = W
	Fn9067(m, a+208, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+208))
	q = ai
m:
	r = base.F64_div(ah, q)
	goto i
j:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
	goto k
}
func Fn976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var x, a, y, z, f, A, k, B, C, l, D, g, E, n, F, G int32
	var o, H, I int32
	var c, J, K, L, N, O, h, p, P, Q, d, q, r, R, S, s int64
	var T, U, i, V, W, X, Y, Z, j, t, aa, ab, e, u, v, ac int64
	var ad, w, ae, af, ag, ah, ai, aj int64
	var ak, al float64
	x = m.G0
	a = x - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(y-(a+336)) < 131073 {
		goto d
	}
	Fn8678(m, a+336)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	f = base.I32_wrap_i64(J)
	if uint32(f+-80) < 12 {
		d = c
		goto b
	}
	if f == 72 {
		d = 0
		goto b
	}
	if f == 195 {
		d = 0
		goto b
	}
	K = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	Fn9115(m, a+320, a+208)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	Fn10116(m, a+192)
	b = m.M
	ak = *(*float64)(unsafe.Add(b, uint32(a)+320))
	k = base.I32_trunc_sat_f64_u(ak)
	h = *(*int64)(unsafe.Add(b, uint32(a)+328))
	p = h & 4294967295
	if p != 0 {
		goto e
	}
	if k == 0 {
		d = h
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	Fn9207(m, a+304, a+176)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = base.B2i32(p == 0) | base.B2i32(k != 0)
	s = h
f:
	if s != 0 {
		goto g
	}
	if l == 0 {
		goto h
	}
g:
	Fn10117(m)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn9116(m, a+240, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	g = base.I32_wrap_i64(V)
	if uint32(g+-80) < 12 {
		e = i
		goto c
	}
	if g == 72 {
		e = 0
		goto c
	}
	if g == 195 {
		e = 0
		goto c
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Fn9115(m, a+288, a+112)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Z
	Fn10116(m, a+96)
	b = m.M
	al = *(*float64)(unsafe.Add(b, uint32(a)+288))
	n = base.I32_trunc_sat_f64_u(al)
	j = *(*int64)(unsafe.Add(b, uint32(a)+296))
	t = j & 4294967295
	if t != 0 {
		goto i
	}
	if n == 0 {
		e = j
		goto c
	}
i:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	Fn9207(m, a+272, a+80)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = base.B2i32(t == 0) | base.B2i32(n != 0)
	w = j
j:
	if w != 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
k:
	Fn10117(m)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = af
	Fn9116(m, a+240, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn9943(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
b:
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	Fn9878(m, a+304, a+160, a+144)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	s = d
	goto f
c:
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = v
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn9878(m, a+272, a+64, a+48)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	w = e
	goto j
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, c, w, d, x, y, i, z, A, B, C, D int32
	var E, h, F int32
	var e, j, G, k, H, I, J, K, f, L, N, O, P, Q, l, R int64
	var S, n, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, p, q, ag, r, s float64
	t = m.G0
	b = t - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	Fn10157(m, b+320, b+192, 111328, 2941440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, b+304, 2)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = g + base.I32_trunc_sat_f64_u(af)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683242235163049984
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if i != 0 {
		goto f
	}
	z = Fn10115(m, 216288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(z)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn9394(m, b+240, b+176, 2193216, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn9876(m, b+288, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(l+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+288))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2400
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto g
d:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9878(m, b+208, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(o+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+208))
	s = float64(0)
	h = base.F64_gt(r, s) | base.F64_lt(r, s) ^ 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	goto b
h:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	C = Fn10003(m, b+80)
	a = m.M
	if C == 0 {
		goto b
	}
	goto d
k:
	if base.B2i32(o == 0) != 0 {
		h = 1
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	E = Fn10003(m, b+32)
	a = m.M
	h = base.B2i32(E == 0)
	goto e
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto j
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, v, w, aj float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	ai = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9870(m, l0, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2384
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ah)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9162(m, b+256, b+192, 310312, 3636312)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	aj = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn10157(m, b+288, b+112, 376, 3636384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn8763(m, b+224, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 4688377366781624320
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9218(m, b+272, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9870(m, b+256, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	E = Fn10003(m, b+128)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, v, w, aj float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	ai = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9870(m, l0, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2384
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ah)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9162(m, b+256, b+192, 310312, 3636168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	aj = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn10157(m, b+288, b+112, 376, 3636240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn8763(m, b+224, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9218(m, b+272, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9870(m, b+256, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	E = Fn10003(m, b+128)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, y, h, d, e, z, f, g, A, i, j, k, B, C int32
	var D, l, E, F, G, H int32
	var c, I, J, K, L, n, o, p, N, O, q, P, Q, R, r, s int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var t int64
	var ai, aj, u, v, ak float64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + A
	j = g & 65535
	k = j << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	aj = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	Fn10157(m, b+320, b+192, 263464, 3566976)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(p+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2400
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ai)
	goto g
d:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	Fn9162(m, b+256, b+208, 245536, 3566904)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ak = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ak
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn10157(m, b+288, b+160, 376, 3567048)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn8763(m, b+240, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = 4688567857171136512
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9218(m, b+272, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9924(m, b+256, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
j:
	if p == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	D = Fn10003(m, b+176)
	a = m.M
	if D != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, d, A, e, B, C int32
	var D, E, F, G, H int32
	var c, I, J, K, L, f, N, O, P, Q, g, R, S, h, T, U int64
	var V, i, W, X, Y, Z, aa, ab, ac, ad, ae, j, k, af, ag, l int64
	var ah, n, o, ai, p float64
	q = m.G0
	b = q - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	Fn10157(m, b+304, b+192, 710344, 5615448)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if u != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(ah))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(w)
g:
	f = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(f+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+288))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn10157(m, b+224, b+48, 3152, 5615664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn10157(m, b+224, b+32, 3152, 5615736)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9887(m, b+224, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2368
		return
	}
a:
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	Fn9872(m, b+288, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn10157(m, b+272, b+144, 710344, 5615520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if g == 0 {
		goto e
	}
	if g != 7 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto e
	}
i:
	d = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10106(m, d, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+e))) = d
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn10157(m, b+256, b+128, 710344, 5615592)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = p
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn9212(m, b+224, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn9899(m, b+224, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	if f == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	y = Fn10003(m, b+160)
	a = m.M
	if y == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, f, t, u, v, w, x, g, y, z, h int32
	var e, A, B, d int32
	var c, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, i int64
	var R, S, T, j, k, U, V, W, X, Y, Z, aa, ab int64
	var ac, l, n float64
	o = m.G0
	a = o - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+352)) < 131073 {
		goto c
	}
	Fn8678(m, a+352)
	b = m.M
	q = m.ExcPending
	if q != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = D
	Fn10157(m, a+336, a+192, 97528, 5890488)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = F
	Fn10157(m, a+320, a+176, 139696, 5890560)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	f = Fn10129(m, a+160, 48112, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(f)
	if f == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	Fn10157(m, a+304, a+144, 97528, 5890632)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	Fn10157(m, a+288, a+128, 644304, 5890704)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	Fn10157(m, a+272, a+112, 97528, 5890776)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	Fn10157(m, a+256, a+96, 139696, 5890848)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	g = x + l1
	ac = *(*float64)(unsafe.Add(b, uint32(g)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = ac
	i = int64(*(*uint8)(unsafe.Add(b, uint32(g)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	R = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	Fn10157(m, a+224, a+80, 97528, 5890920)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	Fn10157(m, a+208, a+64, 139696, 5890992)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+256))
	j = *(*int64)(unsafe.Add(b, uint32(a)+216))
	n = *(*float64)(unsafe.Add(b, uint32(a)+208))
	k = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if k != 1 {
		goto e
	}
	d = base.B2i32(j == 1) & base.F64_eq(l, n)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(d)
d:
	m.G0 = a + 2400
	return
a:
	return
e:
	h = base.I32_wrap_i64(j)
	e = base.I32_wrap_i64(k)
	if e&-129 != 67 {
		goto f
	}
	if h&-129 == 67 {
		U = *(*int64)(unsafe.Add(b, uint32(a)+264))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
		V = *(*int64)(unsafe.Add(b, uint32(a)+256))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
		W = *(*int64)(unsafe.Add(b, uint32(a)+208))
		*(*int64)(unsafe.Add(b, uint32(a))) = W
		X = *(*int64)(unsafe.Add(b, uint32(a)+216))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
		A = Fn10130(m, a+16, a)
		b = m.M
		d = A
		goto b
	}
f:
	if e != h {
		d = 0
		goto b
	}
	if e == 4 {
		Y = *(*int64)(unsafe.Add(b, uint32(a)+264))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
		Z = *(*int64)(unsafe.Add(b, uint32(a)+256))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
		aa = *(*int64)(unsafe.Add(b, uint32(a)+208))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
		ab = *(*int64)(unsafe.Add(b, uint32(a)+216))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
		B = Fn10146(m, a+48, a+32)
		b = m.M
		d = base.B2i32(B == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, x, d, e, f, k, y, z, A, l, B, n, g, C int32
	var o, D, E, F, h, i, p, G, H int32
	var c, q, r, j, s, I, J, K, t, L, N, O, P, Q, R, S int64
	var u, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	v = m.G0
	b = v - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	f = d + e
	ac = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ac
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ad
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	y = Fn10113(m, k+4557, e)
	a = m.M
	z = Fn10113(m, k+4559, e)
	a = m.M
	Fn9120(m, b+304, 2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = d + A
	ae = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9870(m, b+272, b+160, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+256, n)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = d + base.I32_trunc_sat_f64_u(af)
	C = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(C)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(y)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if o != 0 {
		goto e
	}
	D = Fn10115(m, 516800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(D)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9394(m, b+192, b+112, 2313528, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	h = Fn10049(m, F, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn10109(m, h, p, b+80)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn10109(m, h, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9309(m, b+240, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2368
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto f
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto h
}
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, d, u, v, w, x, y, z, A, B, C, D int32
	var e, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, f, V, W, g, X, Y, h, Z, i, aa, j, k, ab, ac, ad int64
	var ae, af, ag int64
	var ah, ai, aj, c, l, n, o, p float64
	q = m.G0
	b = q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = t + base.I32_trunc_sat_f64_u(ah)
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if I != 1 {
		goto e
	}
	if G != 1 {
		goto e
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_lt(aj, ai) != 0 {
		goto f
	}
h:
	p = float64(0)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2288
	return
a:
	return
j:
	p = float64(1)
	goto i
f:
	if H != 195 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if O != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(c, base.F64_convert_i32_s(w)) == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
k:
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn5579(m, b+2272, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(f+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
m:
	goto j
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	u = Fn10149(m, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
		goto h
	}
	goto f
b:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9869(m, b+192, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
c:
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	if g == 1 {
		i = g
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9067(m, b+2272, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	i = h & 4294967295
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	o = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_wrap_i64(i) != 4 {
		goto o
	}
	j = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn9085(m, b+176, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9070(m, b+2272, 0, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
p:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	goto g
l:
	if f == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	A = Fn10003(m, b+64)
	a = m.M
	if A != 0 {
		goto m
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(o, float64(1))
	goto p
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2643216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98552, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2643288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, g, t, u, v, w, x int32
	var y, z, A int32
	var c, B, C, e, D, E, F, h, G, H, I, J, d, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var i, j, ab float64
	k = m.G0
	b = k - 4400
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+304) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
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
	if uint32(f) <= uint32(b+2352) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+2352)) < 131073 {
		goto d
	}
	Fn8678(m, b+2352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn10157(m, b+288, b+160, 437928, 3756624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	if 1 < uint64(e+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 4400
	return
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	g = s + l1
	ab = *(*float64)(unsafe.Add(a, uint32(g)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ab
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn10157(m, b+240, b+128, 436112, 3756696)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2352) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+2352)) < 131073 {
		goto f
	}
	Fn8678(m, b+2352)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn10157(m, b+224, b+112, 437944, 3756768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9870(m, b+208, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9166(m, b+192, b+48, 437928, b+32, 3756840, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	goto e
g:
	if e == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	r = Fn10003(m, b+144)
	a = m.M
	if r != 0 {
		goto e
	}
	goto b
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto i
}
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2625432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98096, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2625504)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2630976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99584, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2631048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2685696)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100264, 9)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2685768)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2623272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97648, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2623344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2646816)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104712, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2646888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2658408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102832, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2658480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, v, w, aj float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	ai = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9870(m, l0, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2384
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ah)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9162(m, b+256, b+192, 310312, 3639192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	aj = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn10157(m, b+288, b+112, 376, 3639264)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn8763(m, b+224, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 4688812361069363200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9218(m, b+272, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9870(m, b+256, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	E = Fn10003(m, b+128)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2656464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103096, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2656536)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2624352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97912, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2624424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2682672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110152, 11)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2682744)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2647680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103048, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2647752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, b, p, q, r, h, s, d, t, u, v, w, x, y, z, A int32
	var c, B, C, i, j, e, D, E, F, G, H, I, J, K, L, N int64
	var O, k, P, l, Q, f, R, S, T, U, g, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, n int64
	var af, ag, ah, ai float64
	o = m.G0
	b = o - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r == 6 {
		goto e
	}
	h = b + 416
f:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	t = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if t != 0 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto d
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn9876(m, b+368, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2480
	return
a:
	return
e:
	h = l6
	goto f
d:
	ah = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ah
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Fn10157(m, b+384, b+240, 509640, 4441992)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn10157(m, b+336, b+224, 483128, 4442064)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn9870(m, b+320, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn9933(m, b+256, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2627520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98904, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2627592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2678352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102128, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2678424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2624136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97848, 23)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2624208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2668776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107792, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2668848)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2645952)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104536, 22)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2646024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2631192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99632, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2631264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2636880)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100968, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2636952)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2627088)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98800, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2627160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2674896)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 109312, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2674968)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2648328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103536, 26)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2648400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2677920)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108488, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2677992)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2628168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97536, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2628240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2680296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101840, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2680368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2630544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99456, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2630616)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2681160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110368, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2681232)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2638824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101552, 22)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2638896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2681808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110064, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2681880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2669208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108184, 26)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2669280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2678568)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107864, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2678640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2632776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100192, 13)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2632848)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104320, 22)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104392, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2667912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107648, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2667984)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2633856)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100624, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2633928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2659056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103216, 24)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2659128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2628600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98992, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2628672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2674032)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 109176, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2674104)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2658840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103600, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2658912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2642352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98496, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2642424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2650704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104976, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2650776)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2653440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102408, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2653512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2635368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100904, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2635440)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2666184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98456, 11)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2666256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2636448)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101168, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2636520)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, k, e, C, l, D, E, F, G, n int32
	var f, H, o, I, J, d int32
	var c, K, L, p, N, O, P, Q, R, q, S, T, U, V, W, i int64
	var j, X, Y, Z, g, r, aa, ab, ac, ad, ae int64
	var s, t, af, ag, u, v, ah, h, ai float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+224, b+128, 710232, 5564256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(p+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
e:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn10157(m, b+160, b+48, 268376, 5564400)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	u = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = u
	j = 0
	v = float64(0)
	if i == j {
		g = j
		h = v
		goto f
	}
	if i != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		g = j
		h = v
		goto f
	}
h:
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn10157(m, b+208, b+32, 710344, 5564472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = Z
	h = ah
f:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	Fn9120(m, b+192, 2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = n + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = h
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if o != 0 {
		goto i
	}
	I = Fn10115(m, 751280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(I)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9394(m, b+160, b+16, 2495976, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = b + 192
b:
	ad = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 2304
	return
a:
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn10157(m, b+240, b+96, 433376, 5564328)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Fn9120(m, b+208, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	e = k + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = af
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if l != 0 {
		goto j
	}
	D = Fn10115(m, 751256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn9394(m, b+240, b+80, 2495904, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = b + 208
	goto b
g:
	if p == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	A = Fn10003(m, b+112)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	d = b + 208
	goto b
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	d = b + 192
	goto b
}
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2644800)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99488, 11)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2644872)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn8596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2629464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98576, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2629536)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, c, O, k, u, b, aJ, d, P, l, e, Q, v, n, R, aK int32
	var S, T, U, f, V, w, o, W, aL, X, Y, Z, aa, p, ab, x int32
	var y, ac, z, q, A, g, B, ad, h, C, r, ae, af, ag, ah, s int32
	var ai, aj, aM, aN, ak, al, D, am, an, ao, E, F, G, aO, ap, aq int32
	var aP, t, H, I, aQ, ar, as int32
	var aR, aS, at, J, au, i, K, aT, aU, av, aw, j, ax, ay, az, aV int64
	var aW, aA, aB, aC, aD, aE, aX, aF, aG, aY, aZ, aH, aI, L, a0 int64
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	O = c + l3
	k = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = c + l4
	b = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(u+b<<2+4)))
	d = base.I32_clz(aJ)
	P = c + l2
	l = P + 8
	e = c + l1
	if b == N {
		goto c
	}
	Q = b
	v = l
	n = u + 8
	R = N
d:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(aK<<(uint(d)%32)) | int64(R))
	S = 4
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	T = Q + -1
	if T != 0 {
		Q = T
		v = v + S
		n = n + S
		R = base.I32_wrap_i64(int64(uint64(aR<<(uint(base.I64_extend_i32_u(d))%64)) >> 32))
		goto d
	}
c:
	U = k - b
	f = e + 8
	if k != 0 {
		goto e
	}
	aa = 0
f:
	p = c + l0
	ab = k << 2
	*(*int32)(unsafe.Add(a, uint32(f+ab))) = aa
	x = U + 1
	if x == 0 {
		goto g
	}
	y = b << 2
	z = x
	A = l1 + ab - y + c + 8
	B = U
	ac = z
	q = A
	g = B
h:
	ad = (g + b) << 2
	h = f + ad
	at = *(*int64)(unsafe.Add(a, uint32(h+-4)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l+y+-4))))
	au = base.I64_div_u_s(at, J)
	i = au
	K = at - au*J
i:
	if 4294967295 < uint64(i) {
		goto j
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(P+y))))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(e+ad))))
	if uint64(i*aT) <= uint64(K<<32|aU) {
		j = i
		goto k
	}
j:
	av = i + -1
	aw = K + J
	if uint64(aw) < 4294967296 {
		i = av
		K = aw
		goto i
	}
	j = av
k:
	if b == 0 {
		L = j
		goto a
	}
	ax = 0
	C = l
	r = q
	ae = b
	ay = ax
	az = ax
l:
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aA = j*aW + ay
	aB = aV - aA&4294967295 + az
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(aB)
	af = 4
	aC = 32
	aD = int64(uint64(aA) >> (uint(aC) % 64))
	aE = aB >> (uint(aC) % 64)
	ag = ae + -1
	if ag != 0 {
		C = C + af
		r = r + af
		ae = ag
		ay = aD
		az = aE
		goto l
	}
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	aF = aX - aD + aE
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(aF)
	if 0 <= aF {
		L = j
		goto a
	}
	ah = b
	s = 0
	aG = 0
m:
	ai = q + s
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l+s))))
	aH = aG + aY + aZ
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(aH)
	aI = int64(uint64(aH) >> 32)
	aj = ah + -1
	if aj != 0 {
		ah = aj
		s = s + 4
		aG = aI
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + base.I32_wrap_i64(aI)
	L = j + -1
a:
	*(*uint32)(unsafe.Add(a, uint32(p+ac<<2+4))) = uint32(L)
	if g != 0 {
		z = g
		A = q + -4
		B = g + -1
		ac = z
		q = A
		g = B
		goto h
	}
g:
	if b == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = b
	al = aN
	D = f
o:
	am = D + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	a0 = int64(uint64(base.I64_extend_i32_u(an)<<32|base.I64_extend_i32_u(al)) >> (uint(base.I64_extend_i32_u(d)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a0)
	ao = ak + -1
	if ao != 0 {
		ak = ao
		al = an
		D = am
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if E == 0 {
		t = b
		goto p
	}
	F = E + -1
	G = l0 + E<<2 + c + 4
q:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	ap = -1
	aq = F + ap
	if aq != ap {
		F = aq
		G = G + -4
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = aP
p:
	if t == 0 {
		goto b
	}
	H = t + -1
	I = l1 + t<<2 + c + 4
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	ar = -1
	as = H + ar
	if as != ar {
		H = as
		I = I + -4
		goto s
	}
b:
	return
e:
	V = k
	w = f
	o = O + 8
	W = 0
t:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(w))) = int32(int64(aL<<(uint(d)%32)) | int64(W))
	X = 4
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	Y = base.I32_wrap_i64(int64(uint64(aS<<(uint(base.I64_extend_i32_u(d))%64)) >> 32))
	Z = V + -1
	if Z != 0 {
		V = Z
		w = w + X
		o = o + X
		W = Y
		goto t
	}
	aa = Y
	goto f
}
func Fn9177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, c, h, i, d, j int32
	var k float64
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 4294967283 < uint32(f+-92) {
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		k = *(*float64)(unsafe.Add(a, uint32(l1)))
		c = b + base.I32_trunc_sat_f64_u(k)
		h = *(*int32)(unsafe.Add(a, uint32(c)+4))
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		d = h - i + -4
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
		j = *(*int32)(unsafe.Add(a, uint32(b+d)+4))
		if -1 < j {
			e = 13
		} else {
			e = 14
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		return
	}
	Fn10017(m, 42, 52456)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, i, o, R, S, j, T, p, U, V, c, d, W, X int32
	var Y, k, q, f, l, r, Z, s, aa, ab, t, u, v, g, w, ac int32
	var ad, ae, n, x, af, y, ag, z, ah, A, B int32
	var ai, aj, h, ak, al, C, am, an, ao, ap, D, aq, ar, as, E, at int64
	var au, F int64
	var G, H, I, av, J, K, L, N, O, e float64
	P = m.G0
	b = P - 160
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	if Q != 0 {
		e = float64(0)
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn8778(m, b+144, b+96)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if h == 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = base.I32_trunc_sat_f64_u(G)
	if h != 7 {
		goto g
	}
	if i == 0 {
		goto c
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	o = base.I32_wrap_i64(h)
	if o == 7 {
		p = i
		goto e
	}
	if o != 33 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	Fn8776(m, b+144, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(C+-1) {
		goto i
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = float64(0)
	j = base.F64_gt(H, I) | base.F64_lt(H, I) ^ 1
f:
	J = base.F64_convert_i32_u(j)
j:
	K = float64(0)
	if base.F64_ne(J, K) != 0 {
		e = K
		goto a
	}
k:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + i
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if W != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	k = X
m:
	if k < 1 {
		goto c
	}
	q = d + 12
	f = 0
	l = c + 8
n:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if r != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	s = c + Z + f*20
	u = s + 18
	v = s
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(g)
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	L = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = L
	if g == 5 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	N = float64(0)
	ac = Fn9209(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if ac != -1 {
		e = N
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto q
	}
	x = q
r:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if n != 0 {
		goto s
	}
	y = 20
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+af+f*y+16))))
	if ag&8 != 0 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	at = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	F = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	z = Fn10151(m, b+16, b)
	a = m.M
	if z != 2 {
		A = z
		goto u
	}
	if 1 < uint32((g+-1)&255) {
		goto b
	}
	if g == 2 {
		goto v
	}
	O = L
w:
	if base.F64_ne(O, float64(0)) != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+352))
	A = base.B2i32(ah == 0)
u:
	if A != 0 {
		e = N
		goto a
	}
b:
	B = f + 1
	if k != B {
		f = B
		l = l + 12
		goto n
	}
c:
	e = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 160
	return
e:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p)+4)))
	J = base.F64_convert_i32_u(V & 1)
	goto j
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9295(m, b+128, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	if base.I32_wrap_i64(D) != 7 {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+112))
	p = base.I32_trunc_sat_f64_u(av)
	goto e
d:
	return
i:
	if base.B2i32(C == 0) != 0 {
		j = 1
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	S = Fn10003(m, b+64)
	a = m.M
	j = base.B2i32(S == 0)
	goto f
l:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = Y
	goto m
o:
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = *(*int32)(unsafe.Add(a, uint32(c+aa+r*24)+8))
	t = l + ab
	u = t + 9
	v = t
	goto p
q:
	x = c + ae + n*24 + 8
	goto r
s:
	y = 12
	goto t
v:
	O = base.F64_convert_i32_u(w)
	goto w
}
func Fn9761(m *base.Module) {
	a := m.M
	var r, b, s, t, d, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N int32
	var f, g, c, O, P, h, Q, R, S, i, T, U, V, j, k, l int64
	var e, n, W, X, o, Y, Z, aa, p, ab, ac, ad, q, ae, af, ag int64
	_, _, _ = A, K, L
	r = m.G0
	b = r - 304
	m.G0 = b
	f = 4697887352087904256
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	g = 67
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	Fn9732(m, b+288, b+160, b+144, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, _consts[14])) = O
	t = 0
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, _consts[15])) = P
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	u = Fn10113(m, d+114, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(u)
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9733(m, b+224, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[17])) = R
	w = 0
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[18])) = S
	x = Fn10113(m, d+119, w)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(x)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9733(m, b+224, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[19])) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[20])) = V
	j = 4697889963428020224
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	k = 67
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = 4697495960308154368
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	n = 4697488504244928512
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	Fn9732(m, b+224, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 8
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[21])) = W
	B = 0
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[22])) = X
	*(*int64)(unsafe.Add(a, _consts[23])) = 195
	*(*int64)(unsafe.Add(a, _consts[24])) = 4697890478824095744
	C = Fn10113(m, d+122, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(C)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9733(m, b+224, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[25])) = Z
	E = 0
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[26])) = aa
	F = Fn10113(m, d+124, E)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9733(m, b+224, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[27])) = ac
	H = 0
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[28])) = ad
	I = Fn10113(m, d+129, H)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(I)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9734(m, b+224, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = 8
		af = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, _consts[29])) = af
		L = 0
		ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, _consts[30])) = ag
		N = Fn10115(m, 1197776)
		a = m.M
		*(*int64)(unsafe.Add(a, _consts[31])) = 72
		*(*float64)(unsafe.Add(a, _consts[32])) = base.F64_convert_i32_u(N)
		m.G0 = b + 304
		return
	}
a:
	return
}
func Fn10016(m *base.Module) {
	a := m.M
	var p, Z, b, A, B, C, D, aa, ab, E, e, q, F, n, ac, ad int32
	var o, r, ae, af, ag, G, f, ah, s, ai, aj, ak, H, al, am, an int32
	var I, t, u, j, J, ao, ap, K, aq, L, N, ar, as, O, P, v int32
	var Q, R, at, w, au, av, aw, ax, ay, az, aA int32
	var S, T, U, d, h, aB, aC, g, V, aD, aE, aF, aG, aH, aI, aJ int64
	var k, x int64
	var W, X, Y, c, y, aK, aL, i, aM, aN, aO, l, z float64
	_, _, _, _, _, _, _ = ac, ah, al, an, ao, ax, aA
	p = 0
	Z = m.G0
	b = Z - 128
	m.G0 = b
	A = -1
	S = 0
	W = float64(0)
	B = p
	C = p
	D = p
i:
	if A == 1 {
		goto j
	}
	aa = 0
	T = *(*int64)(unsafe.Add(a, _consts[33]))
	X = *(*float64)(unsafe.Add(a, _consts[34]))
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	if ab == aa {
		x = T
		z = X
		goto b
	}
	E = 0
	U = T
	Y = X
	e = b + 56
k:
	q = E
	d = U
	c = Y
	F = C
	n = D
e:
	switch q {
	case 0:
		goto l
	default:
	}
	if F != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9116(m, b+32, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	k = d
	l = c
c:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	az = *(*int32)(unsafe.Add(a, _consts[35]))
	if az == ay {
		x = k
		z = l
		goto b
	}
	q = 0
	d = k
	c = l
	goto e
b:
	aA = 0
	*(*int64)(unsafe.Add(a, _consts[33])) = x
	*(*float64)(unsafe.Add(a, _consts[34])) = z
	m.G0 = b + 128
	return
j:
	E = 1
	U = S
	Y = W
	e = B
	goto k
m:
	if d != 38 {
		k = d
		l = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		k = 38
		l = c
		goto c
	}
	ax = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[33]))
	aO = *(*float64)(unsafe.Add(a, _consts[34]))
	k = aJ
	l = aO
	goto c
n:
	as = int32(m.ExcTag)
	aH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
l:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[37]))
	y = float64(0)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, _consts[38]))
	r = o + base.I32_trunc_sat_f64_u(aK)
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ae) < 6 {
		i = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(af) < 6 {
		i = y
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(o+ag)+40))
	if h == 0 {
		i = y
		goto a
	}
	if 18444492273895866367 < uint64(h) {
		goto q
	}
	i = base.F64_reinterpret_i64(h)
a:
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if ad+base.I32_trunc_sat_f64_s(i) < f {
		x = d
		z = c
		goto b
	}
	ah = 0
	aB = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aM = *(*float64)(unsafe.Add(a, uint32(b)+64))
	s = o + base.I32_trunc_sat_f64_u(aM)
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ai) < 5 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aj) <= 4 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(o+ak)+32))
	if g != 0 {
		goto r
	}
f:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
d:
	al = 0
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[35])) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[38])) = aE
	*(*int32)(unsafe.Add(a, _consts[36])) = f + 1
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	if f < am {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	an = 0
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	if I <= t {
		J = t
		goto s
	}
	u = t
t:
	if u != 0 {
		goto u
	}
	j = 8
v:
	if j < I {
		u = j
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = j
	J = j
s:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[40]))
	K = Fn8674(m, ap, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = K
	if K != 0 {
		goto g
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if h&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
		G = b + 80
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		aL = *(*float64)(unsafe.Add(a, uint32(b)+80))
		i = aL
		goto a
	}
	i = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto a
r:
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(e))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
		H = b + 48
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
g:
	aq = *(*int32)(unsafe.Add(a, _consts[40]))
	L = aq + f*164
	N = b + 28
	if N == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	q = 1
	F = 0
	n = f
	goto e
u:
	j = u << 1
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = int32(aH)
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 28
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if R == 0 {
		goto h
	}
	if Q == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at == Q {
		goto x
	}
	w = 0
y:
	if w != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+124))
		aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
		aN = *(*float64)(unsafe.Add(a, uint32(b)+104))
		av = *(*int32)(unsafe.Add(a, uint32(b)+100))
		A = w
		S = aI
		W = aN
		B = au
		C = P
		D = av
		goto i
	}
	Fn66(m, v, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	w = R
	goto y
}
