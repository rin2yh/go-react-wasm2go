package p308

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p307"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, c, i, u, v, w, x, d, y, e, f, z int32
	var j, k, l, A, B int32
	var C, D, E float64
	var n, F, G, H, o, p, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, g, h, Z, aa, ab, ac int64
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
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	Fn10157(m, b+272, b+192, 376, 2974992)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	Fn8763(m, b+240, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	p = 4687658423616012288
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn9218(m, b+256, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = t
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + z
	k = f & 65535
	l = k << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	E = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
d:
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(D)
	goto f
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9162(m, b+208, b+48, 244504, 2975064)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, i, d, e, y, f, g, z, j, k, l, A, B int32
	var n, h, C, D, c, E int32
	var o, F, G, H, I, p, q, J, K, r, s, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, t, u float64
	v = m.G0
	b = v - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if F == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + z
	k = g & 65535
	l = k << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	ab = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn9878(m, b+144, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if s != 1 {
		goto i
	}
	c = base.B2i32(r == 1) & base.F64_eq(u, t)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(c)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2256
	return
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(aa)
	goto f
d:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn9162(m, b+160, b+128, 214592, 4155648)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
i:
	n = base.I32_wrap_i64(r)
	h = base.I32_wrap_i64(s)
	if h&-129 != 67 {
		goto l
	}
	if n&-129 == 67 {
		L = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
		O = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
		P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
		C = Fn10130(m, b+48, b+32)
		a = m.M
		c = C
		goto a
	}
l:
	if h != n {
		c = 0
		goto a
	}
	if h == 4 {
		Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
		S = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
		D = Fn10146(m, b+80, b+64)
		a = m.M
		c = base.B2i32(D == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(t))
	goto a
j:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto k
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, j, c, d, D, e, h, E, k, l, n, F int32
	var G, o, f, H, g, i, I, p, q, r, J, K int32
	var s, L, N, O, P, Q, R, t, u, S, T, U, V, W, X, v int64
	var w, x, y, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	z = m.G0
	b = z - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn9907(m, b+192, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + E
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	ad = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9881(m, b+160, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[5])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + I
	q = i & 65535
	r = q << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	af = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = 4681579773581852672
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+160, b+112, 268064, 3398280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	Fn9162(m, b+160, b+64, 245008, 3398352)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, d, p, q, r, s, e, t, u, v int32
	var c, f, g, w, x, y, z, A, B, C, D, E, h, i, j, F int64
	var G, H, I, J, K, L, N, O int64
	var P, Q, R, S float64
	k = m.G0
	a = k - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	d = o + l1
	P = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = P
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	Q = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = Q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn9876(m, a+304, a+160, a+144, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn10157(m, a+256, a+96, 210600, 6002304)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = D
	Fn9067(m, l0, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(b, uint32(l0)))
	E = int64(*(*uint32)(unsafe.Add(b, uint32(a)+312)))
	h = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if base.I32_wrap_i64(h) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	Fn9085(m, a+240, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	e = base.B2i32(F == 1)
e:
	if h != 1 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	S = *(*float64)(unsafe.Add(b, uint32(a)+240))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_add(R, S)
f:
	if E != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4607182418800017408
	e = 1
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	Fn9558(m, a+224, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn9166(m, a+176, a+16, 210600, a, 6002376, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = a + 2368
	return
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, h, d, x, e, c, i, y, j, f, z, k int32
	var A, B, C, D, E, F, l, G, H int32
	var I, J, K, L float64
	var n, N, O, P, o, p, Q, R, S, T, U, V, W, X, Y, q int64
	var g, Z, r, s int64
	_ = w
	t = m.G0
	b = t - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn10114(m, l1, 3)
	a = m.M
	x = Fn10113(m, h+1077, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(x)
	Fn10056(m, d)
	a = m.M
	y = Fn10113(m, h+1078, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(y)
	Fn10056(m, d)
	a = m.M
	j = 2
	Fn9120(m, b+208, j)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if k != 0 {
		goto c
	}
	A = Fn10115(m, 206672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(A)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9394(m, b+224, b+128, 2184000, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9304(m, b+224, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	J = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9166(m, b+160, b+48, 6328, b+32, 2899536, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + F
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	K = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	Fn9881(m, b+160, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = L
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 111624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2099976, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+327, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2691744, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, h, d, x, e, c, i, y, j, f, z, k int32
	var A, B, C, D, E, F, l, G, H int32
	var I, J, K, L float64
	var n, N, O, P, o, p, Q, R, S, T, U, V, W, X, Y, q int64
	var g, Z, r, s int64
	_ = w
	t = m.G0
	b = t - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn10114(m, l1, 3)
	a = m.M
	x = Fn10113(m, h+1082, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(x)
	Fn10056(m, d)
	a = m.M
	y = Fn10113(m, h+1083, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(y)
	Fn10056(m, d)
	a = m.M
	j = 2
	Fn9120(m, b+208, j)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if k != 0 {
		goto c
	}
	A = Fn10115(m, 206944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(A)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9394(m, b+224, b+128, 2184288, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9304(m, b+224, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	J = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9166(m, b+160, b+48, 6328, b+32, 2901408, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + F
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	K = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	Fn9881(m, b+160, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = L
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, s, t, u, v, w, x int32
	var e, g, y, z, h, i, d, j, A, B, C, D, E, F, G, c int64
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W float64
	_ = u
	k = m.G0
	b = k - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if g == e {
		goto d
	}
	if g != 7 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto d
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn10157(m, b+304, b+176, 127048, 3824448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l2)
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = p + l2
	V = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if r != 2 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2384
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
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = Fn10113(m, t+3021, l2)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn1287(m, b+224, b+112, l2, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, h, c, e, w, f, g, x, i int32
	var j, k, y, z, l, A, B int32
	var d, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, n int64
	var R, S, T, U, V, W, X, Y, Z, o int64
	var aa, ab, ac float64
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn10157(m, b+240, b+144, 127912, 3521040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	Fn10157(m, b+224, b+128, 97528, 3521112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	u = Fn10129(m, b+112, 110008, 11)
	a = m.M
	if u != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	v = Fn10129(m, b+96, 107688, 11)
	a = m.M
	if v != 0 {
		goto c
	}
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = w
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + x
	j = g & 65535
	k = j << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	z = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	l = c + z
	ac = *(*float64)(unsafe.Add(a, uint32(l)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ac
	n = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn10157(m, b+176, b+64, 303056, 3521256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2304
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aa)
	goto g
d:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+160, b+80, 245448, 3521184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2187744, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1120, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2905944, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+368)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 197224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2183568, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+763, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2873832, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+608)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, d, w, c, x, y, z, e, A, B, C, f int32
	var D, E, F, g, G, H, I, h, J int32
	var K, L, i, N, O, j, k, P, Q, l, n, R, S, o, p, T int64
	var U, q int64
	var V, r float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+208, b+128, 97528, 3608808)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d|128 != 195 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = w + base.I32_trunc_sat_f64_u(V)
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	switch x + -14 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 5:
		goto g
	case 7:
		goto h
	}
a:
	r = float64(0)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2272
	return
d:
	return
b:
	r = float64(1)
	goto i
f:
	if d != 195 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = H
k:
	if h != 84 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	q = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	J = Fn10130(m, b+112, b+96)
	a = m.M
	if J != 0 {
		goto b
	}
	goto a
g:
	if d != 195 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = E
m:
	if g != 84 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	o = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	G = Fn10130(m, b+80, b+64)
	a = m.M
	if G != 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = B
o:
	if f != 84 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	l = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	D = Fn10130(m, b+48, b+32)
	a = m.M
	if D != 0 {
		goto b
	}
	goto a
e:
	if d != 195 {
		goto p
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	e = y
q:
	if e != 84 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	j = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	A = Fn10130(m, b+16, b)
	a = m.M
	if A == 0 {
		goto a
	}
	goto b
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = z
	goto q
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = C
	goto o
l:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = F
	goto m
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = I
	goto k
}
func Fn1687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 215496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2192568, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1184, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2940792, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 112384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2100696, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+337, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2692608, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+208)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, h, f, w, x, c, y, i, g, z, A, d int32
	var e, B, C, j, k, D, E, F, G, H, I, J, K, L, N, l int64
	var n, O, P, Q, R, S, T, U, V int64
	var o, p, q, r float64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn10157(m, b+176, b+144, 139696, 6153720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if k != 1 {
		goto f
	}
	c = base.B2i32(j == 1) & base.F64_eq(p, o)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	if c == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn10157(m, b+160, b+64, 139696, 6153792)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if n != 1 {
		goto g
	}
	d = base.B2i32(l == 1) & base.F64_eq(r, q)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
e:
	m.G0 = b + 2240
	return
b:
	return
f:
	h = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto h
	}
	if h&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
		w = Fn10130(m, b+96, b+80)
		a = m.M
		c = w
		goto c
	}
h:
	if f != h {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
	if f == 4 {
		H = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
		J = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
		K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
		x = Fn10146(m, b+128, b+112)
		a = m.M
		c = base.B2i32(x == 0)
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(o))
	goto c
g:
	i = base.I32_wrap_i64(l)
	g = base.I32_wrap_i64(n)
	if g&-129 != 67 {
		goto i
	}
	if i&-129 == 67 {
		O = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b))) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
		z = Fn10130(m, b+16, b)
		a = m.M
		d = z
		goto a
	}
i:
	if g != i {
		d = 0
		goto a
	}
	if g == 4 {
		S = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
		A = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(A == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(q))
	goto a
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 214232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2190696, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1167, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2935680, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, j, c, d, C, e, h, D, k, l, n, E, F int32
	var o, f, G, g, i, H, p, q, r, I, J, K int32
	var L, N, O, P, Q, R, s, t, u, v, S, T, U, V, W, X int64
	var w, x, Y, Z, aa, ab, y int64
	var ac, ad, ae, af float64
	z = m.G0
	b = z - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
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
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	ad = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ad
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = 4683235088337469440
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	af = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = af
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9881(m, b+128, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
n:
	m.G0 = b + 2224
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ac)
	goto f
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn9162(m, b+128, b+96, 444072, 3818328)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ae)
	goto j
d:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn9162(m, b+128, b+32, 268064, 3818400)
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
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 215600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2192712, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1186, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2941224, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 207600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186088, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1098, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904216, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+656)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 485152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2296680, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+4143, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 485176, b+32, 4341048, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+2992)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2187168, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1112, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2905224, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+688)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, l, n, I, J, K, o, p, L, N, q, g, h, c, r int32
	var O, P, s, Q, t, R, u, v, w, x, i, S, y, T, U, V int32
	var W, X, Y, Z, z, aa, ab, A, B, j, C, D, ac, k, ad int32
	var d, ae, E, af, ag, ah, e, ai, aj, ak, al, f, F, am, an, ao int64
	var ap, G int64
	var aq, ar, as float64
	_, _, _, _, _ = K, N, O, V, X
	H = m.G0
	b = H - 2304
	m.G0 = b
	l = -1
	n = 0
g:
	if l == 1 {
		w = n
		goto b
	}
	if 33030144 <= uint32(b+256) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	if o < L {
		t = p
		goto d
	}
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	if q <= g {
		r = g
		goto h
	}
	h = g
i:
	if h != 0 {
		goto j
	}
	c = 8
k:
	if c < q {
		h = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	r = c
h:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	s = Fn8674(m, P, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	if s != 0 {
		goto l
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2304
	return
e:
	goto m
a:
	ab = int32(m.ExcTag)
	ap = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if w != 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	i = x + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aq
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + S
	E = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	ar = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn9930(m, b+208, b+72, b+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn9870(m, b+176, b+40, b+24, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = W + -1
	goto e
d:
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	u = R + t*164 + -164
	v = b + 140
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	t = Q
	goto d
j:
	c = h << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = Y + -1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Z + l1
	as = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	F = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	an = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9870(m, b+144, b+120, b+104, b+88)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
n:
	A = int32(ap)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 140
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto f
	}
	if C == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac == C {
		goto r
	}
	k = 0
s:
	if k != 0 {
		goto t
	}
	Fn66(m, j, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	l = k
	n = B
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = D
	goto s
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 212072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2189760, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1152, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2928408, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 207696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186232, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1100, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904360, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+656)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, f, t, u, v, w, x int32
	var d, e, g, y, z, A, B, C, D, E, F, h, i, j, c, k int64
	var l, n, G, H, I, J, K, L, N, O, P, Q int64
	var R, S float64
	o = m.G0
	b = o - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch r {
	case 0:
		goto d
	default:
	case 2:
		goto c
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s + l1
	S = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = S
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn9870(m, b+352, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if B&4294967167 != 67 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
g:
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4692470023938113536
	Fn10143(m, b+320, 3, b+240)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9118(m, b+224, b+64, b+48, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10015(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn10004(m, l0, b+160, b+144)
	a = m.M
i:
	m.G0 = b + 2432
	return
d:
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9072(m, b+288, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto i
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2187456, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1116, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2905512, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+688)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, g, d, e, v, j, w, k, x, y, l, f, z int32
	var n, A, B, C, D int32
	var c, o, p, h, q, E, r, F, G, H, i, I, J, K, L, N int64
	var O, P, Q, R, S int64
	var T, U, V, W float64
	s = m.G0
	b = s - 2320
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = T
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = U
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = g + v
	V = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = V
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn9881(m, b+240, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	x = Fn10113(m, k+4117, d)
	a = m.M
	y = Fn10113(m, k+4118, d)
	a = m.M
	l = 2
	Fn9120(m, b+224, l)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = g + base.I32_trunc_sat_f64_u(W)
	z = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(z)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(x)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if n != 0 {
		goto e
	}
	A = Fn10115(m, 484272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(A)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9394(m, b+160, b+96, 2295816, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9870(m, b+208, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2320
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto f
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto h
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, h, i, u, c, v, w, x, d, y, z, A int32
	var B, C, D, E float64
	var e, j, k, F, G, H, I, f, J, K, L, N, g, l, n, O int64
	var P, Q, R, S, T, o, p, U, V, W, X, q int64
	r = m.G0
	b = r - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	c = h + u
	B = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = B
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn9876(m, b+304, b+224, b+208, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = h + x
	D = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = D
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	E = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = E
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn9876(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn10157(m, b+240, b+48, 128592, 6045864)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2432
		return
	}
a:
	return
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 207912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186520, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1104, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904648, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+656)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, e, d, s, t, u, v, w, x, y int32
	var c, f, z, A, B, C, D, E, g, h, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, i int64
	var U, j, k float64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == c {
		goto e
	}
	if f != 7 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto e
	}
f:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn10157(m, b+224, b+144, 214592, 3687648)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn10157(m, b+208, b+128, 368, 3687720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn10157(m, b+192, b+112, 430136, 3687792)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if h != 1 {
		goto g
	}
	if g != 1 {
		goto b
	}
	if base.F64_eq(j, k) != 0 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2288
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	u = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn10157(m, b+176, b+32, 430152, 3687864)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9166(m, b+160, b+16, 368, b, 3687936, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	e = base.I32_wrap_i64(g)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto i
	}
	if e&-129 == 67 {
		goto j
	}
i:
	if d != e {
		goto b
	}
	if d != 4 {
		goto k
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	s = Fn10146(m, b+96, b+80)
	a = m.M
	if s == 0 {
		goto c
	}
	goto b
j:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	t = Fn10130(m, b+64, b+48)
	a = m.M
	if t == 0 {
		goto b
	}
	goto c
k:
	if base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k) {
		goto c
	}
	goto b
	goto b
}
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2187312, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1114, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2905368, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+688)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, f, s, g, t, u, v, w, x int32
	var d, e, h, y, z, A, B, C, D, E, F, i, j, k, c, l int64
	var n, o, G, H, I, J, K, L, N, O, P, Q int64
	var R, S float64
	p = m.G0
	b = p - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if f == 6 {
		goto c
	}
	if f != 0 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	g = s + l1
	S = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = S
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn9870(m, b+352, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if B&4294967167 != 67 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4692478270275321856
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
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9118(m, b+224, b+64, b+48, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10015(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn10004(m, l0, b+160, b+144)
	a = m.M
h:
	m.G0 = b + 2432
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9072(m, b+288, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto h
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, t, u, v, w, x, y, z, e, A, B int32
	var f, C, D, E, F, g, G, d, H, I, J, h, i, c, j, K int64
	var L, N, O, P, Q, k, l, n, R, o int64
	var S, T, U float64
	p = m.G0
	a = p - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+272, a+160, 721928, 5550144)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn10157(m, a+256, a+144, 723760, 5550216)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = S
	g = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+256, a+128, 750152, 5550288)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto c
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	h = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	Fn8869(m, a+240, a+112, a+96, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if w == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn9166(m, a+176, a+64, 750152, a+48, 5550360, 1)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	Fn10157(m, a+176, a+32, 750152, 5550432)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	e = z + l1
	U = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = U
	n = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	R = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn9887(m, a+176, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 2352
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, e, f, v, g, w, x, y, z int32
	var c, h, i, A, B, j, C, D, k, E, F, G, l, n, H, I int64
	var J, K, L, N, O, P, Q, R int64
	var d, o, p, q, S float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	h = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Fn9906(m, b+224, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(j+-1) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = base.F64_gt(o, d) | base.F64_lt(o, d)
	if e != 0 {
		goto f
	}
	p = float64(1)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if e == 0 {
		goto b
	}
d:
	m.G0 = b + 2336
	return
a:
	return
b:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = v + l1
	S = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = S
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn10157(m, b+256, b+112, 376, 3202656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn8763(m, b+192, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = 4688560985223462912
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn9218(m, b+240, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	if j != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	p = d
	goto g
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	f = Fn10003(m, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto i
	}
	q = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	if f != 0 {
		goto d
	}
	goto b
i:
	q = float64(0)
	goto j
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, d, f, t, h, i, u, j, v, k, c, w, l int32
	var x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, n, o, g, J, K int64
	var L, N, p, O, P, Q int64
	var R, S, T, U, V float64
	q = m.G0
	b = q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	h = d + t
	R = *(*float64)(unsafe.Add(a, uint32(h)+216))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = R
	if i&127 != 67 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	S = *(*float64)(unsafe.Add(a, uint32(f)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = S
	if j&127 != 67 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4693449070323171328
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4693449207762124800
	Fn10143(m, b+2256, 5, b+80)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = 3
	Fn9120(m, l0, k)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(L)
	w = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if l != 0 {
		goto g
	}
	x = Fn10115(m, 605616)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(x)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+2256, b+16, 2360688, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 2272
	return
a:
	return
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9072(m, b+160, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn9072(m, b+160, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto h
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, i, c, j, d, x, e, g, y, k, l, n, z int32
	var A, B, o, C, D int32
	var f, p, E, F, G, H, h, q, I, J, r, K, L, N, O, P int64
	var Q, R, S, T, U, V, W int64
	var s, X, t, Y, Z float64
	u = m.G0
	b = u - 2288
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4676634170280116224
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + l1
	s = *(*float64)(unsafe.Add(a, uint32(j)+24))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = s
	if p == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + y
	l = g & 65535
	n = l << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	X = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = X
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	if base.I32_wrap_i64(h) != 4 {
		goto j
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	r = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9070(m, b+176, 2, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn8883(m, b+160, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if R != 1 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(Y, Z)
e:
	m.G0 = b + 2288
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(s)
	goto g
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9162(m, b+144, b+112, 444304, 5559144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	if h == 1 {
		o = b + 192
		goto l
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn9067(m, b+2272, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = b + 2272
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	t = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_add(t, t)
	goto k
d:
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9558(m, l0, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, f, v, w, d, e int32
	var x, y, z int32
	var g, h, A, B, C, D, E, F, G, c, i, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W int64
	var j, X float64
	k = m.G0
	b = k - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o != 33 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p != 0 {
		j = float64(87864)
		goto e
	}
	q = Fn9372(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(q)
e:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	Fn9164(m, b+256, b+160, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	X = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(X, float64(0)) != 0 {
		goto g
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	d = Fn10049(m, w, 72)
	a = m.M
	e = v + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn10109(m, d, f, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9185(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2336
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9034(m, b+256, b+176, 9, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto b
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
i:
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, d, e, A, B, C, D, E, F, G, H, I, J int64
	var c, K, L, N, O, P, Q, R, S, T, U, f, g, V, W, X int64
	var Y, h int64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	Fn10157(m, b+304, b+224, 241168, 3852528)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	e = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn9870(m, b+288, b+208, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn10157(m, b+320, b+160, 444096, 3852600)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9881(m, b+288, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9881(m, b+240, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn9166(m, b+240, b+80, 444168, b+64, 3852672, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn10157(m, b+240, b+48, 444336, 3852744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2384
	return
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 214824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2191704, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1172, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2936976, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+848)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 216552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2193576, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1194, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2944608, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+896)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn4254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, d, f, y, z, i, A, B, j, k, l, c int32
	var C, D, n, E, F, g, G, o, H, I, h int32
	var e, p, J, K, L, N, q, O, P, Q, R, r, S, T, U, V int64
	var W int64
	var X, s, t, Y float64
	u = m.G0
	b = u - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 6 {
		h = l1
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn9120(m, b+192, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = d + base.I32_trunc_sat_f64_u(s)
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694448182795436032
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if i != 0 {
		goto d
	}
	A = Fn10115(m, 838520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(A)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9394(m, b+128, b+80, 2535072, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = j
	l = 3
	Fn9120(m, b+176, l)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = d + base.I32_trunc_sat_f64_u(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(N)
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if n != 0 {
		goto f
	}
	E = Fn10115(m, 838544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9394(m, b+128, b+48, 2535144, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn9120(m, b+160, 2)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = d + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = t
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 838584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9394(m, b+128, b+16, 2535216, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = b + 160
c:
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	h = b + 160
	goto c
}
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J int32
	var s, K, L, N, O, t, u, P, Q, R, S, T, U, v, w, V int64
	var W, X, Y, Z, aa, ab, ac, x int64
	var ad, ae, af, ag float64
	y = m.G0
	b = y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	ae = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ae
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9881(m, b+144, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[52])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	ag = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn10157(m, b+160, b+64, 441920, 4007112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ad)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn9162(m, b+144, b+128, 451240, 4006968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(af)
	goto k
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9162(m, b+144, b+80, 441472, 4007040)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 111832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2100120, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+329, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2691888, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+176)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, j, d, g, k, e, x, f, h, y, l, n, o int32
	var z, A, B, C, D, E, i, F int32
	var c, p, G, H, I, J, K, L, q, N, O, P, Q, R, r, S int64
	var T, U, V, W, X, Y, Z int64
	var aa, ab, ac, s, t float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, j, 1)
	a = m.M
	k = d + g
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aa
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 7 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		f = j
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = x
h:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + y
	n = h & 65535
	o = n << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	ac = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ac
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn10113(m, B+3441, g)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(C)
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9870(m, b+112, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(r+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+112))
	t = float64(0)
	i = base.F64_gt(s, t) | base.F64_lt(s, t)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(i)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2240
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ab)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn9162(m, b+128, b+96, 453176, 4036056)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	if r == 0 {
		i = A
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	E = Fn10003(m, b+32)
	a = m.M
	i = E
	goto d
k:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto l
}
func Fn4778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, h, c, d, y, e, g, z, i int32
	var j, k, A, B, C, D int32
	var f, E, F, G, H, I, J, l, K, L, N, O, P, Q, R, S int64
	var T, U, V, n, o, p, q, W, X, Y, Z int64
	var aa, ab float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn9166(m, b+208, b+144, 368, b+128, 3358680, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn10157(m, b+176, b+112, 128032, 3358752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	if base.I32_wrap_i64(l) == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn9166(m, b+192, b+96, 222320, b+80, 3358824, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + z
	j = g & 65535
	k = j << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	ab = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ab
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2272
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
	d = base.I32_trunc_sat_f64_u(aa)
	goto h
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+176, b+64, 245008, 3358896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, n, d, e, C, f, j, D, o, p int32
	var q, E, c, r, g, F, h, k, G, s, t, u, H, I, v, J int32
	var K, L int32
	var i, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var ag, ah, ai, aj, l, ak float64
	w = m.G0
	b = w - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 81 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	Fn9177(m, b+112, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	c = B
h:
	r = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto i
	}
	g = r
j:
	if g == 0 {
		h = r
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = F
k:
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[56])))
	if int32(uint32(k)>>16) != h {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + G
	t = k & 65535
	u = t << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	aj = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = aj
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I != 195 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if ab != 1 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ge(l, float64(0)) == 0 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+112))
	v = c + base.I32_trunc_sat_f64_u(ak)
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(l, base.F64_convert_i32_s(J)) == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(l))+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
e:
	m.G0 = b + 2176
	return
a:
	return
g:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto m
	}
	e = n
n:
	if e == 0 {
		f = n
		goto o
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = C
o:
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(j)>>16) != f {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + D
	p = j & 65535
	q = p << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	ah = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ah
p:
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	c = d
	goto h
m:
	e = base.I32_trunc_sat_f64_u(ag)
	goto n
f:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9162(m, b+96, b+64, 436512, 3750864)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto p
i:
	g = base.I32_trunc_sat_f64_u(ai)
	goto j
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9162(m, b+80, b+32, 125312, 3750936)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
b:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9869(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, l, c, e, f, A, g, j, B, n, o, p, C int32
	var D, E, h, i, q, F, G int32
	var d, r, H, I, J, s, t, k, K, L, u, N, O, P, Q, R int64
	var S, T, U, V int64
	var v, W, w float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	v = *(*float64)(unsafe.Add(a, uint32(e)+24))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = v
	if r == 7 {
		goto d
	}
	f = l
e:
	if f == 0 {
		g = l
		goto f
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = A
f:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(j)>>16) != g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	n = c + B
	o = j & 65535
	p = o << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	W = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = W
g:
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+176, b+96, 445432, 4021584)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+8))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if k != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = w
	E = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	h = Fn10049(m, E, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn10109(m, h, q, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn9495(m, b+160, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
d:
	f = base.I32_trunc_sat_f64_u(v)
	goto e
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn9162(m, b+144, b+112, 443848, 4021512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = w
	goto i
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, u, d, v, w, x, y, z, A int32
	var e, f, B, C, D, E, F, g, G, H, I, J, K, L, N, h int64
	var i, j, k, c, l, n, O, P, Q, R, o int64
	var S, p, q float64
	r = m.G0
	a = r - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+368)) < 131073 {
		goto c
	}
	Fn8678(m, a+368)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	d = u + l1
	S = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = S
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	B = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	Fn10157(m, a+336, a+144, 316712, 3664608)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	Fn9886(m, a+288, a+128, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(g+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+288))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
f:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	m.G0 = a + 2416
	return
a:
	return
b:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if I&4294967167 != 67 {
		goto g
	}
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = K
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4689200351235014656
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4689200900990828544
	Fn10143(m, a+304, 3, a+224)
	b = m.M
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn9118(m, a+208, a+64, a+48, a+32, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn10015(m, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = H
	x = Fn10003(m, a+96)
	b = m.M
	if x != 0 {
		goto f
	}
	goto b
g:
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	Fn9072(m, a+272, a+80)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5365(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u int32
	var c, e, v, w, f, g, x, y, z, A, B, C, D, E, F, h int64
	var i, G, H, I, J, K, L, N, j, k, d, O, P int64
	var Q float64
	l = m.G0
	a = l - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	o = m.ExcPending
	if o != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
e:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn10157(m, a+304, a+96, 298784, 3484032)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	Fn9878(m, a+288, a+80, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if z&4294967167 != 67 {
		goto f
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = B
g:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = F
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	Fn9878(m, a+256, a+32, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if I&4294967167 != 67 {
		goto h
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
d:
	j = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4687006138342834176
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4688877094816448512
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4688864175554822144
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	Fn10143(m, l0, 5, a+112)
	b = m.M
	m.G0 = a + 2368
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	Fn9072(m, a+208, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	Fn9072(m, a+208, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, f, g, d, h, u, i, e, c, j, v, w, x int32
	var y, z, k, A, B, C, D, E, F int32
	var l, G float64
	var H, I, n, J, K, L, o, p, N, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, q int64
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 1
	d = Fn10114(m, f, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	u = Fn10113(m, h+3970, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	l = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = l
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	i = 2
	Fn9120(m, b+192, i)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = e + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if j != 0 {
		goto c
	}
	v = Fn10115(m, 475472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(v)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn9394(m, b+160, b+128, 2291424, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn9304(m, b+160, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn9166(m, b+208, b+48, 6328, b+32, 4304328, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = e + d
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = l
	Fn10056(m, d)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	B = Fn10113(m, h+3969, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if C == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9166(m, b+160, b+16, 6328, b, 4304976, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2288
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
f:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, e, g, z, h, f, A, B, d int32
	var i, j, C, k, D, l, n, o, p, E, F, G, H, I, J, K int64
	var L int64
	var c, q, r, s float64
	t = m.G0
	b = t - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	w = Fn9404(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(w)
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn10157(m, b+144, b+96, 590088, 2345640)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch e {
	case 0:
		goto f
	case 1:
		c = float64(216)
		goto a
	case 2:
		goto g
	case 3:
		goto e
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	default:
	}
	if e == 67 {
		goto k
	}
	if e != 195 {
		goto e
	}
k:
	c = float64(2856)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	g = Fn10129(m, b+80, 536, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if g != 0 {
		goto l
	}
	q = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	if g != 0 {
		goto n
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = 4693316029416210432
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn9239(m, b+128, b+64, -199021106)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto o
	}
	d = base.B2i32(o == 1) & base.F64_eq(r, s)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
n:
	m.G0 = b + 2240
	return
b:
	return
g:
	c = float64(96584)
	goto a
e:
	c = float64(111656)
	goto a
h:
	c = float64(96632)
	goto a
i:
	c = float64(96616)
	goto a
j:
	c = float64(96600)
	goto a
f:
	c = float64(536)
	goto a
l:
	q = float64(0)
	goto m
o:
	h = base.I32_wrap_i64(o)
	f = base.I32_wrap_i64(p)
	if f&-129 != 67 {
		goto p
	}
	if h&-129 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b))) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
		A = Fn10130(m, b+16, b)
		a = m.M
		d = A
		goto c
	}
p:
	if f != h {
		d = 0
		goto c
	}
	if f == 4 {
		I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
		J = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
		B = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(B == 0)
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s))
	goto c
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, d, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, e int64
	var Y float64
	f = m.G0
	b = f - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn10157(m, b+288, b+192, 183536, 5010288)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn10157(m, b+272, b+176, 621704, 5010360)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn1992(m, b+208, l1, b+160, b+144, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn10157(m, b+304, b+112, 183536, 5010432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn10157(m, b+208, b+96, 268120, 5010504)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	if base.I32_wrap_i64(d) != 7 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto d
	}
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn10157(m, b+256, b+80, 183536, 5010576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn10157(m, b+240, b+64, 268120, 5010648)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn10157(m, b+224, b+48, 244576, 5010720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1992(m, b+208, l1, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2368
	return
a:
	return
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, c, d, v, w, e, x, f, h, y, i, j int32
	var k, z, A int32
	var B, C, l, n, g, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, o, p, U, V, W, X, q int64
	var Y, Z, aa, ab float64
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
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	Y = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	Z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Z
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn9876(m, b+224, b+176, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn5891(m, b+288, b+112, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto e
	}
	e = 0
f:
	if e == 0 {
		f = u
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = x
g:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + y
	j = h & 65535
	k = j << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	ab = *(*float64)(unsafe.Add(a, uint32(i+k+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ab
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(aa)
	goto f
c:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn9162(m, b+192, b+48, 683432, 6129960)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, j, c, d, C, e, h, D, k, l, n, E int32
	var F, o, f, G, g, i, H, p, q, r, I, J int32
	var s, K, L, N, O, t, u, P, Q, R, S, T, U, v, w, V int64
	var W, X, Y, Z, aa, ab, ac, x int64
	var ad, ae, af, ag float64
	y = m.G0
	b = y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
f:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[63])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	ae = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ae
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9881(m, b+144, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[64])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	ag = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ag
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9933(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2240
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ad)
	goto h
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn9162(m, b+144, b+128, 441728, 3776784)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(af)
	goto l
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9162(m, b+144, b+80, 441936, 3776856)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, l, n, I, J, K, o, p, L, N, q, g, h, c, r int32
	var O, P, s, Q, t, R, u, v, w, x, i, S, y, T, U, V int32
	var W, X, Y, Z, z, aa, ab, A, B, j, C, D, ac, k, ad int32
	var d, ae, E, af, ag, ah, e, ai, aj, ak, al, f, F, am, an, ao int64
	var ap, G int64
	var aq, ar, as float64
	_, _, _, _, _ = K, N, O, V, X
	H = m.G0
	b = H - 2304
	m.G0 = b
	l = -1
	n = 0
g:
	if l == 1 {
		w = n
		goto b
	}
	if 33030144 <= uint32(b+256) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	if o < L {
		t = p
		goto d
	}
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	if q <= g {
		r = g
		goto h
	}
	h = g
i:
	if h != 0 {
		goto j
	}
	c = 8
k:
	if c < q {
		h = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	r = c
h:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	s = Fn8674(m, P, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	if s != 0 {
		goto l
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2304
	return
e:
	goto m
a:
	ab = int32(m.ExcTag)
	ap = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if w != 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	i = x + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aq
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + S
	E = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	ar = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn9929(m, b+208, b+72, b+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn9870(m, b+176, b+40, b+24, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = W + -1
	goto e
d:
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	u = R + t*164 + -164
	v = b + 140
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	t = Q
	goto d
j:
	c = h << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = Y + -1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Z + l1
	as = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	F = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	an = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9870(m, b+144, b+120, b+104, b+88)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
n:
	A = int32(ap)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 140
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto f
	}
	if C == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac == C {
		goto r
	}
	k = 0
s:
	if k != 0 {
		goto t
	}
	Fn66(m, j, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	l = k
	n = B
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = D
	goto s
}
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, j, c, k, d, v, e, i, w, l, n, o, x int32
	var p, f, y, q, z, A, B, C int32
	var g, D, E, F, G, H, I, J, r, K, L, N, h, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	aa = *(*float64)(unsafe.Add(a, uint32(k)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E == 7 {
		goto d
	}
	d = j
e:
	if d == 0 {
		e = j
		goto f
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
f:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + w
	n = i & 65535
	o = n << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ac = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	p = 2
	Fn9120(m, b+208, p)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = c + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if q != 0 {
		goto h
	}
	z = Fn10115(m, 428616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(z)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn9394(m, b+176, b+112, 2252328, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2304
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(ab)
	goto e
c:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn9162(m, b+176, b+128, 214592, 3679728)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto i
j:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto k
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, t, u, v, w, x, y, z, e, A, B int32
	var f, C, D, E, F, g, G, d, H, I, J, h, i, c, j, K int64
	var L, N, O, P, Q, k, l, n, R, o int64
	var S, T, U float64
	p = m.G0
	a = p - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+272, a+160, 721928, 5552016)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn10157(m, a+256, a+144, 723760, 5552088)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = S
	g = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+256, a+128, 750152, 5552160)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto c
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	h = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	Fn8869(m, a+240, a+112, a+96, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if w == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn9166(m, a+176, a+64, 750152, a+48, 5552232, 1)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	Fn10157(m, a+176, a+32, 750152, 5552304)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	e = z + l1
	U = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = U
	n = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	R = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn9887(m, a+176, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 2352
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 207208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2184576, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1088, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 207232, b+32, 2902056, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, d, x, y, z, A, B int32
	var C int32
	var e, f, D, E, F, G, H, I, J, K, g, L, N, O, c, P int64
	var Q, R, S, T, U, h, V, W, i int64
	var j, k, X, l, n float64
	_, _ = v, y
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+336)) < 131073 {
		goto d
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	e = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn9900(m, a+320, a+176, a+160)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+304, a+144, 101728, 5394984)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	Fn9881(m, a+240, a+128, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if 1 < uint64(g+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+240))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto e
	}
a:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 2384
	return
b:
	return
e:
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	d = w + l1
	O = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	X = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = X
	x = *(*int32)(unsafe.Add(b, _consts[10]))
	y = Fn10113(m, x+8534, l1)
	b = m.M
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	P = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	R = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	Fn7445(m, a+224, a+80, z, a+64, a+48, a+32, a+16)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(h+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+224))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
	goto a
f:
	if g == 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	u = Fn10003(m, a+96)
	b = m.M
	if u == 0 {
		goto a
	}
	goto e
c:
	C = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(C)
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 4607182418800017408
	goto a
g:
	if h == 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	B = Fn10003(m, a)
	b = m.M
	if B == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 125088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2102280, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+361, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2694768, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+288)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn7712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186808, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1108, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904864, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+672)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, t, u, v, w, x, y, z, e, A, B int32
	var f, C, D, E, F, g, G, d, H, I, J, h, i, c, j, K int64
	var L, N, O, P, Q, k, l, n, R, o int64
	var S, T, U float64
	p = m.G0
	a = p - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+272, a+160, 721928, 5553816)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn10157(m, a+256, a+144, 723760, 5553888)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = S
	g = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+256, a+128, 750152, 5553960)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto c
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	h = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	Fn8869(m, a+240, a+112, a+96, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if w == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn9166(m, a+176, a+64, 750152, a+48, 5554032, 1)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	Fn10157(m, a+176, a+32, 750152, 5554104)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	e = z + l1
	U = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = U
	n = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	R = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn9887(m, a+176, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 2352
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u, v int32
	var d, f, g, w, x, y, z, A, B, C, D, h, E, F, e, i int64
	var j, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, k, l, T, U float64
	n = m.G0
	b = n - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	R = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = R
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9876(m, b+304, b+192, b+176, b+160, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9886(m, l0, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(h+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	m.G0 = b + 2400
	return
a:
	return
b:
	T = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = U
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9876(m, b+256, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9886(m, b+208, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
e:
	if h == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	t = Fn10003(m, b+96)
	a = m.M
	if t != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7922(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, d, t, u, v, e, w, x int32
	var c, f, g, y, z, A, B, h, i, C, D, j, k, E, F, l int64
	var G, H, n, I, J, o, p, K, L int64
	var N, O float64
	q = m.G0
	a = q - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+304)) < 131073 {
		goto d
	}
	Fn8678(m, a+304)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(N) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	Fn9293(m, a+288, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	i = 4691408308022542336
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	Fn9233(m, a+272, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	k = -4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	Fn9877(m, a+256, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if e < 6 {
		goto c
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(O) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn9293(m, a+240, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	p = 4691408170583588864
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn9233(m, l0, a+16, a)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
b:
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	goto e
c:
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	goto f
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 210696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2188464, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn10113(m, A+1131, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2921568, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+768)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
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
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, k, c, d, A, e, i, B, l, n, o, C, D int32
	var p, f, E, g, j, F, q, r, s, G, H int32
	var h, I, J, K, L, t, u, N, O, P, Q, R, S, v, w, T int64
	var U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae float64
	x = m.G0
	b = x - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[75])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	ac = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ac
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9881(m, b+192, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[76])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + F
	r = j & 65535
	s = r << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	ae = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ae
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ab)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn9162(m, b+144, b+128, 244960, 3327936)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ad)
	goto k
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9162(m, b+144, b+80, 279288, 3328008)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, g, e, h, f, d, i, x, y, z, A, B int32
	var C, D, E, F, j, G int32
	var H, I, k, J, K, L, l, n, N, O, P, Q, R, S, T, U int64
	var o, p, c, q, r, s int64
	var V, W float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = 0
	g = 1
	e = Fn10114(m, w, g)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = f + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if i != 0 {
		goto c
	}
	x = Fn10115(m, 96944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(x)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn9394(m, b+256, b+144, 2099544, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn9304(m, b+256, b+112, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn10113(m, B+12, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == A {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9166(m, b+288, b+64, 6328, b+48, 2622768, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8869(m, b+208, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = f + e
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = W
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, c, i, u, v, w, x, d, y, e, f, z int32
	var j, k, l, A, B int32
	var C, D, E float64
	var n, F, G, H, o, p, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, g, h, Z, aa, ab, ac int64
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
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	Fn10157(m, b+272, b+192, 376, 2974416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	Fn8763(m, b+240, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	p = 4687639731918340096
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn9218(m, b+256, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = t
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[78])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + z
	k = f & 65535
	l = k << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	E = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
d:
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(D)
	goto f
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9162(m, b+208, b+48, 244504, 2974488)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, c, d, v, w, x, e, y, f, g, z, h int32
	var i, j, A, B, C, D, E int32
	var F, G, k, H, I, l float64
	var n, J, K, L, N, O, P, Q, R, o, S, T, U, p, q, V int64
	var W, X, Y, Z, aa, ab, ac int64
	r = m.G0
	b = r - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = F
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn10157(m, b+160, b+112, 710072, 5785512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9878(m, b+144, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn10157(m, b+128, b+64, 721928, 5785584)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	k = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = k
	if o == 7 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		f = u
		goto f
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = y
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[79])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	h = c + z
	i = g & 65535
	j = i << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	H = *(*float64)(unsafe.Add(a, uint32(h+j+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	B = Fn10129(m, b+32, 45304, 5)
	a = m.M
	if B == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn10157(m, b+128, b+16, 740440, 5785728)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(b)+152))
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if E|base.I32_trunc_sat_f64_u(I) != 0 {
		goto j
	}
	l = float64(1)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2256
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(k)
	goto e
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn9162(m, b+128, b+48, 835544, 5785656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10157(m, b+128, b, 740456, 5785800)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	goto i
j:
	l = float64(0)
	goto k
}
func Fn8734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, A, B, C, D, E, F, G, H, o, p, I, J, q, r int64
	var K, L, N, s, O, P, Q, t, R, S, T, U, V int64
	var W, b, X, u, h, f, v, d, Y, Z, aa, w, g, i, j, k int32
	var x, y, ab, ac, l, ad, ae, af, ag, ah, ai int32
	var aj, z, n float64
	e = 0
	W = m.G0
	b = W - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X != 72 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(aj)
	f = u + h
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < 1 {
		goto b
	}
	d = v + -1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) <= uint32(d) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(u+Z+d<<3)))
	if c == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa != 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g + h
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(j) <= uint32(d) {
		l = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(k) <= uint32(d) {
		l = g
		goto d
	}
	if uint32(j) < uint32(k) {
		goto g
	}
	x = k
h:
	y = (x - d) << 3
	if y == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryFill(m, g+ab+d<<3, int32(0), y)
i:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l+h))) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 240
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn8723(m, b+192, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn9188(m, b+208, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(z, float64(0)) != 0 {
		goto j
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9236(m, b+208, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto e
f:
	if c&4398046511104 != 0 {
		w = b + 176
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
g:
	x = j
	goto h
a:
	return
j:
	n = base.F64_add(z, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = n
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn9193(m, b+224, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = n
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn8735(m, b+176, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = n
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn9236(m, b+176, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto e
}
func Fn8817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, p, q, r, L, N, O, P, Q, R, i, S, T, U, V, s int64
	var W, X, t, Y, Z, aa, d, u, j, ab, ac, ad, ae, af int64
	var ag, b, k, l, ah, v, w, n, x, e, y, z, ai, c, f, A int32
	var aj, ak, B, C, al, D, o, E, am, an, ao, ap, F, aq, ar, as int32
	var at, au, av, G, H, aw, g, I, ax, J, K float64
	h = 0
	ag = m.G0
	b = ag - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(at) == 0) != 0 {
		goto c
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(au) == 0) != 0 {
		goto d
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn9303(m, b+192, b+96, b+80, 1083501751)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	v = b + 160
	w = 64
	n = b + w
	x = 48
	e = b + x
	y = 1
	z = 0
	ai = m.G0
	c = ai - 128
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = i
	f = Fn10106(m, z, 6)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = T
	Fn10112(m, f, z, c+w)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = V
	Fn10112(m, f, y, c+x)
	a = m.M
	s = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	Fn10112(m, f, 2, c+32)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A != 54 {
		goto h
	}
	av = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I32_trunc_sat_f64_u(av) == 89768 {
		goto i
	}
	G = float64(0)
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aj == 6 {
		goto k
	}
	H = float64(0)
l:
	g = H
m:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(g)
n:
	if B&1 != 0 {
		goto o
	}
	I = base.F64_convert_i32_s(y)
p:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = I
	t = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	Fn10112(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(f)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	C = base.I32_trunc_sat_f64_u(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(C)
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	o = D + C
	E = Fn10106(m, al, 4)
	a = m.M
q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn9207(m, b+128, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(an) < 3 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ao) <= 2 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(D+ap)+16))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	if 1 < uint64(j+-1) {
		goto s
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+112))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	m.G0 = b + 208
	return
c:
	Fn10017(m, 42, 63512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 60800)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	Fn9024(m, c+80, A, c+16)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(c)+80))
	g = aw
	goto m
i:
	G = float64(1)
	goto j
k:
	H = G
	goto l
g:
	ak = Fn10005(m, g)
	a = m.M
	B = ak
	goto n
o:
	I = float64(4)
	goto p
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	goto f
r:
	if d&4398046511104 != 0 {
		F = b + 192
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
b:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn10120(m, b+192, E, b)
	a = m.M
	goto q
s:
	if j == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	aq = Fn10003(m, b+16)
	a = m.M
	if aq != 0 {
		goto t
	}
	goto b
	goto b
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aW, aX, b, U, d, aY, V, W, X, Y, Z, aa, aZ, l, y, ab int32
	var e, a0, a1, a2, ac, a3, ad, ae, z, af, p, a4, ag, q, A, ah int32
	var ai, aj, r, ak, al, am, an, B, s, t, ao, ap, C, aq, ar, u int32
	var as, at, D, au, E, F, av, G, a5 int32
	var a6, v, H, a7, c, aw, f, ax, I, ay, g, w, az, aA, n, aB float64
	var h, i, aC, J, aD, aE float64
	var j, aF, a8, a9, ba, o, K, k, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, L, N, O, P, aR, aS, Q, R, x, S, aT, T, aU int64
	var aV, bb int64
	aW = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = U + base.I32_trunc_sat_f64_u(a6)
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	V = Fn10106(m, aW, aY)
	a = m.M
	if l3 < 2 {
		aa = 1
		goto m
	}
	W = l3 + -1
	X = 1
n:
	Y = X * 5
	Z = W + -1
	if Z != 0 {
		W = Z
		X = Y
		goto n
	}
	aa = Y
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ == 0 {
		goto o
	}
	l = 0
	y = aa
	v = float64(0)
p:
	if -1 < l {
		e = l
		goto q
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto r
	}
	ab = 0
s:
	e = ab
q:
	if 2147483646 < uint32(e) {
		goto c
	}
	if base.F64_ne(v, base.F64_convert_i32_u(e)) != 0 {
		goto c
	}
	H = float64(0)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a0) <= uint32(e) {
		c = H
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a1) <= uint32(e) {
		c = H
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int64)(unsafe.Add(a, uint32(U+a2+e<<3)))
	if j == 0 {
		c = H
		goto a
	}
	if 18444492273895866367 < uint64(j) {
		goto t
	}
	c = base.F64_reinterpret_i64(j)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	z = base.I32_trunc_sat_f64_s(c)
u:
	if z != -1 {
		E = z
		F = y
		goto e
	}
	aw = base.F64_convert_i32_s(y)
	f = base.F64_div(base.F64_convert_i32_s(l2), aw)
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
w:
	if p < 1 {
		goto x
	}
	a4 = base.I32_rem_u_s(p, int32(5))
	aB = base.F64_convert_i32_u(a4)
y:
	h = base.F64_add(aB, float64(127995))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto f
	}
	D = base.I32_trunc_sat_f64_s(h)
z:
	i = base.F64_div(aw, float64(5))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	E = D
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(E)
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn10120(m, b+80, V, b)
	a = m.M
	av = l + 1
	if av < l {
		goto B
	}
	G = av
C:
	aE = base.F64_convert_i32_s(G)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(aE, base.F64_convert_i32_u(a5)) != 0 {
		l = G
		y = F
		v = aE
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	m.G0 = b + 96
	return
r:
	ab = -1
	goto s
g:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = a7
	goto a
c:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn9290(m, b+80, b+32, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto D
	}
	goto g
t:
	if j&4398046511104 != 0 {
		ac = b + 80
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto a
D:
	return
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	ad = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	ae = ad
H:
	z = ae
	goto u
E:
	ad = -2147483648
	goto F
G:
	ae = 0
	goto H
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		af = 0
		goto I
	}
	ax = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ax)), f)
	if base.F64_lt(I, float64(0)) != 0 {
		goto J
	}
	ay = I
K:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
I:
	p = af
	goto w
J:
	ay = base.F64_add(I, ax)
	goto K
x:
	g = base.F64_convert_i32_s(p)
	w = float64(5)
	o = base.I64_reinterpret_f64(w)
	K = o << 1
	if K == 0 {
		goto h
	}
	if base.F64_ne(w, w) != 0 {
		goto h
	}
	k = base.I64_reinterpret_f64(g)
	ag = 2047
	q = base.I32_wrap_i64(int64(uint64(k)>>52)) & ag
	if q != ag {
		goto L
	}
h:
	az = base.F64_mul(g, w)
	n = base.F64_div(az, az)
b:
	aB = n
	goto y
L:
	aG = k << 1
	if uint64(K) < uint64(aG) {
		goto M
	}
	if aG == K {
		goto N
	}
	aA = g
O:
	n = aA
	goto b
M:
	A = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if q != 0 {
		goto P
	}
	ah = 0
	aH = k << 12
	if aH < 0 {
		r = ah
		goto Q
	}
	aI = aH
	ai = ah
R:
	aj = ai + -1
	aJ = aI << 1
	if -1 < aJ {
		aI = aJ
		ai = aj
		goto R
	}
	r = aj
Q:
	aK = k << (uint(base.I64_extend_i32_u(1-r)) % 64)
	if A != 0 {
		aM = aK
		ak = r
		goto i
	}
	aN = aK
	al = r
S:
	aO = o << 12
	if 0 <= aO {
		goto T
	}
	B = 0
U:
	L = o << (uint(base.I64_extend_i32_u(1-B)) % 64)
	N = aN
	s = al
	t = B
V:
	if s <= t {
		Q = N
		C = s
		goto j
	}
	O = N
	ao = s
W:
	P = O - L
	if P <= -1 {
		aR = O
		goto k
	}
	if P != 0 {
		aR = P
		goto k
	}
	n = base.F64_mul(g, float64(0))
	goto b
N:
	aA = base.F64_mul(g, float64(0))
	goto O
i:
	L = o&4503599627370495 | 4503599627370496
	N = aM
	s = ak
	t = A
	goto V
P:
	aL = k&4503599627370495 | 4503599627370496
	if A == 0 {
		aN = aL
		al = q
		goto S
	}
	aM = aL
	ak = q
	goto i
T:
	aP = aO
	am = 0
X:
	an = am + -1
	aQ = aP << 1
	if -1 < aQ {
		aP = aQ
		am = an
		goto X
	}
	B = an
	goto U
j:
	R = Q - L
	if R <= -1 {
		x = Q
		goto l
	}
	if R != 0 {
		x = R
		goto l
	}
	n = base.F64_mul(g, float64(0))
	goto b
Y:
	Q = aS
	C = t
	goto j
k:
	aS = aR << 1
	ap = ao + -1
	if t < ap {
		O = aS
		ao = ap
		goto W
	}
	goto Y
l:
	if 4503599627370495 < uint64(x) {
		T = x
		u = C
		goto Z
	}
	S = x
	aq = C
aa:
	ar = aq + -1
	aT = S << 1
	if uint64(S) < 2251799813685248 {
		S = aT
		aq = ar
		goto aa
	}
	T = aT
	u = ar
Z:
	if u <= 0 {
		goto ab
	}
	aU = T + -4503599627370496 | base.I64_extend_i32_u(u)<<52
ac:
	n = base.F64_reinterpret_i64(aU | k&int64(-9223372036854775807-1))
	goto b
ab:
	aU = int64(uint64(T) >> (uint(base.I64_extend_i32_u(1-u)) % 64))
	goto ac
f:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ad
	}
	as = 2147483647
ae:
	if base.F64_ne(h, h) != 0 {
		goto af
	}
	at = as
ag:
	D = at
	goto z
ad:
	as = -2147483648
	goto ae
af:
	at = 0
	goto ag
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		au = 0
		goto ah
	}
	aC = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aC)), i)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ai
	}
	aD = J
aj:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
ah:
	E = D
	F = au
	goto e
ai:
	aD = base.F64_add(J, aC)
	goto aj
B:
	G = 2147483647
	goto C
}
func Fn8912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, c, j, k, l, n, o, p, A, B, q, d, r, g, C int64
	var D, E, F, G, s int64
	var H, b, f, e, I, J, K, t, u, v, L, w, N, O, P, Q int32
	var x, R, S int32
	var T, U, y, z float64
	h = 0
	H = m.G0
	b = H - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = f + base.I32_trunc_sat_f64_u(T)
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(I) < 4 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(J) {
		goto h
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	u = Fn10151(m, b+64, b+48)
	a = m.M
	if u != 2 {
		w = u
		goto i
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if p&4294967295 == 2 {
		goto d
	}
	if p&4294967167 != 67 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+96))
	v = base.I32_trunc_sat_f64_u(U)
	if v == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+v)))
	w = base.B2i32(L == 0)
i:
	if w == 0 {
		goto d
	}
j:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9207(m, b+112, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 128
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+K)+24))
	if c == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		t = b + 112
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
d:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 3 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(P) {
		goto l
	}
k:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
b:
	g = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	if 1 < uint64(g+-1) {
		goto m
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+80))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
	goto e
f:
	return
l:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+Q)+16))
	if d == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		x = b + 112
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9149(m, b+112, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	goto e
m:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	R = Fn10003(m, b+32)
	a = m.M
	if R != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, n, o, g, p, q, r, h, s, t, u, v, c, i, w, x int64
	var d, y, z, A, B, C, D, E, F int64
	var G, b, H, I, J, K, j, L, k, e, N, O, P, l, Q, R int32
	var S, T int32
	var U, V, W, X, Y float64
	f = 0
	G = m.G0
	b = G - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 11 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn8795(m, b+240, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U))
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	Fn8932(m, b+240, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	V = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V))
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn8931(m, b+240, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	W = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	j = Fn10106(m, 0, 1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(j)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn8933(m, b+240, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(X, float64(0)) != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + j
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(k+P)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	if v != 11 {
		goto h
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn8823(m, b+224, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn8933(m, b+240, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_ne(Y, float64(0)) != 0 {
		goto f
	}
e:
	m.G0 = b + 256
	return
d:
	Fn10017(m, 42, 57856)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn10017(m, 42, 45760)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	goto c
g:
	if c&4398046511104 != 0 {
		l = b + 240
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, z, b, l, j, e, f, A, B, n, C, g, D, E, o, F int32
	var G, k int32
	var p, H, I, q, c, r, J, K, s, d, t, u, v, h, L, N int64
	var O, P, w, Q, R int64
	var S, x, y float64
	i = 0
	p = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	l = Fn10106(m, i, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l)
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn10112(m, l, i, b+80)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = j + base.I32_trunc_sat_f64_u(S)
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == i {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != 0 {
		goto e
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	g = f
a:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	if uint32(g) < 3 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(D) {
		goto g
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn9894(m, b+112, b+64, b+48, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(w+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = float64(0)
	k = base.F64_gt(x, y) | base.F64_lt(x, y)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	m.G0 = b + 192
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(j+B)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
		g = f
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		g = f
		goto a
	}
	if c&4398046511104 != 0 {
		n = b + 128
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		g = C
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	g = f
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+E)+16))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		o = b + 128
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
h:
	return
i:
	if base.B2i32(w == 0) != 0 {
		k = 0
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	G = Fn10003(m, b)
	a = m.M
	k = G
	goto c
}
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, v, w, x, y, h, z, p, R, S, T, U, A, B, V int32
	var C, i, W, j, k, D, e, E, F, f, q, X, r, s, Y, G int32
	var H, Z, I, aa, ab int32
	var ac, d, ad, ae, af, l, ag, n, c, J, t, ah, o float64
	var ai, K, aj, ak, al, am, an, ao, u, L, N, ap, aq, ar, g, as int64
	var at, au, av, O, P, aw, ax int64
	Q = m.G0
	b = Q - 160
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 72 {
		goto m
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(ac)
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_s(d)
n:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	p = z + w
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) <= uint32(h) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(S) <= uint32(h) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(z+T+h<<3)))
	if ai == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 160
	return
h:
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		o = t
		g = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		o = t
		g = u
		goto i
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn9293(m, b+128, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+128))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+136))
	o = ah
	g = ar
i:
	I = base.I32_wrap_i64(g)
	if I != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn8774(m, l0, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	goto c
m:
	if 11 < uint32(v+-80) {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	ae = *(*float64)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(af))))
	if A != -1 {
		H = A
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	B = b + 96
	l = float64(0)
	V = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(B)))
	i = C + base.I32_trunc_sat_f64_u(ag)
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(C+(W-j)+-4)))
	if k < V {
		c = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < D {
		s = D
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(B)+8))
	e = base.I32_wrap_i64(ao)
	if 83 <= e {
		goto q
	}
	f = 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < q {
		goto r
	}
	if k < j {
		c = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(k-j), base.F64_convert_i32_u(f)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto k
	}
	r = base.I32_trunc_sat_f64_s(n)
s:
	if r < 0 {
		c = l
		goto a
	}
	s = r
j:
	c = base.F64_convert_i32_u(s)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(c)
t:
	H = G
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_lt(ae, base.F64_convert_i32_s(H)) != 0 {
		goto u
	}
	J = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto c
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto w
	}
	x = 2147483647
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	y = x
z:
	h = y
	goto n
w:
	x = -2147483648
	goto x
y:
	y = 0
	goto z
b:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(w)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9319(m, b+144, b+80)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
q:
	if !(85 <= uint32(e)) {
		f = 2
		goto f
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto f
	}
	if e == 90 {
		goto A
	}
	E = 8
B:
	if e == 89 {
		goto C
	}
	F = E
D:
	f = F
	goto f
A:
	E = 4
	goto B
C:
	F = 2
	goto D
k:
	X = Fn10005(m, n)
	a = m.M
	r = X
	goto s
r:
	if q*f+j <= k {
		s = q
		goto j
	}
	c = l
	goto a
l:
	Y = Fn10005(m, c)
	a = m.M
	G = Y
	goto t
u:
	J = float64(1)
	goto v
d:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	if I&-129 == 67 {
		as = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn9072(m, b+128, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn9196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, O, aG, aH, d, P, Q, aI, aJ, R, S, e, T, U, aK int32
	var f, h, aL, aM, aN, y, aO, V, z, n, aP, aQ, W, aR, aS, aT int32
	var aU, X, Y, A, o, aV, aW, aX, Z, aY, g, i, aZ, a0, a1, B int32
	var a2, aa, C, p, a3, a4, ab, a5, a6, a7, a8, j, ac, D, E, ad int32
	var ae, af, ag, ah, q, ai, a9, aj, r, ba, s, t, ak, k, al, am int32
	var l, F, bb, G, H, bc, an, u, ao, ap, aq, ar, as, at, I, J int32
	var au, bd, be, av, aw int32
	var ax, ay, bf, bg, bh, bi, bj, bk, az, bl, bm, aA, bn, bo, bp, bq int64
	var aB, br, bs, K, aC, bt, bu, bv int64
	var bw, bx, aD, L, aE, N, v, by, w, c, x float64
	_, _, _, _, _, _ = aM, aR, aU, a0, a5, a8
	aF = m.G0
	b = aF - 64
	m.G0 = b
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ax == 0 {
		goto o
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = base.B2i32(ax != 0) | base.B2i32(base.I32_trunc_sat_f64_u(bw) != 0)
p:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn9439(m, b+48, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bi
	aH = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(bx)
	Q = *(*int32)(unsafe.Add(a, uint32(d+P)))
	if O == aH {
		R = Q
		goto q
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	aI = Fn9197(m, b+16, Q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	R = aI
q:
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if az == 195 {
		aC = az
		aE = aD
		goto f
	}
	S = d + base.I32_trunc_sat_f64_u(aD)
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = e + 6
	if uint32(T) < 8193 {
		goto r
	}
	U = 195
	aK = m.G0
	f = aK - 32
	m.G0 = f
	h = T
g:
	aL = *(*int32)(unsafe.Add(a, _consts[80]))
	if aL != 0 {
		goto s
	}
	Fn10023(m)
	a = m.M
	goto g
o:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l3))) = ay
	O = 0
	goto p
e:
	return
f:
	q = base.I32_trunc_sat_f64_u(aE)
	N = float64(0)
	if base.I32_wrap_i64(aC) != 0 {
		goto t
	}
	if q == 0 {
		x = N
		goto b
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d+q)))
	if ai != -1 {
		u = ai
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	v = float64(0)
	a9 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(b)))
	r = aj + base.I32_trunc_sat_f64_u(by)
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aj+(ba-s)+-4)))
	if t < a9 {
		c = v
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ak {
		H = ak
		goto h
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = base.I32_wrap_i64(bv)
	if 83 <= k {
		goto v
	}
	l = 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < F {
		goto w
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
x:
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
	an = base.I32_trunc_sat_f64_s(c)
y:
	u = an
u:
	ao = R - u
	if ao < 0 {
		x = N
		goto b
	}
	if u < 1 {
		goto z
	}
	ap = ao + P
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto A
	}
	ar = aq
B:
	as = 2147483647
	if uint32(q) < uint32(as) {
		goto C
	}
	at = as
D:
	I = at + d + 4
	J = ar + d + 4
	au = u
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bd != be {
		x = N
		goto b
	}
	av = 1
	aw = au + -1
	if aw != 0 {
		I = I + av
		J = J + av
		au = aw
		goto E
	}
z:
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
	ac = 4
	D = j + d + ac
	E = S + ac
	ad = e
F:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(ae) <= 255 {
		goto G
	}
	K = 0
	L = float64(0)
H:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l2))) = L
	aC = K
	aE = L
	goto f
r:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[81]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[82]))))
	A = X * 12
	o = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	if uint32(aV) <= uint32(o) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83]))) = o + Y
	aW = *(*int32)(unsafe.Add(a, _consts[85]))
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(o)>>4)))) = uint8(aX)
	j = o
	goto d
J:
	j = W
	goto d
K:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bo = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bo) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[88]))
	aU = Fn9991(m, aT, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = f + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = n + V
	aQ = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(n)>>4)))) = uint8(U)
	W = n
	goto l
s:
	aM = 0
	bl = *(*int64)(unsafe.Add(a, _consts[89]))
	bm = *(*int64)(unsafe.Add(a, _consts[90]))
	aA = bl + bm
	bn = Fn10050(m)
	a = m.M
	if aA < bn {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aA)
	a = m.M
M:
	if !(uint32(h) < 8193) {
		aN = Fn10052(m, h, U)
		a = m.M
		W = aN
		goto l
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[81]))))
	aO = Fn10048(m, y)
	a = m.M
	if aO == 0 {
		goto K
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[82]))))
	z = y * 12
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	if uint32(aP) <= uint32(n) {
		h = V
		goto g
	}
	goto L
I:
	Z = 195
	aY = m.G0
	g = aY - 32
	m.G0 = g
	i = Y
m:
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aZ != 0 {
		goto N
	}
	Fn10023(m)
	a = m.M
	goto m
O:
	j = ab
	goto d
P:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	bs = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bs) >> 20)
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	a8 = Fn9991(m, a7, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = g + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83]))) = p + aa
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(p)>>4)))) = uint8(Z)
	ab = p
	goto n
N:
	a0 = 0
	bp = *(*int64)(unsafe.Add(a, _consts[89]))
	bq = *(*int64)(unsafe.Add(a, _consts[90]))
	aB = bp + bq
	br = Fn10050(m)
	a = m.M
	if aB < br {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aB)
	a = m.M
R:
	if !(uint32(i) < 8193) {
		a1 = Fn10052(m, i, Z)
		a = m.M
		ab = a1
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[81]))))
	a2 = Fn10048(m, B)
	a = m.M
	if a2 == 0 {
		goto P
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[82]))))
	C = B * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	if uint32(a3) <= uint32(p) {
		i = aa
		goto m
	}
	goto Q
k:
	ag = 0
	if ag < e {
		goto S
	}
	ah = ag
T:
	*(*int32)(unsafe.Add(a, uint32(d+j))) = ah
	K = 195
	L = base.F64_convert_i32_u(j)
	goto H
G:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ae)
	af = ad + -1
	if af != 0 {
		D = D + 1
		E = E + 2
		ad = af
		goto F
	}
	goto k
S:
	ah = e
	goto T
v:
	if !(85 <= uint32(k)) {
		l = 2
		goto c
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto c
	}
	if k == 90 {
		goto U
	}
	al = 8
V:
	if k == 89 {
		goto W
	}
	am = al
X:
	l = am
	goto c
U:
	al = 4
	goto V
W:
	am = 2
	goto X
i:
	bb = Fn10005(m, w)
	a = m.M
	G = bb
	goto x
w:
	if F*l+s <= t {
		H = F
		goto h
	}
	c = v
	goto a
j:
	bc = Fn10005(m, c)
	a = m.M
	an = bc
	goto y
A:
	ar = ap
	goto B
C:
	at = q
	goto D
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, n, o, c, p, q, r, s, t, u, v, w, x, y int64
	var z, A, B, C, D, E, e, F, G, H, I, J, K, L, N, O int64
	var P, Q, R int64
	var S, b, f, h, T, i, U, j, V, W, X, Y, Z int32
	var aa, g float64
	d = 0
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != h) == h {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn8791(m, b+288, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if c == 1 {
		goto c
	}
	if base.I32_wrap_i64(c) != 6 {
		goto g
	}
	i = base.I32_trunc_sat_f64_u(g)
	if i != 94632 {
		j = i
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn8856(m, l0, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	m.G0 = b + 320
	return
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y&4294967167 != 67 {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	Fn9524(m, b+272, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn8791(m, b+304, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto e
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
d:
	if c != 7 {
		goto c
	}
	if j == 0 {
		goto b
	}
	goto c
g:
	if c == 0 {
		goto b
	}
	j = base.I32_trunc_sat_f64_u(g)
	goto d
h:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn9072(m, b+256, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, n, o, c, p, q, r, s, t, u, v, w, x, y int64
	var z, A, B, C, D, E, e, F, G, H, I, J, K, L, N, O int64
	var P, Q, R int64
	var S, b, f, h, T, i, U, j, V, W, X, Y, Z int32
	var aa, g float64
	d = 0
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != h) == h {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn8791(m, b+288, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if c == 1 {
		goto c
	}
	if base.I32_wrap_i64(c) != 6 {
		goto g
	}
	i = base.I32_trunc_sat_f64_u(g)
	if i != 94648 {
		j = i
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9527(m, l0, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	m.G0 = b + 320
	return
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y&4294967167 != 67 {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	Fn9524(m, b+272, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn8791(m, b+304, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto e
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
d:
	if c != 7 {
		goto c
	}
	if j == 0 {
		goto b
	}
	goto c
g:
	if c == 0 {
		goto b
	}
	j = base.I32_trunc_sat_f64_u(g)
	goto d
h:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn9072(m, b+256, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F int32
	var c, d, e, f float64
	var l, n, o, p, G, h, q, r, s, t, H, i, u, v, w, x int64
	var I, j, y, z, A, B, J, k, g, K, L, N, O int64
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
		goto a
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto a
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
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
f:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto c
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
g:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto d
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto d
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
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9895(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	m.G0 = b + 96
	return
j:
	Fn10017(m, 42, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
w:
	G = Fn9997(m, c)
	a = m.M
	h = G
	goto e
l:
	p = 9221120237041090560
	goto m
b:
	i = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
n:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	H = Fn9997(m, d)
	a = m.M
	i = H
	goto f
o:
	t = 9221120237041090560
	goto p
c:
	j = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	I = Fn9997(m, e)
	a = m.M
	j = I
	goto g
r:
	x = 9221120237041090560
	goto s
d:
	k = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	J = Fn9997(m, f)
	a = m.M
	k = J
	goto h
u:
	B = 9221120237041090560
	goto v
i:
	return
}
func Fn9938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9618(m, l0, b+192, b+176, b+160)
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
	v = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn10157(m, b+272, b+144, 1236960, 6362312)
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
	Fn9530(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[95])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10067(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var x, y, c, b, h, aq, ar, as, z, i, A, j, f, k, at, B int32
	var au, C, av, aw, ax, ay, az, aA, aB, aC, aD, aE, D, E, aF, aG int32
	var aH, aI, aJ, F, G, aK, H, aL, aM, I, J, aN, l, aO, aP, aQ int32
	var aR, aS, n, aT, K, aU, o, L, N, O, d, aV, P, aW, aX, p int32
	var aY, aZ, a0, a1, a2, q, Q, R, r, a3, a4, a5, S, a6, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, a7, a8, ad, a9, ae, g, ba, s int32
	var t, bb, bc, af, u, ag int32
	var ah float64
	var bd, e, be, ai, bf, bg, bh, v, aj, bi, ak, al, am, an, w, ao int64
	var ap, bj, bk int64
	_, _, _, _, _, _, _, _, _ = aq, aw, aG, aI, aV, a4, a7, a9, bb
	x = 72
	if uint32(l1+-51) < 7 {
		goto l
	}
	y = l1
m:
	if l1 == 33 {
		goto n
	}
	c = y
o:
	if uint32(c) < 3 {
		goto a
	}
	if c != 4 {
		ah = l0
		goto p
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	ah = base.F64_add(l0, float64(-2.251799813685248e+15))
p:
	b = base.I32_trunc_sat_f64_s(ah)
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if c&-129 != 67 {
		goto q
	}
	if uint32(b) < uint32(h) {
		goto a
	}
q:
	aq = base.B2i32(b < 1)
	if b < 1 {
		goto c
	}
	if uint32(b) < uint32(h) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(ar) <= uint32(b) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[96]))
	z = int32(uint32(b) >> 8)
	i = z & 8388576
	A = 3
	j = z & 28
	f = as + i<<(uint(A)%32) + j<<(uint(A)%32)
	bd = *(*int64)(unsafe.Add(a, uint32(f)))
	k = int32(uint32(b) >> 4)
	e = int64(1) << (uint(base.I64_extend_i32_u(k)) % 64)
	if bd&e == 0 {
		goto c
	}
	at = 0
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	if B == at {
		goto r
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if be&e == 0 {
		goto a
	}
r:
	ai = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if ai&e == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, _consts[85]))
	C = au + k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if av != c&255 {
		goto t
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[98]))
	ay = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = ax | ay
	return
a:
	return
l:
	y = x
	goto m
n:
	c = x
	goto o
d:
	a9 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	ba = *(*int32)(unsafe.Add(a, _consts[101]))
	if g != ba {
		af = ae
		u = g
		goto u
	}
	if g != 0 {
		goto v
	}
	s = 4096
w:
	t = Fn8674(m, ae, s<<3)
	a = m.M
	if t == 0 {
		goto x
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = s
	*(*int32)(unsafe.Add(a, _consts[99])) = t
	bc = *(*int32)(unsafe.Add(a, _consts[100]))
	af = t
	u = bc
u:
	*(*int32)(unsafe.Add(a, _consts[100])) = u + 1
	ag = af + u<<3
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ag))) = b
	goto a
e:
	if c == 67 {
		goto a
	}
	if c == 195 {
		goto a
	}
	goto d
y:
	if int32(1)<<(uint(H)%32)&-1073740223 != 0 {
		goto a
	}
	goto e
c:
	if b < 1 {
		goto a
	}
	if uint32(h) <= uint32(b) {
		goto a
	}
	if 66 < c {
		goto z
	}
	switch c + -4 {
	case 0, 1, 2, 5, 6, 7, 8, 24, 25, 26, 27, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto b
	case 3:
		goto A
	default:
		goto a
	}
s:
	if c != 7 {
		goto B
	}
	aF = Fn10058(m, b)
	a = m.M
	if aF == 0 {
		goto a
	}
B:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai | e
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = aH | B
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[96]))
	F = 3
	G = aJ + i<<(uint(F)%32) + j<<(uint(F)%32)
	bg = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bg | e
	aK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*uint8)(unsafe.Add(a, uint32(aK+k))) = uint8(c)
	H = c + -4
	if uint32(H) <= 31 {
		goto y
	}
	goto e
t:
	if c != 7 {
		goto C
	}
	az = Fn10058(m, b)
	a = m.M
	if az == 0 {
		goto a
	}
C:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[98]))
	aC = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = aB | aC
	aD = Fn10075(m, b, c)
	a = m.M
	if aD == aA {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[96]))
	D = 3
	E = aE + i<<(uint(D)%32) + j<<(uint(D)%32)
	bf = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bf | e
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(c)
	goto d
b:
	a3 = Fn10063(m, b, c)
	a = m.M
	if a3 != 0 {
		ad = 0
		goto D
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[102]))
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	if a5<<1 < S {
		T = S
		goto E
	}
	Fn10064(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[103]))
	T = a6
E:
	U = *(*int32)(unsafe.Add(a, _consts[104]))
	V = T + -1
	w = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	ao = 33
	ap = (int64(uint64(w)>>(uint(ao)%64)) ^ w) * -49064778989728563
	W = V & base.I32_wrap_i64(int64(uint64(ap)>>(uint(ao)%64))^ap)
	X = U + W<<3
	bj = *(*int64)(unsafe.Add(a, uint32(X)))
	if bj == 0 {
		ab = X
		goto F
	}
	Y = W
G:
	Z = (Y + 1) & V
	aa = U + Z<<3
	bk = *(*int64)(unsafe.Add(a, uint32(aa)))
	if bk != 0 {
		Y = Z
		goto G
	}
	ab = aa
F:
	*(*int64)(unsafe.Add(a, uint32(ab))) = w
	ac = 1
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = a8 + ac
	ad = ac
D:
	if ad == 0 {
		goto a
	}
	goto d
H:
	if b < 1 {
		goto f
	}
	aM = 0
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	J = int32(uint32(b) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(I+J&67108608+J&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, _consts[105]))
	l = int32(uint32(b) >> 13)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+l))))
	switch aO + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		n = aM
	}
g:
	v = base.I64_extend_i32_u(n)
L:
	if v < 16 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aU + b
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(L) < uint32(N) {
		goto M
	}
	O = N
N:
	aj = base.I64_extend_i32_u(O) << 3
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d != b+16 {
		goto O
	}
	r = base.B2i32(uint64(aj+16) <= uint64(v))
h:
	if r == 0 {
		goto a
	}
	goto b
A:
	aL = Fn10058(m, b)
	a = m.M
	if aL != 0 {
		goto b
	}
	goto a
z:
	if c == 67 {
		goto b
	}
	if c == 72 {
		goto H
	}
	if c == 195 {
		goto b
	}
	goto a
f:
	r = 0
	goto h
i:
	r = R
	goto h
I:
	aT = 0
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(K) <= uint32(b) {
		R = aT
		goto i
	}
	v = base.I64_extend_i32_u(K) - base.I64_extend_i32_u(b)
	goto L
K:
	aR = *(*int32)(unsafe.Add(a, _consts[106]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+l*12)+8))
	n = aS << 13
	goto g
J:
	aP = *(*int32)(unsafe.Add(a, _consts[106]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+l*12))))
	n = aQ
	goto g
M:
	O = L
	goto N
O:
	aV = base.B2i32(d < 1)
	if d < 1 {
		goto j
	}
	P = int32(uint32(d) >> 5)
	bi = *(*int64)(unsafe.Add(a, uint32(I+P&67108608+P&224)))
	if int64(uint64(bi)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto j
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[105]))
	p = int32(uint32(d) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+p))))
	switch aY + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		q = aW
	}
k:
	an = base.I64_extend_i32_u(q)
R:
	R = base.B2i32(aj <= an)
	goto i
j:
	ak = -1
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(Q) <= uint32(d) {
		goto S
	}
	al = base.I64_extend_i32_u(Q) - base.I64_extend_i32_s(d)
T:
	if d < 1 {
		goto U
	}
	am = al
V:
	an = am
	goto R
Q:
	a1 = *(*int32)(unsafe.Add(a, _consts[106]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+p*12)+8))
	q = a2 << 13
	goto k
P:
	aZ = *(*int32)(unsafe.Add(a, _consts[106]))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+p*12))))
	q = a0
	goto k
S:
	al = ak
	goto T
U:
	am = ak
	goto V
x:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	s = g << 1
	goto w
}
func Fn10096(m *base.Module) {
	a := m.M
	var q, b, f, r, s, t, g, e, u, h, i, j, k, l, v, w int32
	var n, o int32
	var c, x, y int64
	var d, p float64
	_ = r
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[107]))
	if f < 1 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f
	e = s
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t + u
	c = *(*int64)(unsafe.Add(a, uint32(h)))
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
a:
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		p = d
		goto f
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		goto b
	}
	p = base.F64_add(d, float64(-2.251799813685248e+15))
f:
	k = 1
	l = base.I32_trunc_sat_f64_s(p)
	if l < k {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(l) < uint32(v) {
		n = k
		goto g
	}
b:
	w = Fn10066(m, d, j)
	a = m.M
	n = w
g:
	if n != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -2251799813685248
h:
	o = g + -1
	if o != 0 {
		g = o
		e = e + 4
		goto d
	}
c:
	m.G0 = b + 32
	return
e:
	if c&4398046511104 != 0 {
		i = b + 16
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn10151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, x, y, d, e, z, r, n, A, B, I, J, s, t, u int32
	var v, w, b int32
	var C, D, K, L, g, o, i, l, N, O, P, Q, R, S, T, j int64
	var k int64
	var U, V, f, h, E, F, G, p, q, W, X float64
	H = m.G0
	c = H - 64
	m.G0 = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = base.I32_wrap_i64(C)
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	y = base.I32_wrap_i64(D)
	if y != 1 {
		goto f
	}
	if x == 1 {
		goto d
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = C
	d = x
	o = D
	e = y
	i = K
	l = L
	f = U
	h = V
e:
	z = 1
	if e == 0 {
		r = z
		goto g
	}
	r = base.B2i32(e == 7) & base.B2i32(base.I32_trunc_sat_f64_u(h) == 0)
g:
	if d == 0 {
		B = z
		goto h
	}
	n = base.I32_trunc_sat_f64_u(f)
	A = base.B2i32(d == 7) & base.B2i32(n == 0)
	if r|A != 1 {
		goto i
	}
	B = A
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	b = r & B
a:
	m.G0 = c + 64
	return b
d:
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.F64_eq(W, X)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	goto d
i:
	if e&-129 != 67 {
		goto k
	}
	if d&-129 == 67 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
		*(*float64)(unsafe.Add(a, uint32(l1))) = f
		*(*float64)(unsafe.Add(a, uint32(l0))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
		N = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
		O = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c))) = O
		P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
		I = Fn10130(m, c+16, c)
		a = m.M
		b = I
		goto a
	}
k:
	if e != 2 {
		goto l
	}
	j = 1
	k = l
	p = f
	q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
m:
	v = base.I32_wrap_i64(k)
	w = base.I32_wrap_i64(j)
	if w != 1 {
		g = k
		d = v
		o = j
		e = w
		i = j
		l = k
		f = p
		h = q
		goto e
	}
	if v != 1 {
		g = k
		d = v
		o = j
		e = w
		i = j
		l = k
		f = p
		h = q
		goto e
	}
	goto j
l:
	if d == 2 {
		j = i
		k = 1
		p = base.F64_convert_i32_u(n)
		q = h
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	if e != 4 {
		goto n
	}
	if d == 4 {
		Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
		S = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
		J = Fn10146(m, c+48, c+32)
		a = m.M
		b = base.B2i32(J == 0)
		goto a
	}
n:
	if 4 < uint32(e) {
		goto o
	}
	if e != 3 {
		goto b
	}
o:
	if e == 67 {
		goto b
	}
	if e == 195 {
		goto b
	}
	s = base.B2i32(e == 5)
p:
	if 4 < uint32(d) {
		goto q
	}
	if d != 3 {
		goto c
	}
q:
	if d == 67 {
		goto c
	}
	if d == 195 {
		goto c
	}
	t = base.B2i32(d == 5)
r:
	if s|t != 0 {
		goto s
	}
	if o != g {
		b = 0
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto t
	}
	b = base.F64_eq(E, f)
	goto a
s:
	u = 2
	if s == 0 {
		b = u
		goto a
	}
	if t == 0 {
		b = u
		goto a
	}
	if e == 5 {
		goto u
	}
	if d != 5 {
		goto v
	}
u:
	if o != g {
		b = 0
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto w
	}
	b = base.F64_eq(F, f)
	goto a
b:
	s = 1
	goto p
c:
	t = 1
	goto r
t:
	b = base.B2i32(base.I32_trunc_sat_f64_u(E) == n)
	goto a
v:
	if e != d {
		b = u
		goto a
	}
	if o != g {
		b = 0
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto x
	}
	b = base.F64_eq(G, f)
	goto a
w:
	b = base.B2i32(base.I32_trunc_sat_f64_u(F) == n)
	goto a
x:
	b = base.B2i32(base.I32_trunc_sat_f64_u(G) == n)
	goto a
}
func Fn10173(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E int32
	var c, d, e, f float64
	var l, n, o, p, F, h, q, r, s, t, G, i, u, v, w, x int64
	var H, j, y, z, A, B, I, k, C, g, J, K, L int64
	D = m.G0
	b = D - 112
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = l + -1
	if 3 < uint64(n) {
		goto a
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto j
	}
	p = o
k:
	h = p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	s = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(s) {
		goto m
	}
	t = s
n:
	i = t
f:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto p
	}
	x = w
q:
	j = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto d
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto r
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	k = B
h:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	J = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9895(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto u
	}
	m.G0 = b + 112
	return
a:
	h = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
v:
	F = Fn9997(m, c)
	a = m.M
	h = F
	goto e
j:
	p = 9221120237041090560
	goto k
b:
	i = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	G = Fn9997(m, d)
	a = m.M
	i = G
	goto f
m:
	t = 9221120237041090560
	goto n
c:
	j = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	H = Fn9997(m, e)
	a = m.M
	j = H
	goto g
p:
	x = 9221120237041090560
	goto q
d:
	k = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
r:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	I = Fn9997(m, f)
	a = m.M
	k = I
	goto h
s:
	B = 9221120237041090560
	goto t
u:
	return
}
