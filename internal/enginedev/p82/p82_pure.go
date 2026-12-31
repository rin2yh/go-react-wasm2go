package p82

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p81"
	"math"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, g, h, i, C, j int32
	var D, E int32
	var c, F, G, H, I, J, K, L, N, O, P, Q, R, k, l, f int64
	var n, S, T, U, V, W, X, o, Y, Z, p int64
	var aa, d, e, q, r, ab float64
	_ = C
	s = m.G0
	b = s - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+240)) < 131073 {
		goto d
	}
	Fn1428(m, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn3808(m, b+224, b+144, 146928, 1328984)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if w != 7 {
		goto e
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto f
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn3808(m, b+208, b+128, 146928, 1329056)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn3808(m, b+192, b+112, 148144, 1329128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn3808(m, b+176, b+96, 91536, 1329200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn3808(m, b+160, b+80, 148144, 1329272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn3808(m, b+160, b+64, 91536, 1329344)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if f != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	g = base.B2i32(n != 1) | base.F64_ne(d, e)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(g)
	if g != 0 {
		goto c
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2288
	return
a:
	return
c:
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn1160(m, b+160, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto h
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto b
	}
h:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn881(m, b+160, l1, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	h = base.I32_wrap_i64(n)
	i = base.I32_wrap_i64(f)
	if i&-129 != 67 {
		goto i
	}
	if h&-129 == 67 {
		goto j
	}
i:
	if i == h {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	goto c
j:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	j = Fn3789(m, b+48, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	if j != 0 {
		goto l
	}
	r = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = r
	if j != 0 {
		goto b
	}
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	C = base.B2i32(base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto n
	}
	q = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = q
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto c
	}
	goto b
n:
	q = float64(1)
	goto o
l:
	r = float64(0)
	goto m
}
func Fn50(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, q, d, r, s, k, f, H, I, J, K, e, L int32
	var t, g, u, v, h, N, i, l, O, w, x, y, P, z, Q, R int32
	var S, T, U, A, V, B, W, X, n, o, p int32
	var Y, Z, aa, ab float64
	var ac, ad, ae, af, ag, ah, ai, j, aj, ak, C, c, D, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	E = m.G0
	b = E - 4480
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	k = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(H) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = f + s
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(f)>>4)))) = uint8(J)
	e = f
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ac == 7 {
		goto h
	}
	h = v
i:
	if h == 0 {
		i = q
		goto j
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = N
j:
	if i == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(l)>>16) != i {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + O
	x = l & 65535
	y = x << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ad
	Z = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = Z
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	z = d + l1
	aa = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = aa
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j
	if 33030144 <= uint32(b+2432) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+2432)) < 131073 {
		goto d
	}
	Fn1428(m, b+2432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn3808(m, b+2416, b+176, 145080, 1301840)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	A = Fn3676(m, T, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 198
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(A)
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = C
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn508(m, b+2336, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto e
	}
	if o&2147483519 == 67 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0) != 0 {
		p = n
		goto m
	}
e:
	p = b
m:
	aA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
n:
	m.G0 = b + 4480
	return
a:
	return
f:
	K = Fn3698(m, s, 72)
	a = m.M
	e = K
	goto g
h:
	h = base.I32_trunc_sat_f64_u(Y)
	goto i
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	Fn1555(m, b+2432, b+192, 171672, 1430648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto n
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, c, i, G, j, k, l, H, n, o, I int32
	var J, K, L, p, N, O, P int32
	var Q, R, S, T, U, V, W, q, f, X, r, s, t, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, u int64
	var v, e, w, g, x, ak, d, y, h, z, al, am, an, A, ao float64
	B = m.G0
	b = B - 2288
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+176)) < 131073 {
		goto d
	}
	Fn1428(m, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn3808(m, b+2272, b+160, 122232, 1167272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	c = F + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(i) & 255
	S = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if S == 1 {
		j = b + 2272
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn1524(m, b+2240, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = b + 2240
e:
	e = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if i&255 == 1 {
		d = v
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn1524(m, b+2224, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	d = ak
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if I != 1 {
		goto k
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(al, base.F64_convert_i32_s(o&l)) != 0 {
		goto l
	}
k:
	am = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = am
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn2476(m, b+2272, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = an
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	Fn3725(m, l1)
	a = m.M
m:
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = A
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = t
	if s != t {
		goto n
	}
	if base.F64_lt(A, float64(0)) != 0 {
		goto b
	}
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn479(m, b+2272, l1, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn474(m, b+2272, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2288
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		k = 0
		goto p
	}
	w = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), w)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	x = g
r:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
p:
	l = k
	goto g
q:
	x = base.F64_add(g, w)
	goto r
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto s
	}
	y = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	z = h
u:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
s:
	o = n
	goto j
t:
	z = base.F64_add(h, y)
	goto u
l:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn479(m, b+2272, l1, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(p)
	ao = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = ao
	if uint32(p) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	K = Fn3802(m, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, F, c, i, G, j, k, l, H, n, o, I int32
	var J, K, L, p, N, O, P int32
	var Q, R, S, T, U, V, W, q, f, X, r, s, t, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, u int64
	var v, e, w, g, x, ao, d, y, h, z, ap, aq, ar, A, as float64
	B = m.G0
	b = B - 2320
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+208)) < 131073 {
		goto d
	}
	Fn1428(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn3808(m, b+2304, b+192, 122232, 1167272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	c = F + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(i) & 255
	S = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if S == 1 {
		j = b + 2304
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn1524(m, b+2272, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = b + 2272
e:
	e = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if i&255 == 1 {
		d = v
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn1524(m, b+2256, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	d = ao
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if I != 1 {
		goto k
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(ap, base.F64_convert_i32_s(o&l)) != 0 {
		goto l
	}
k:
	aq = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = aq
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn2476(m, b+2304, b+144, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = ar
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	Fn3725(m, l1)
	a = m.M
m:
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = A
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = t
	if s != t {
		goto n
	}
	if base.F64_lt(A, float64(0)) != 0 {
		goto b
	}
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn480(m, b+2304, l1, b+80, b+64, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn474(m, b+2304, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2320
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		k = 0
		goto p
	}
	w = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), w)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	x = g
r:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
p:
	l = k
	goto g
q:
	x = base.F64_add(g, w)
	goto r
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto s
	}
	y = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	z = h
u:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
s:
	o = n
	goto j
t:
	z = base.F64_add(h, y)
	goto u
l:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn480(m, b+2304, l1, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(p)
	as = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = as
	if uint32(p) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	K = Fn3802(m, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, c, x, y, z, f, A, g, B, C, D, E int32
	var F, G, H int32
	var d, h, i, I, J, K, L, j, e, N, O, P, Q, R, S, k int64
	var l, T, U, n, V, W, X, Y, Z, aa, ab, ac, ad, o int64
	var p, ae, q, af, ag, r, s, ah float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+304)) < 131073 {
		goto b
	}
	Fn1428(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = p
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i
	if h != i {
		goto f
	}
	if base.F64_ge(p, float64(0)) != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2384
	return
a:
	return
g:
	Fn3696(m, 42, 84208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	N = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn2476(m, b+272, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(f) & 255
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if O == 1 {
		g = b + 272
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn1524(m, b+240, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = b + 240
h:
	af = *(*float64)(unsafe.Add(a, uint32(g)))
	if f&255 == 1 {
		r = q
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn1524(m, b+224, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = ag
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto g
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = 4684688367831482368
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1778(m, b+2368, b+80, b+64, 1691921956)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = base.F64_sub(af, r)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = s
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if V != n {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_add(s, ah)
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1560(m, b+240, b+16, 158568, b, 1533248, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = -4616189618054758400
	goto d
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	x = Fn3802(m, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto d
	}
	goto c
j:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn1975(m, b+192, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, R, c, S, w, k, T, x, y, l, U, V, z int32
	var A, n, W, B, C, i, X, j int32
	var g, D, Y, o, E, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, p, F, G, ak, d, H, q, I, r, al, am, e, J, s, K float64
	var t, an, f, L, u, N, v, h float64
	O = m.G0
	b = O - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+160)) < 131073 {
		goto d
	}
	Fn1428(m, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	c = R + l1
	aj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn3808(m, b+128, b+80, 92576, 1544192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	w = base.I32_trunc_sat_f64_u(p)
	F = float64(1)
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	k = base.I32_wrap_i64(o)
	if k != 7 {
		goto f
	}
	if w == 0 {
		h = F
		goto b
	}
f:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	if E == 1 {
		d = G
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1524(m, b+2224, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	d = ak
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	if l != 1 {
		goto e
	}
	if base.F64_ne(r, base.F64_convert_i32_u(y&4194048)) != 0 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	if U != 7 {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		h = F
		goto b
	}
j:
	h = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto k
	}
	H = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto l
	}
	I = q
m:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
k:
	y = x
	goto i
l:
	I = base.F64_add(q, H)
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	if l == 1 {
		e = r
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn1524(m, b+2224, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	e = am
n:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	if n != 1 {
		goto q
	}
	if base.F64_eq(t, base.F64_convert_i32_u(A&62914560)) != 0 {
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	if n == 1 {
		f = t
		goto s
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn1524(m, b+2224, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	f = an
s:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	if C&536870912 == 0 {
		h = float64(0)
		goto b
	}
r:
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = o
	if o != 1 {
		goto v
	}
	j = base.B2i32(i == 1) & base.F64_eq(p, v)
c:
	h = base.F64_convert_i32_s(j)
	goto b
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto w
	}
	J = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	K = s
y:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
w:
	A = z
	goto p
x:
	K = base.F64_add(s, J)
	goto y
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		B = 0
		goto z
	}
	L = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto A
	}
	N = u
B:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
z:
	C = B
	goto u
A:
	N = base.F64_add(u, L)
	goto B
v:
	if k&-129 != 67 {
		goto C
	}
	if i&127 == 67 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+2224))
		*(*int64)(unsafe.Add(a, uint32(b))) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+2232))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
		X = Fn3789(m, b+16, b)
		a = m.M
		j = X
		goto c
	}
C:
	if k != i {
		j = 0
		goto c
	}
	j = base.B2i32(w == base.I32_trunc_sat_f64_u(v))
	goto c
}
func Fn277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, l, n, h, f, I, J, K, L, d, N, o, O int32
	var p, P, q, i, e, Q, r, R, S, s, T, U, V, t, W, u int32
	var X, j, Y, Z, aa int32
	var c, v, ab, ac, ad, w, k, ae, g, x, y, z, af, ag, ah, ai int64
	var aj, A, ak, al, B, am, an, C, D, ao, ap int64
	var E, aq, ar float64
	F = m.G0
	b = F - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+352)) < 131073 {
		goto c
	}
	Fn1428(m, b+352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	h = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(I) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = f + n
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = 37
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(f)>>4)))) = uint8(K)
	d = f
f:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N+d))) = 0
	o = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	p = O + d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+d)+4)) = 1
	q = 2
	Fn1512(m, b+336, q)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*float64)(unsafe.Add(a, uint32(b)+336))
	e = i + base.I32_trunc_sat_f64_u(E)
	Q = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4680845849570312192
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4680845299814498304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if r != 0 {
		goto g
	}
	R = Fn3776(m, 88928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn2021(m, b+240, b+160, 1053800, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	s = i + d
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = E
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto i
	}
	Fn3725(m, d)
	a = m.M
i:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto j
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto d
	}
j:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	x = 4680769983267995648
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	y = 4680852996395892736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1802(m, b+320, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	t = Fn3676(m, U, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + W
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 59
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(t)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn2487(m, b+288, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if j < 6 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto b
	}
	if j|128 == 195 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1766(m, b+272, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = 4664066752374636544
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn1711(m, l0, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
e:
	L = Fn3698(m, n, 37)
	a = m.M
	d = L
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto h
d:
	Fn3696(m, 42, 88960)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	goto k
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, s, t, u, v, w, e, x, y, z, A int32
	var c, f, B, C, D, E, F, G, g, H, I, J, K, L, N, h int64
	var O, P, i, Q, R, j, k, S, T, U, V, W, X, l, n, Y int64
	var Z, aa, ab int64
	var o, ac, ad, ae float64
	p = m.G0
	b = p - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+352)) < 131073 {
		goto d
	}
	Fn1428(m, b+352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d = base.I32_wrap_i64(f)
	if d != 33 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn1897(m, b+272, b+192)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	s = Fn3788(m, b+176, 26712, 6)
	a = m.M
	o = base.F64_convert_i32_s(s)
f:
	if base.F64_eq(o, float64(0)) != 0 {
		goto b
	}
	if f&4294967295 != 7 {
		goto g
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto b
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn3808(m, l0, b+160, 88760, 1098296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	if g != 7 {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto b
	}
h:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn3808(m, b+336, b+144, 88760, 1098728)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn271(m, b+256, b, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn3808(m, b+320, b+112, 88760, 1098800)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if e < 6 {
		goto c
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1766(m, b+304, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
i:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn1711(m, b+288, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn277(m, b+256, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
j:
	m.G0 = b + 2400
	return
a:
	return
e:
	o = base.F64_convert_i32_u(base.B2i32(2 < uint32(d&-5)) & base.B2i32(d&-129 != 67))
	goto f
b:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn2488(m, b+256, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto j
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	goto i
}
func Fn290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, i, l, h, j, I, c, n, J, o, k, K, L int32
	var N, O, P, Q, R, S, T, U, V, p, d, W, q, X, Y, Z int32
	var f, r, aa, s, e, t, u, v, w, ab, ac, ad, ae, af, ag, ah int64
	var ai, x, y, aj, ak, z, A, g, B, al, am, C, an, ao, ap int64
	var aq, ar, as, D, E, at, au, av float64
	F = m.G0
	b = F - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+368)) < 131073 {
		goto c
	}
	Fn1428(m, b+368)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	l = i + l1
	aq = *(*float64)(unsafe.Add(a, uint32(l)+3912))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3920)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	h = b + 304
	j = b + 200
	I = m.G0
	c = I - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if n == 6 {
		goto g
	}
	if n != 33 {
		goto h
	}
	J = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(j)))
	k = o + base.I32_trunc_sat_f64_u(ar)
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == J {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if L != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	Fn1892(m, h, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(w+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn3696(m, 42, 84456)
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
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(as))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+N)))
	if e == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn3677(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
e:
	Fn1512(m, b+336, 4)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn3808(m, b+320, b+168, 376, 1403504)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn1787(m, b+288, b+152, b+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn2514(m, b+288, b+120, b+104, b+88, 0, b+280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn1513(m, b+288, b+72, b+56, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	p = 3
	Fn1512(m, l0, p)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = i + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = at
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if q != 0 {
		goto l
	}
	X = Fn3776(m, 190176)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(X)
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn2021(m, b+288, b+24, 1073528, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	m.G0 = b + 2416
	return
k:
	if w == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	R = Fn3682(m, b+184)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto m
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, n, o, p, U, V, W, q, r, s, X, t int32
	var u, v, w, Y, x, y, z, A, B, Z, aa, ab, ac int32
	var C, D, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, E int64
	var c, F, h, G, d, H, i, I, e, J, j, K, g, f, L, k float64
	var N, O, l, P float64
	Q = m.G0
	b = Q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+224)) < 131073 {
		goto b
	}
	Fn1428(m, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if D == 1 {
		n = l4
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn1524(m, b+208, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = b + 208
c:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if p&4194048 == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn3808(m, b+192, b+128, 147208, 1391552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn3808(m, b+176, b+112, 140600, 1391624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if an == 1 {
		q = b + 208
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn1524(m, b+176, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = b + 176
g:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if aq == 1 {
		t = b + 192
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn1524(m, b+160, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = b + 160
j:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	w = v & s
	if D == 1 {
		x = l4
		goto m
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn1524(m, b+176, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = b + 176
m:
	g = base.F64_convert_i32_s(w)
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = w
		goto p
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto q
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), O)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto r
	}
	P = l
s:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
q:
	B = A
p:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(B | z)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1560(m, b+176, b+48, 147208, b+32, 1391696, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn285(m, b+176, l1, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2272
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto u
	}
	F = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto v
	}
	G = h
w:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
u:
	p = o
	goto e
v:
	G = base.F64_add(h, F)
	goto w
t:
	Fn3696(m, 42, 84208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto x
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto y
	}
	I = i
z:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
x:
	s = r
	goto i
y:
	I = base.F64_add(i, H)
	goto z
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto A
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto B
	}
	K = j
C:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
A:
	v = u
	goto l
B:
	K = base.F64_add(j, J)
	goto C
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto D
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto E
	}
	N = k
F:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
D:
	z = y
	goto o
E:
	N = base.F64_add(k, L)
	goto F
r:
	P = base.F64_add(l, O)
	goto s
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, d, c, t, f, g, e, K, u, v, w, x, h int32
	var y, i, z, L, N, A, j, k, O, B, l, C, P, Q, R int32
	var p, n, S, o, q, r, s, T, U float64
	var D, V, W, X, Y, E, Z, aa, ab, ac, ad, ae, af, ag, F, ah int64
	var ai, aj, G int64
	H = m.G0
	b = H - 2208
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+128)) < 131073 {
		goto e
	}
	Fn1428(m, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + t
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	n = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	D = base.I64_extend_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(g) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = p
	if e != 1 {
		goto h
	}
	if g&255 != 1 {
		goto c
	}
	if base.F64_ne(n, p) != 0 {
		goto c
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	A = d + N
	r = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(j) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = s
	if k != 1 {
		goto i
	}
	if j&255 != 1 {
		goto a
	}
	if base.F64_eq(r, s) != 0 {
		goto d
	}
a:
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = U
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn302(m, b+2192, P, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
k:
	m.G0 = b + 2208
	return
f:
	return
g:
	y = d + x
	q = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(i) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = q
	if h&255 != 1 {
		goto l
	}
	if i&255 != 1 {
		goto a
	}
	if base.F64_eq(o, q) != 0 {
		goto b
	}
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = d + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))))
	S = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	x = u
	h = w
	o = S
	E = base.I64_extend_i32_u(w) & 255
	goto g
h:
	if e&127 != 67 {
		goto m
	}
	if g&127 == 67 {
		goto n
	}
m:
	if e != g&255 {
		x = t
		h = e
		o = n
		E = D
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	goto b
n:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	K = Fn3789(m, b+96, b+80)
	a = m.M
	if K != 0 {
		goto b
	}
	goto c
l:
	if h&127 != 67 {
		goto o
	}
	if i&127 == 67 {
		goto p
	}
o:
	z = 255
	if h&z != i&z {
		goto a
	}
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(q) {
		goto b
	}
	goto a
p:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	L = Fn3789(m, b+64, b+48)
	a = m.M
	if L == 0 {
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = d + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = uint8(C)
	T = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = T
	if uint32(C) < 3 {
		goto a
	}
	Fn3725(m, B)
	a = m.M
	goto a
i:
	if k&127 != 67 {
		goto q
	}
	if j&127 == 67 {
		goto r
	}
q:
	if k != j&255 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s) {
		goto d
	}
	goto a
r:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	O = Fn3789(m, b+32, b+16)
	a = m.M
	if O == 0 {
		goto a
	}
	goto d
j:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto k
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, u, d, v, w, x, y, z, A, B, C, D, E int32
	var c, e, F, G, H, f, I, J, K, L, g, N, O, P, Q, R int64
	var S, h, i, T, U, V, W, X, Y, Z, aa, j, k, ab, ac, ad int64
	var ae, l int64
	var af, n, o, p, q float64
	r = m.G0
	a = r - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+368)) < 131073 {
		goto d
	}
	Fn1428(m, a+368)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	d = u + l1
	af = *(*float64)(unsafe.Add(b, uint32(d)+1272))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = af
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1280)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	H = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	Fn2472(m, a+336, a+224, a+208)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(f+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2416
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn3808(m, a+320, a+176, 162248, 1455056)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if 1 < uint64(g+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
f:
	X = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Y = *(*int64)(unsafe.Add(b, _consts[36]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Fn3808(m, a+304, a+64, 84800, 1455272)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	Fn3808(m, a+288, a+48, 84816, 1455344)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 4686189201203396608
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	ab = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	Fn2465(m, a+272, a+32, a+16, a)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	if f == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	w = Fn3682(m, a+192)
	b = m.M
	if w == 0 {
		goto b
	}
	goto e
c:
	P = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, _consts[36]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	Fn3808(m, a+304, a+144, 84800, 1455128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn3808(m, a+288, a+128, 84816, 1455200)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 4686184528278978560
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	T = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	Fn2465(m, a+272, a+112, a+96, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	if g == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	y = Fn3682(m, a+160)
	b = m.M
	if y == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, c, r, s, t, u, v, w int32
	var x, y, z int32
	var A, B, d, C, D, E, F, G, H, I, e, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, f, g, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h int64
	var ao, ap, aq float64
	i = m.G0
	b = i - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+384)) < 131073 {
		goto c
	}
	Fn1428(m, b+384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	Fn3808(m, b+368, b+304, 193528, 1419272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l4))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	Fn299(m, b+368, l1, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	Fn293(m, b+352, l1, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if p == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Fn1560(m, b+336, b+256, 146016, b+240, 1419344, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l6)))
	c = base.I32_trunc_sat_f64_u(ap)
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if e != 0 {
		goto f
	}
	if c != 0 {
		goto b
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn294(m, l5, l1, b+176, b+160, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if u != 7 {
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto h
	}
g:
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	g = 4685893707453431808
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn596(m, b+336, l1, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn300(m, b+336, l1, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn295(m, b+336, l1, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto i
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
j:
	m.G0 = b + 2432
	return
a:
	return
e:
	Fn3696(m, 42, 84208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn309(m, b+336, l1, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1560(m, b+336, b+208, 84320, b+192, 1419560, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
f:
	if e != 7 {
		goto b
	}
	if c == 0 {
		goto d
	}
	goto b
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto j
}
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, g, f, z, A, B, C, j, c, k, D, E, F int32
	var l, n, G, H, I, h, J, K, L, o, p, d, q, r, s, e int64
	var t, N, O, u, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, i, v, ab, ac, ad, ae float64
	w = m.G0
	b = w - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+384)) < 131073 {
		goto c
	}
	Fn1428(m, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = g + l1
	aa = *(*float64)(unsafe.Add(a, uint32(f)+1288))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aa
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn2472(m, l0, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	if 1 < uint64(h+-1) {
		goto e
	}
	v = float64(0)
	if base.F64_gt(i, v)|base.F64_lt(i, v) != 1 {
		goto b
	}
d:
	m.G0 = b + 2448
	return
a:
	return
b:
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(f)+1288))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ab
	o = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Fn1513(m, b+336, b+160, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	ac = *(*float64)(unsafe.Add(a, uint32(b)+336))
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn1513(m, b+336, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+336))
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	j = 2
	Fn1512(m, b+352, j)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = g + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if k != 0 {
		goto f
	}
	D = Fn3776(m, 197808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(D)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn2021(m, b+336, b+64, 1075832, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn2467(m, b+336, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto d
e:
	if h == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	A = Fn3682(m, b+176)
	a = m.M
	if A != 0 {
		goto d
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto g
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, e, s, t, u, c, v, w, x, y, z int32
	var A int32
	var d, B, C, D, E, F, G, H, f, g, I, J, K, L, N, O int64
	var h, P, Q, R, S, T, i, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, j, k, l, af, ag, ah, ai, aj int64
	var ak, al, am, an float64
	n = m.G0
	b = n - 4464
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+320)) < 131073 {
		goto b
	}
	Fn1428(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	Fn3808(m, b+2400, b+272, 95904, 1251008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if F != 1 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(ak, float64(9)) != 0 {
		e = b + 2384
		goto e
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	Fn3808(m, b+2416, b+256, 155784, 1251080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = b + 2416
e:
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	Fn3808(m, b+288, b+240, 92024, 1251152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn2465(m, l4, b+224, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	al = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = al
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn2467(m, b+2416, b+176, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	am = *(*float64)(unsafe.Add(a, uint32(c)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = am
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn2467(m, b+2416, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn85(m, b+2416, l1, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2416) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+2416)) < 131073 {
		goto c
	}
	Fn1428(m, b+2416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = j
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k
	an = *(*float64)(unsafe.Add(a, uint32(c)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = an
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2467(m, b+2368, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 4464
		return
	}
a:
	return
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r int32
	var s, d float64
	var e, t, u, f, g, h, v, w, i int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+80)) < 131073 {
		goto b
	}
	Fn1428(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+3832)) = s
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+3840)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
c:
	o = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3824)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+3816)) = 0
	Fn3725(m, l1)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn3808(m, b+64, b+32, 158640, 1377584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	switch base.I32_wrap_i64(f) {
	case 0:
		goto d
	default:
	case 7:
		goto e
	}
f:
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn1560(m, b+64, b+16, 158656, b, 1377656, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2128
	return
a:
	return
e:
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto g
	}
	goto f
d:
	Fn3696(m, 42, 84208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A, d, B, C int32
	var c, D, E, e, F, G, H, I, J, K, L, N, f, g, O, P int64
	var Q, R, S, T, U, V, W, h, i, j, X, Y, Z, aa, k, l int64
	var ab, ac, n int64
	var o, p, ad float64
	q = m.G0
	a = q - 4432
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+288)) < 131073 {
		goto c
	}
	Fn1428(m, a+288)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	Fn427(m, a+2384, a, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(e+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
h:
	m.G0 = a + 4432
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, _consts[36]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	Fn3808(m, a+272, a+176, 84800, 1176056)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn3808(m, a+256, a+160, 84816, 1176128)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn426(m, a+240, a+144)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = 4684389850424541184
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn3635(m, a+2384, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ad = *(*float64)(unsafe.Add(b, uint32(l2)))
	if 33030144 <= uint32(a+2384) {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+2384)) < 131073 {
		goto f
	}
	Fn1428(m, a+2384)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = h
	d = base.I32_wrap_i64(W)
	if d < 6 {
		goto b
	}
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = j
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Fn1766(m, a+2368, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	Fn1711(m, l0, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
g:
	if e == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = G
	u = Fn3682(m, a+192)
	b = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aa
	goto i
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A, d, B, C int32
	var c, D, E, e, F, G, H, I, J, K, L, N, f, g, O, P int64
	var Q, R, S, T, U, V, W, h, i, j, X, Y, Z, aa, k, l int64
	var ab, ac, n int64
	var o, p, ad float64
	q = m.G0
	a = q - 4432
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+288)) < 131073 {
		goto c
	}
	Fn1428(m, a+288)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	Fn427(m, a+2384, a, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(e+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
h:
	m.G0 = a + 4432
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, _consts[36]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	Fn3808(m, a+272, a+176, 84800, 1178000)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn3808(m, a+256, a+160, 84816, 1178072)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn426(m, a+240, a+144)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = 4684423110651281408
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn3635(m, a+2384, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ad = *(*float64)(unsafe.Add(b, uint32(l2)))
	if 33030144 <= uint32(a+2384) {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+2384)) < 131073 {
		goto f
	}
	Fn1428(m, a+2384)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = h
	d = base.I32_wrap_i64(W)
	if d < 6 {
		goto b
	}
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = j
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Fn1766(m, a+2368, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	Fn1711(m, l0, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
g:
	if e == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = G
	u = Fn3682(m, a+192)
	b = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aa
	goto i
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, e, f, A, B, C, D, E int32
	var d, F, G, g, h, H, I, J, K, i, j, L, N, k, l, O int64
	var P, Q, R, S, n, o, T, U, V, W, p, q, X, Y, Z, aa int64
	var ab, ac, r int64
	var ad, s, t, ae float64
	u = m.G0
	b = u - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+368)) < 131073 {
		goto f
	}
	Fn1428(m, b+368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn3808(m, b+352, b+192, 101232, 1190960)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c < 6 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto c
	}
	if c|128 == 195 {
		goto c
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	Fn1766(m, b+336, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn1711(m, b+272, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if l != 1 {
		goto h
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(s, t) != 0 {
		goto b
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2416
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	goto g
i:
	Fn3696(m, 42, 84208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if c < 6 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto e
	}
	if c|128 == 195 {
		goto e
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn1766(m, b+320, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1711(m, b+304, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1560(m, b+208, b+16, 101232, b, 1191032, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
h:
	e = base.I32_wrap_i64(k)
	f = base.I32_wrap_i64(l)
	if f&-129 != 67 {
		goto k
	}
	if e&-129 == 67 {
		goto l
	}
k:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto b
	}
	goto d
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	A = Fn3789(m, b+112, b+96)
	a = m.M
	if A != 0 {
		goto d
	}
	goto b
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	goto j
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, e, z, A, B, f, g, C, D, E, F int32
	var h, i, G, H int32
	var c, j, I, J, K, L, N, k, l, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, n, o, aa, ab, ac, ad, ae, af, ag, d, ah int64
	var ai, aj, ak, p, q, r, s, al, t float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+256)) < 131073 {
		goto e
	}
	Fn1428(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if x != 7 {
		goto g
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	e = y + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	aj = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aj
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Fn2472(m, b+208, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if A != 2 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ak) == 1 {
		goto h
	}
f:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn3808(m, b+240, b+128, 149840, 1554776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*float64)(unsafe.Add(a, uint32(b)+240))
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if l != 1 {
		goto i
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(q, p) != 0 {
		goto b
	}
c:
	d = 7
	t = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(l2))) = t
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
k:
	m.G0 = b + 2304
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
b:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn459(m, b+192, l1, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l3))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn3808(m, b+224, b+64, 149840, 1554848)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn459(m, b+176, l1, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+176))
	o = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if o != 1 {
		goto l
	}
	if n != 1 {
		goto d
	}
	if base.F64_eq(s, r) != 0 {
		goto c
	}
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn3808(m, b+192, b, 149840, 1554920)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	al = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = ag
	t = al
	goto j
i:
	f = base.I32_wrap_i64(k)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto m
	}
	if f&-129 == 67 {
		goto n
	}
m:
	if g != f {
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	goto b
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	C = Fn3789(m, b+112, b+96)
	a = m.M
	if C != 0 {
		goto c
	}
	goto b
l:
	h = base.I32_wrap_i64(n)
	i = base.I32_wrap_i64(o)
	if i&-129 != 67 {
		goto o
	}
	if h&-129 == 67 {
		goto p
	}
o:
	if i != h {
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(r) {
		goto c
	}
	goto d
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	G = Fn3789(m, b+32, b+16)
	a = m.M
	if G != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, l, n, i, e, K, L, N, O, c, P, o, Q int32
	var p, R, S, q, r, s, j, f, T, U, V, W, d, X, t, g int32
	var u, v, w, Y, Z, aa, x, ab, y, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al int32
	var z, k, am, an, ao, ap, aq, A, ar, as, B, at, au, av, aw, h int64
	var ax, ay, C, D, az, aA, aB, aC, aD, aE, E, F, aF, aG, aH, aI int64
	var aJ, aK int64
	var G, aL float64
	H = m.G0
	b = H - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+352)) < 131073 {
		goto b
	}
	Fn1428(m, b+352)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	l = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	i = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(K) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = e + n
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	c = e
e:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+c))) = 0
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Q + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+c)+4)) = 1
	S = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	j = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(T) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + s
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = 72
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(V)
	d = f
g:
	X = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = t + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	u = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	base.MemoryFill(m, t+u, int32(0), int32(32))
	v = q + d
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = q + c
	G = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = G
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = G
	Fn3725(m, c)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto h
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto c
	}
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	x = Fn3676(m, Z, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + ab
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 185
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn2492(m, b+288, b+208, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad == 0 {
		goto i
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	B = 4684091333017600000
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	Fn1778(m, l0, b+176, b+160, 1828598466)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn2476(m, b+320, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ah != 72 {
		goto k
	}
	C = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1661(m, b+288, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
l:
	m.G0 = b + 2400
	return
a:
	return
d:
	O = Fn3698(m, n, 37)
	a = m.M
	c = O
	goto e
f:
	W = Fn3698(m, s, 72)
	a = m.M
	d = W
	goto g
c:
	Fn3696(m, 42, 88960)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn1933(m, b+320, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn3808(m, b+304, b+80, 48952, 1672640)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn2465(m, b+288, b+64, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto l
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, c, D, E, F, h, G, i, H, I, J, K int32
	var d, j, k, L, N, O, P, e, l, Q, g, R, S, T, U, n int64
	var o, V, W, X, Y, p, q, r, Z, aa, ab, ac, s, t int64
	var u, ad, v, ae, af, w, f, x, ag, y, ah, ai float64
	z = m.G0
	b = z - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+224)) < 131073 {
		goto c
	}
	Fn1428(m, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	c = C + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = u
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k
	if j != k {
		goto g
	}
	if base.F64_ge(u, float64(0)) != 0 {
		goto d
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2304
	return
a:
	return
d:
	ad = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ad
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn2476(m, b+208, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(h) & 255
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 1 {
		i = b + 208
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn1524(m, b+2272, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = b + 2272
h:
	ae = *(*float64)(unsafe.Add(a, uint32(i)))
	if h&255 == 1 {
		w = v
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1524(m, b+160, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+160))
	w = af
i:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = -4616189618054758400
	f = base.F64_sub(ae, w)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = n
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = x
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if n != o {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = base.F64_add(f, x)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = y
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	if q != r {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = base.F64_add(f, y)
f:
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = ai
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto b
	}
	Fn3725(m, l1)
	a = m.M
	goto b
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	D = Fn3802(m, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto b
	}
	goto d
j:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1594(m, b+2272, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = ag
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn3725(m, l1)
	a = m.M
	goto e
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1594(m, b+2272, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = ah
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn3725(m, l1)
	a = m.M
	goto f
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, d, z, A, B, C, D, E, F, G int32
	var e, f, H, I, J, g, K, L, h, N, O, P, Q, R, i, S int64
	var T, U, V, j, k, l, W, X, n, o, Y, Z, p, q, aa, ab int64
	var ac, ad int64
	var ae, r, s, af, t, u, c float64
	v = m.G0
	b = v - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+336)) < 131073 {
		goto f
	}
	Fn1428(m, b+336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	d = y + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ae = *(*float64)(unsafe.Add(a, uint32(d)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ae
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn2472(m, b+304, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(g+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
g:
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(i+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+304))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 2384
	return
a:
	return
b:
	af = *(*float64)(unsafe.Add(a, uint32(d)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = af
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1280)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Fn2472(m, b+256, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	goto g
h:
	if g == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	A = Fn3682(m, b+160)
	a = m.M
	if A != 0 {
		goto g
	}
	goto b
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn3808(m, b+256, b+96, 87488, 1189808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	if j != 1 {
		goto k
	}
	if base.F64_ne(c, float64(5))&base.F64_ne(c, float64(6))&base.F64_ne(c, float64(13))&base.F64_ne(c, float64(31)) == 0 {
		goto e
	}
k:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	l = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	E = Fn3806(m, b+80, b+64)
	a = m.M
	if E != 0 {
		goto e
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	o = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	F = Fn3806(m, b+48, b+32)
	a = m.M
	if F != 0 {
		goto e
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	G = Fn3806(m, b+16, b)
	a = m.M
	if G == 0 {
		goto d
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto j
i:
	if i == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	C = Fn3682(m, b+112)
	a = m.M
	if C == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, i, c, x, k, y, z, A, B, C, l, n, o int32
	var j, e, D, E, F, d, f, p, G, H int32
	var g, q, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, r, ac, ad, ae, af, s, h, ag, ah, ai, aj int64
	var ak int64
	var al, t, am, an float64
	u = m.G0
	b = u - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+368)) < 131073 {
		goto b
	}
	Fn1428(m, b+368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	al = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	Fn3808(m, b+336, b+240, 86928, 1477808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k == 72 {
		goto d
	}
	if k != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto f
	}
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn3808(m, b+304, b+48, 84400, 1694096)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn2465(m, b+352, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
g:
	m.G0 = b + 2416
	return
a:
	return
f:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = an
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn2470(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
d:
	A = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(t))+12))
	if A == 0 {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn3808(m, b+320, b+224, 84400, 1477880)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	Fn2465(m, b+288, b+208, b+192, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	j = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(D) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = e + o
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(e)>>4)))) = uint8(n)
	d = e
j:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn3770(m, d, p, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn1775(m, b+288, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	F = Fn3698(m, o, n)
	a = m.M
	d = F
	goto j
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, i, F, j, k int32
	var l, c, G, H, n, I, J, K, L int32
	var d, N, O, g, P, Q, R, S, T, U, e, V, W, X, Y, o int64
	var p, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, q int64
	var f, r, h, s, t, ak float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto d
	}
	Fn1428(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn3808(m, b+2288, b+160, 203664, 1460744)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = f
	if 1 < uint64(g+-1) {
		goto g
	}
	r = float64(0)
	if base.F64_gt(f, r)|base.F64_lt(f, r) == 1 {
		goto e
	}
	h = f
	e = g
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	if 1 < uint64(e+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto f
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
j:
	m.G0 = b + 2304
	return
a:
	return
e:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn3808(m, b+224, b+128, 145120, 1460816)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	A = Fn3788(m, b+112, 203680, 16)
	a = m.M
	h = base.F64_convert_i32_s(A)
	e = 2
	goto b
g:
	if g == 0 {
		h = f
		e = 0
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	y = Fn3682(m, b+144)
	a = m.M
	if y == 0 {
		h = f
		e = g
		goto b
	}
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn3808(m, b+208, b+80, 121912, 1460888)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	i = Fn3676(m, D, 6)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1098
	k = 3
	Fn1512(m, b+192, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = l + base.I32_trunc_sat_f64_u(ak)
	G = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	H = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(H)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(i)
	o = 4686239228982460416
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if n != 0 {
		goto k
	}
	I = Fn3776(m, 203752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(I)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn2021(m, b+2288, b+64, 1078352, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn2465(m, b+2288, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	if e == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	B = Fn3682(m, b+96)
	a = m.M
	if B == 0 {
		goto c
	}
	goto f
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto l
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, j, F, G, H int32
	var k, I int32
	var d, J, h, K, L, N, O, P, e, Q, R, S, T, U, V, W int64
	var f, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag, ah, ai int64
	var n, o, p, aj, c, q, ak, g, al, r, s, t, i float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto c
	}
	Fn1428(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(h+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = aj
i:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = c
	if 1 < uint64(e+-1) {
		goto j
	}
	q = float64(0)
	if base.F64_gt(c, q)|base.F64_lt(c, q) == 1 {
		goto f
	}
	f = e
	g = c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	C = Fn3788(m, b+80, 46760, 5)
	a = m.M
	if C == 0 {
		goto k
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	j = E + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2480)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	al = *(*float64)(unsafe.Add(a, uint32(j)+2472))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = al
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn3808(m, b+192, b+64, 87728, 1198088)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn2472(m, b+176, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(l+-1) {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+176))
	s = float64(0)
	i = base.F64_convert_i32_s(base.F64_gt(r, s) | base.F64_lt(r, s))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2304
	return
a:
	return
d:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn3808(m, b+2288, b+144, 155192, 1197944)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	c = p
	goto i
h:
	if h == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	x = Fn3682(m, b+160)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
f:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn3808(m, b+208, b+112, 155192, 1198016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn2481(m, b+2288, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	f = W
	g = ak
	goto b
j:
	if e == 0 {
		f = 0
		g = c
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	z = Fn3682(m, b+128)
	a = m.M
	if z == 0 {
		f = e
		g = c
		goto b
	}
	goto f
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	I = Fn3788(m, b, 149792, 8)
	a = m.M
	if I != 0 {
		goto m
	}
	t = float64(0)
n:
	i = t
	goto g
l:
	if l == 0 {
		k = D
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	H = Fn3682(m, b+16)
	a = m.M
	k = H
o:
	i = base.F64_convert_i32_s(k)
	goto g
m:
	t = float64(1)
	goto n
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, g, h, y, z, A, B, c, e, C, D, E int32
	var F, G, H int32
	var d, I, J, i, j, K, L, N, O, k, l, P, Q, R, S, n int64
	var T, o, U, p, V, W, X, Y, Z, aa, ab, q int64
	var r, s, f, t, ac, ad, ae float64
	u = m.G0
	b = u - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+304)) < 131073 {
		goto e
	}
	Fn1428(m, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn3808(m, b+288, b+176, 157600, 1228832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if j != 1 {
		goto f
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(s, r) != 0 {
		goto d
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2368
	return
a:
	return
g:
	Fn3696(m, 42, 84208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn1560(m, b+2352, b+128, 157600, b+112, 1228904, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	c = B + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto h
	}
	t = float64(0)
	if base.F64_gt(f, t)|base.F64_lt(f, t) != 1 {
		goto c
	}
	goto b
f:
	g = base.I32_wrap_i64(i)
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto i
	}
	if g&-129 == 67 {
		goto j
	}
i:
	if h != g {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(r) {
		goto d
	}
	goto b
j:
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	y = Fn3789(m, b+160, b+144)
	a = m.M
	if y == 0 {
		goto b
	}
	goto d
c:
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = 4607182418800017408
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ac
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn3808(m, b+256, b+80, 85080, 1228976)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ad
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn3808(m, b+224, b+64, 84640, 1229048)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn2470(m, b+2352, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	if e&255 == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	C = Fn3682(m, b+96)
	a = m.M
	if C != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, A, B, C, d, e, f int32
	var c, h, D, E, i, F, G, H, I, j, k, J, K, L, N, O int64
	var P, Q, R, l, n, S, T, U, V, W, X, o, p, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, q, r, an float64
	s = m.G0
	b = s - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+416)) < 131073 {
		goto b
	}
	Fn1428(m, b+416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = v + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	am = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = am
	if h != 6 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	Fn1928(m, b+320, b+176)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(i+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
d:
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1948(m, b+368, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(an) != 0) != 0 {
		f = d
		goto k
	}
e:
	f = b
k:
	ai = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 2464
	return
a:
	return
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn3808(m, b+336, b+256, 26592, 1670984)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn2470(m, b+384, b+240, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn3808(m, b+352, b+144, 26592, 1109096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn2470(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	w = Fn3682(m, b+160)
	a = m.M
	if w == 0 {
		goto d
	}
	goto c
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto l
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, d, D int32
	var E, e, F, f, G, H int32
	var c, g, I, J, K, L, N, h, O, P, Q, R, S, T, U, i int64
	var V, j, k, W, X, Y, Z, l, aa, ab, ac, ad, ae, af, ag, ah int64
	var n, ai, o, aj, ak, p int64
	var al, am, an, ao, ap, aq float64
	q = m.G0
	b = q - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+256)) < 131073 {
		goto d
	}
	Fn1428(m, b+256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if I != g {
		goto h
	}
	al = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(al, float64(0)) == 0 {
		goto e
	}
b:
	T = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn3808(m, b+2304, b+64, 84800, 1090880)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = an
	i = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn3808(m, b+224, b+48, 84816, 1090952)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 4680566023861043200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn2465(m, b+2304, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
j:
	m.G0 = b + 2320
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 0
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aa != l {
		goto k
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(ao, float64(0)) != 0 {
		goto g
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	f = F + l1
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(f)+248)) = 4617315517961601024
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4638496509959077888
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if O != h {
		goto m
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(am, float64(125)) != 0 {
		goto b
	}
	goto f
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	t = Fn3802(m, b+192, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 1 {
		goto b
	}
	goto e
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	v = Fn3802(m, b+160, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto f
	}
	goto b
g:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if af == 1 {
		d = l4
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn1524(m, b+2304, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = b + 2304
n:
	ap = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_div(float64(1000), ap)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn1672(m, b+240, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	e = E + l1
	o = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(e)+256)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(e)+248)) = aq
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	A = Fn3802(m, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto l
	}
	goto g
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto j
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, j, d, k, z, e, A, B, C, D int32
	var E, F, f, g, h int32
	var c, G, H, l, I, J, K, L, N, O, P, Q, n, o, R, S int64
	var T, U, p, q, r, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj int64
	var i, s, ak, al float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+320)) < 131073 {
		goto b
	}
	Fn1428(m, b+320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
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
	Fn840(m, b+304, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	Fn3808(m, b+288, b+208, 87336, 1119608)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = y + l1
	i = *(*float64)(unsafe.Add(a, uint32(j)+248))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = i
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if l != 1 {
		goto f
	}
	e = base.B2i32(d != 1) | base.F64_ne(s, i)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	if e != 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn3808(m, b+256, b+160, 84800, 1119680)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn3808(m, b+240, b+144, 84816, 1119752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	o = 4681218034256314368
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn2465(m, b+2368, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn3808(m, b+2368, b+80, 94304, 1119824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ak
	r = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn2465(m, b+2368, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	al = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		h = f
		goto h
	}
e:
	h = b
h:
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
i:
	m.G0 = b + 2384
	return
a:
	return
f:
	k = base.I32_wrap_i64(l)
	if k&-129 != 67 {
		goto j
	}
	if d&127 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+2368))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+2376))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
		z = Fn3789(m, b+192, b+176)
		a = m.M
		e = base.B2i32(z == 0)
		goto c
	}
j:
	if k != d {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(i))
	goto c
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto i
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, h, t, u, n, i, W, X, Y, Z, c, aa int32
	var j, v, w, ab, x, ac, y, o, ad, ae, z, af, f, A, B, p int32
	var k, ag, ah, ai, aj, g, ak, C, l, D, E, al, q, F, am, G int32
	var H, e, I, an, ao, ap, J, aq, K, ar, L, as, N, at, au, av int32
	var aw int32
	var d, O, P, Q, R, ax, ay, az, aA, r, s, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU float64
	S = m.G0
	b = S - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	V = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	n = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(W) <= uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = i + u
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = 37
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(Y)
	c = i
f:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aa+c))) = V
	j = c + 32
	v = 0
g:
	w = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ab + j
	*(*uint8)(unsafe.Add(a, uint32(x+-16))) = uint8(w)
	O = 0
	*(*int64)(unsafe.Add(a, uint32(x+-24))) = O
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ac + j
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(y+-8))) = O
	o = v + 2
	if 2 != o {
		j = j + 32
		v = o
		goto g
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ae + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ad)
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af+c)+4)) = 3
	f = h + c
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aR
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto h
	}
	Fn3725(m, c)
	a = m.M
h:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	p = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(ag) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = k + B
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = 72
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(k)>>4)))) = uint8(ai)
	g = k
j:
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	l = C + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	D = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, C+D, int32(0), int32(32))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h+g))) = E
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(g)
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(al)
	Fn3725(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	F = Fn3676(m, E, 6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + am
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G))) = q + 492
	H = 4
	Fn1512(m, b+224, H)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = h + base.I32_trunc_sat_f64_u(aS)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 101124035
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4680905772954025984
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Q
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(F)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	if I != 0 {
		goto k
	}
	an = Fn3776(m, 229168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(an)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn2021(m, b+160, b+144, 1086776, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	r = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(r)
	aT = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aT
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto m
	}
	Fn3725(m, c)
	a = m.M
m:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto c
	}
	if s != 7 {
		goto n
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto c
	}
n:
	ap = 0
	J = Fn3676(m, ap, 6)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	K = J + aq
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = q + 493
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(J)
	ar = 0
	L = Fn3676(m, ar, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	N = L + as
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N))) = q + 494
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(L)
	if base.I32_wrap_i64(s) != 32 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn1900(m, b+160, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	m.G0 = b + 2288
	return
a:
	return
e:
	Z = Fn3698(m, u, 37)
	a = m.M
	c = Z
	goto f
i:
	aj = Fn3698(m, B, 72)
	a = m.M
	g = aj
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
	goto l
c:
	Fn3696(m, 42, 88960)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn3808(m, b+192, b+112, 47120, 1699352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn2470(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, d, e, f, z, A, B, C, D, E, F int32
	var G, g, h, i int32
	var c, k, l, H, I, J, K, L, N, O, P, j, Q, R, S, T int64
	var U, n, V, W, X, Y, Z, aa, o, ab, p, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, q, r, ar, as, at, s, t, au float64
	u = m.G0
	b = u - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+224)) < 131073 {
		goto e
	}
	Fn1428(m, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto l
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	d = b + 144
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto f
	}
	if e&2147483519 == 67 {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0) != 0 {
		f = d
		goto m
	}
f:
	f = b + 128
m:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
d:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 7 {
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
n:
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	if 1 < uint64(j+-1) {
		goto o
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto h
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto p
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto k
	}
	if h&2147483519 == 67 {
		goto k
	}
	au = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(au) != 0) != 0 {
		i = g
		goto s
	}
k:
	i = b
s:
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn3808(m, b+192, b+112, 5712, 1437200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	goto n
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn3808(m, b+160, b+80, 87488, 1436984)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	if n != 1 {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(ar, float64(5)) != 0 {
		goto b
	}
t:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn3808(m, b+208, b+64, 87488, 1437056)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if Y != 1 {
		goto u
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(as, float64(27)) != 0 {
		goto b
	}
u:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn3808(m, b+160, b+48, 87488, 1437128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	if o != 1 {
		goto c
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(at, float64(3)) != 0 {
		goto c
	}
	goto b
o:
	if j == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	B = Fn3682(m, b+96)
	a = m.M
	if B == 0 {
		goto b
	}
	goto h
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	goto q
p:
	if p == 0 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	F = Fn3682(m, b+32)
	a = m.M
	if F == 0 {
		goto j
	}
	goto i
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, l, n, e, f, A, g, B, h int32
	var C int32
	var d, o, D, p, E, F, G, H, I, J, K, q, r, L, N, O int64
	var P, Q, R, S, T, s, U, V, t int64
	var W, X, Y, Z, aa, ab, i, j, ac, k float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto c
	}
	Fn1428(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = x + l1
	W = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	Fn2476(m, b+2304, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = X
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn3725(m, l1)
	a = m.M
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	if z != 7 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto d
	}
	l = 9568
	n = 9560
f:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aa
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	ab = *(*float64)(unsafe.Add(a, uint32(c+n)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = base.I64_extend_i32_u(e) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = i
	if f != 1 {
		goto g
	}
	g = base.B2i32(e&255 == 1) & base.F64_eq(j, i)
b:
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(g)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1100(m, b+2304, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = k
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(s)
	h = base.I32_wrap_i64(s)
	if 2 < uint32(h) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = k
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
k:
	m.G0 = b + 2320
	return
a:
	return
d:
	l = 7808
	n = 7800
	goto f
g:
	if f&127 != 67 {
		goto l
	}
	if e&127 == 67 {
		H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+2288))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+2304))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+2312))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
		A = Fn3789(m, b+96, b+80)
		a = m.M
		g = A
		goto b
	}
l:
	if f != e&255 {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(i))
	goto b
h:
	Fn3725(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = k
	Fn3725(m, l1)
	a = m.M
	goto i
j:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto k
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, J, b, o, h, p, K, L, e, N, O, P, Q, q, r, R int32
	var S, s, i, j, d, t, T, U, u, V, v, W, w, x, c, y int32
	var X, Y, Z, aa, ab, ac, z, ad, ae, af, ag, ah, A, B, k, C int32
	var D, ai, l, aj, ak, al int32
	var E, am, an, ao, ap, f, aq, ar, as, at, au, av, g, F, aw, ax int64
	var ay, G, H, az, aA, aB, aC, aD, I int64
	var aE float64
	_, _, _, _, _ = Q, S, T, Y, aa
	n = 0
	J = m.G0
	b = J - 2368
	m.G0 = b
	o = -1
	h = n
	p = n
f:
	if o == 1 {
		c = h
		y = p
		goto b
	}
	if 33030144 <= uint32(b+304) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+304)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = h
	Fn1428(m, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	e = l4 + 8
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = e
	Fn3696(m, 42, 84208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
k:
	m.G0 = b + 2368
	return
a:
	ah = int32(m.ExcTag)
	aB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
b:
	if y != 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = c
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn2465(m, b+240, b+72, b+56, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Z + -1
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = c
	Fn3696(m, 42, 84208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = e
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn1560(m, b+288, b+152, 134536, b+136, 1207520, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	r = q + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = r
	R = *(*int32)(unsafe.Add(a, _consts[75]))
	if q < R {
		v = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = e
	S = 0
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	if s <= i {
		t = i
		goto q
	}
	j = i
r:
	if j != 0 {
		goto s
	}
	d = 8
t:
	if d < s {
		j = d
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	t = d
q:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	u = Fn1424(m, U, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = u
	if u != 0 {
		goto u
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	w = W + v*164 + -164
	x = b + 172
	if x == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	c = e
	y = 0
	goto b
u:
	V = *(*int32)(unsafe.Add(a, _consts[74]))
	v = V
	goto d
s:
	d = j << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ab + -1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ac + l1
	aE = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aE
	F = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	ax = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn2465(m, b+208, b+120, b+104, b+88)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2364)) = c
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn1560(m, b+192, b+24, 134536, b+8, 1207592, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto i
l:
	A = int32(aB)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 172
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D == 0 {
		goto e
	}
	if C == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == C {
		goto w
	}
	l = 0
x:
	if l != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+2364))
		o = l
		h = aj
		p = B
		goto f
	}
	Fn21(m, k, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = D
	goto x
j:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto k
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, E, c, e, q, F, f, G, g, r, H, h int32
	var I, J, i, s, K, j int32
	var d, L, N, t, O, P, Q, R, S, T, u, U, V, W, X, Y int64
	var Z, aa, ab, v, ac, ad, ae, af int64
	var k, w, l, x, n, y, o, z, p float64
	A = m.G0
	b = A - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+224)) < 131073 {
		goto d
	}
	Fn1428(m, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn3808(m, b+208, b+144, 100296, 1562984)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	c = E + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = k
	w = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if t != 1 {
		goto g
	}
	f = base.B2i32(e == 1) & base.F64_eq(w, k)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = base.F64_convert_i32_s(f)
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	x = float64(0)
	if base.F64_gt(l, x)|base.F64_lt(l, x) != 0 {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn3808(m, b+192, b+96, 100296, 1563056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = n
	y = *(*float64)(unsafe.Add(a, uint32(b)+192))
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if u != 1 {
		goto i
	}
	h = base.B2i32(g == 1) & base.F64_eq(y, n)
e:
	if h != 0 {
		goto j
	}
	p = base.F64_convert_i32_u(h)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
h:
	m.G0 = b + 2288
	return
a:
	return
g:
	q = base.I32_wrap_i64(t)
	if q&-129 != 67 {
		goto k
	}
	if e&127 == 67 {
		O = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(b)+2272))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+2280))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
		F = Fn3789(m, b+128, b+112)
		a = m.M
		f = F
		goto b
	}
k:
	if q != e {
		f = 0
		goto b
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(k))
	goto b
i:
	r = base.I32_wrap_i64(u)
	if r&-129 != 67 {
		goto l
	}
	if g&127 == 67 {
		U = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
		V = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+2272))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+2280))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
		H = Fn3789(m, b+80, b+64)
		a = m.M
		h = H
		goto e
	}
l:
	if r != g {
		p = float64(0)
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(n))
	goto e
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn3808(m, b+176, b+48, 155784, 1563128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn3808(m, b+160, b+32, 174456, 1563200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = o
	z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if v != 1 {
		goto m
	}
	j = base.B2i32(i != 1) | base.F64_ne(z, o)
c:
	p = base.F64_convert_i32_u(j)
	goto f
m:
	s = base.I32_wrap_i64(v)
	if s&-129 != 67 {
		goto n
	}
	if i&127 == 67 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+2272))
		*(*int64)(unsafe.Add(a, uint32(b))) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+2280))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
		K = Fn3789(m, b+16, b)
		a = m.M
		j = base.B2i32(K == 0)
		goto c
	}
n:
	if s != i {
		j = 1
		goto c
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(o))
	goto c
}
func Fn1160(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, d, G, H, I, J, K, L, N, e int64
	var f, O, P, Q, R, S, T, g, U, V, W, X, Y, Z, h, aa int64
	var ab, ac, ad, i int64
	var j, k, ae float64
	l = m.G0
	a = l - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+336)) < 131073 {
		goto c
	}
	Fn1428(m, a+336)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	Fn3808(m, a+320, a+192, 175328, 1317680)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = D
	Fn3808(m, a+304, a+176, 140384, 1317752)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = F
	Fn3808(m, a+288, a+160, 140400, 1317824)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	if 1 < uint64(d+-1) {
		goto e
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+288))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
b:
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	Fn3808(m, a+208, a+48, 175208, 1318040)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	U = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = U
	if base.I32_wrap_i64(g) != 1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
g:
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 1
	ae = *(*float64)(unsafe.Add(b, uint32(a)+208))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_add(ae, float64(1))
	Z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Z
	h = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	if base.I32_wrap_i64(h) != 0 {
		goto h
	}
	Fn3696(m, 42, 84208)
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
d:
	J = *(*int64)(unsafe.Add(b, _consts[35]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	K = *(*int64)(unsafe.Add(b, _consts[36]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	Fn3808(m, a+256, a+128, 84800, 1317896)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	Fn3808(m, a+240, a+112, 86744, 1317968)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	f = 4685266436069785600
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn2465(m, a+208, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	if d == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	s = Fn3682(m, a+144)
	b = m.M
	if s == 0 {
		goto b
	}
	goto d
f:
	X = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Fn1515(m, a+208, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	Fn1560(m, a+272, a+16, 175208, a, 1318112, 1)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 2384
	return
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var I, J, g, K, h, L, N, O, P, Q, R, S, i, j, k, l int64
	var T, U, V, W, n, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak int64
	var al, am float64
	p = m.G0
	b = p - 4432
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	d = 2
	Fn1512(m, b+240, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = e + base.I32_trunc_sat_f64_u(al)
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686336535761518592
	am = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = am
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(K)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	if f != 0 {
		goto d
	}
	t = Fn3776(m, 217624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(t)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	Fn2021(m, b+2384, b+192, 1084328, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn3808(m, b+224, b+160, 122232, 1590848)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = S
	if 33030144 <= uint32(b+2384) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2384)) < 131073 {
		goto c
	}
	Fn1428(m, b+2384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k
	l = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn1153(m, b+2304, l1, b+144, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if z == 0 {
		goto f
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn1560(m, b+2336, b+80, 147208, b+64, 1589624, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1560(m, l0, b+48, 5712, b+32, 1590920, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1560(m, b+2384, b+16, 145080, b, 1590992, 1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+2384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ak
		m.G0 = b + 4432
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto e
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
g:
	Fn3696(m, 42, 84208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, J, f, k, l, K, n, o, L, p, q int32
	var N, r, s, O, P int32
	var Q, R, S, T, t, U, V, W, X, Y, Z, aa, ab, ac, ad, g int64
	var ae, af, ag, ah, ai, aj, ak, al, u int64
	var v, w, x, am, an, c, y, h, z, ao, d, A, i, B, ap, e float64
	var C, j, D, aq float64
	E = m.G0
	b = E - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+336)) < 131073 {
		goto b
	}
	Fn1428(m, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4607182418800017408
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn3808(m, b+304, b+160, 92576, 1316096)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn3808(m, b+288, b+144, 122232, 1316168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	f = J + l1
	w = *(*float64)(unsafe.Add(a, uint32(f)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	x = *(*float64)(unsafe.Add(a, uint32(f)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = x
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3344)))
	t = 255
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(k) & t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(l) & t
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if U != 1 {
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = am
d:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if k&255 == 1 {
		d = w
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn1524(m, b+208, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = ao
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if l&255 == 1 {
		e = x
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn1524(m, b+192, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = ap
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	if (s|q)&o != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
m:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	aq = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn3808(m, b+272, b+80, 92576, 1330064)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn3635(m, b+224, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn1524(m, b+224, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = an
	goto d
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto n
	}
	y = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), y)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	z = h
p:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
n:
	o = n
	goto f
o:
	z = base.F64_add(h, y)
	goto p
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto q
	}
	A = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), A)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	B = i
s:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
q:
	q = p
	goto i
r:
	B = base.F64_add(i, A)
	goto s
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto t
	}
	C = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), C)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto u
	}
	D = j
v:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
t:
	s = r
	goto l
u:
	D = base.F64_add(j, C)
	goto v
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1428(m, b+256)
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
	Fn1540(m, b+240, b+32)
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
	Fn1539(m, b+2304, b+16, b)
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
	Fn1442(m, b+2304, b+192, b+176)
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
	ad = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1760(m, b+2304, b+80, b+64)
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
	Fn1428(m, b+2304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, _consts[92])) = af
	*(*int64)(unsafe.Add(a, _consts[93])) = 6
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2304) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+2304)) < 131073 {
		goto g
	}
	Fn1428(m, b+2304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	c = B + base.I32_trunc_sat_f64_u(ag)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	if e == 195 {
		goto k
	}
	d = 5
l:
	*(*int32)(unsafe.Add(a, _consts[95])) = d
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(c + 4)
	ah = *(*float64)(unsafe.Add(a, _consts[97]))
	if 33030144 <= uint32(b+2304) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2304)) < 131073 {
		goto h
	}
	Fn1428(m, b+2304)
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
	Fn1436(m, b+2304, b+48)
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
	Fn1540(m, b+224, b+144)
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
	Fn1539(m, b+2304, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1440(m, b+2304, b+96)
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
	r = Fn3682(m, b+160)
	a = m.M
	if r == 0 {
		goto e
	}
	goto d
k:
	d = 4
	goto l
}
func Fn1495(m *base.Module) {
	a := m.M
	var q, aQ, b, aR, r, c, k, l, s, G, d, aS, U, V, W, X int32
	var Y, aT, aU, Z, aa, aV, aW, aX, ab, aY, aZ, ac, a0, a1, ad, t int32
	var ae, a2, a3, H, af, ag, a4, ah, I, u, v, w, x, ai, a5, J int32
	var aj, y, z, a6, A, ak, a7, al, am, g, an, K, L, ao, ap, aq int32
	var N, ar, as, at, O, a8, a9, ba, bb, au, av, aw, bc, bd, be, P int32
	var h, n, B, Q, i, bf, ax, ay, az, aA, bg, bh, aB, bi, aC, bj int32
	var aD, R, S, j, o, aE, bk, p, bl, aF, C, T, aG, aH, bm, aI int32
	var aJ, aK, bn int32
	var e, bo, bp, bq, D, br, bs, bt, bu, aL, f, bv, bw, aM, aN int64
	var E, aO, F, aP float64
	_ = ba
	q = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(aR) < 2 {
		J = q
		aj = q
		y = q
		z = q
		goto j
	}
	r = 0
	c = r
	k = r
	l = r
	s = r
	G = 8
	d = 1
k:
	aS = *(*int32)(unsafe.Add(a, _consts[99]))
	e = *(*int64)(unsafe.Add(a, uint32(aS+G)))
	if e == 0 {
		u = c
		v = k
		w = l
		x = s
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
b:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	V = b + 16
	E = *(*float64)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W != 4 {
		aO = E
		goto m
	}
	if base.F64_lt(E, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aO = base.F64_add(E, float64(-2.251799813685248e+15))
m:
	X = 1
	Y = base.I32_trunc_sat_f64_s(aO)
	if Y < X {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(Y) < uint32(aT) {
		Z = X
		goto n
	}
c:
	aU = Fn3735(m, E, W)
	a = m.M
	Z = aU
n:
	if Z != 0 {
		goto o
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(aV+d<<3))) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*uint8)(unsafe.Add(a, uint32(aW+d))) = uint8(aa)
	aX = *(*int32)(unsafe.Add(a, _consts[102]))
	ab = aX + d<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == aa {
		goto p
	}
	aZ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[103]))
	if ac == aZ {
		goto q
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[104]))
	ad = ac
	t = a1
	ae = a0
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != d {
		H = ad
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	a3 = *(*int32)(unsafe.Add(a, _consts[103]))
	H = a3
s:
	af = ae + 1
	if uint32(af) < uint32(H) {
		ad = H
		t = t + 4
		ae = af
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
p:
	if c != k {
		ah = k
		I = l
		goto t
	}
	ag = c<<1 + 64
	a4 = Fn1424(m, l, ag<<2)
	a = m.M
	ah = ag
	I = a4
t:
	*(*int32)(unsafe.Add(a, uint32(I+c<<2))) = d
	u = c + 1
	v = ah
	w = I
	x = s
a:
	ai = d + 1
	a5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(ai) < uint32(a5) {
		c = u
		k = v
		l = w
		s = x
		G = G + 8
		d = ai
		goto k
	}
	J = u
	aj = v
	y = w
	z = x
j:
	a6 = 0
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	if A == a6 {
		O = z
		goto d
	}
	ak = A & 3
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(A) < 4 {
		ao = z
		ap = a7
		goto u
	}
	am = z
	g = al
	an = 0
v:
	bq = *(*int64)(unsafe.Add(a, uint32(g)))
	D = 0
	br = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bs = *(*int64)(unsafe.Add(a, uint32(g+16)))
	bt = *(*int64)(unsafe.Add(a, uint32(g+24)))
	K = am + base.B2i32(bq != D) + base.B2i32(br != D) + base.B2i32(bs != D) + base.B2i32(bt != D)
	L = an + 4
	if A&-4 != L {
		am = K
		g = g + 32
		an = L
		goto v
	}
	if ak == 0 {
		O = K
		goto d
	}
	ao = K
	ap = L
u:
	aq = ao
	N = al + ap<<3
	ar = ak
w:
	bu = *(*int64)(unsafe.Add(a, uint32(N)))
	as = aq + base.B2i32(bu != 0)
	at = ar + -1
	if at != 0 {
		aq = as
		N = N + 8
		ar = at
		goto w
	}
	O = as
d:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[106]))
	if a9 == a8 {
		goto x
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[107]))
	au = (O - bb) << 1
	av = 512
	if uint32(av) < uint32(au) {
		goto y
	}
	aw = av
z:
	*(*int32)(unsafe.Add(a, _consts[108])) = aw
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = bc
x:
	if J == 0 {
		goto A
	}
	aL = 3
	*(*int64)(unsafe.Add(a, _consts[95])) = aL
	*(*int64)(unsafe.Add(a, _consts[93])) = aL
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(y)
	m.Host.Op(m, int32(12), int32(2))
	a = m.M
A:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[109]))
	if be == bd {
		p = y
		goto e
	}
	P = 0
	h = aj
	n = y
	B = P
	Q = P
	i = P
B:
	bf = *(*int32)(unsafe.Add(a, _consts[110]))
	f = *(*int64)(unsafe.Add(a, uint32(bf+B)))
	if f == 0 {
		S = h
		j = n
		o = i
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != 4 {
		aP = F
		goto D
	}
	if base.F64_lt(F, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aP = base.F64_add(F, float64(-2.251799813685248e+15))
D:
	az = 1
	aA = base.I32_trunc_sat_f64_s(aP)
	if aA < az {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(aA) < uint32(bg) {
		aB = az
		goto E
	}
h:
	bh = Fn3735(m, F, ay)
	a = m.M
	aB = bh
E:
	if aB != 0 {
		S = h
		j = n
		o = i
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(bi+B))) = 0
	if i != h {
		aD = h
		R = n
		goto F
	}
	aC = h<<1 + 64
	bj = Fn1424(m, n, aC<<2)
	a = m.M
	aD = aC
	R = bj
F:
	*(*int32)(unsafe.Add(a, uint32(R+i<<2))) = Q
	S = aD
	j = R
	o = i + 1
f:
	aE = Q + 1
	bk = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(aE) < uint32(bk) {
		h = S
		n = j
		B = B + 8
		Q = aE
		i = o
		goto B
	}
	if o == 0 {
		p = j
		goto e
	}
	aM = 3
	*(*int64)(unsafe.Add(a, _consts[95])) = aM
	*(*int64)(unsafe.Add(a, _consts[93])) = aM
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(j)
	m.Host.Op(m, int32(17), int32(2))
	a = m.M
	p = j
e:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	if p == bl {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	aF = int32(1) << (uint(base.I32_wrap_i64(aN)) % 32)
	C = p - aF
	T = int32(int64(base.I32_wrap_i64(int64(uint64(aN)>>5))) + int64(aF))
	if 32768 < uint32(T+4) {
		goto G
	}
	aG = 32 - base.I32_clz(T+3)
	aH = aG & 65535 << 2
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))+-4))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[112]))) = C
H:
	m.G0 = b + 48
	return
l:
	if e&4398046511104 != 0 {
		U = b + 32
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
o:
	u = c
	v = k
	w = l
	x = s + 1
	goto a
y:
	aw = au
	goto z
C:
	if f&4398046511104 != 0 {
		ax = b + 32
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
i:
	goto H
G:
	aI = 16
	aJ = 32 - base.I32_clz(int32(uint32(T+65543)>>(uint(aI)%32))+-1)
	aK = aJ & 65535 << 2
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aJ)&65535)%64))<<(uint(aI)%32)+-4))) = bn
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113]))) = C
	goto i
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, O, P, Q, t, R, u, v, w, f, j, k, S, T, x float64
	var U, y, c float64
	var V, b, e, W, X, Y, Z, z, aa, ab, A, B, C, ac, h, ad int32
	var l, D, E, F, G, ae, H, n, af, ag, ah, I, ai, aj, ak int32
	var o, J, al, am, an, ao, ap, aq, ar, p, K, L, i, d, as, at int64
	var au, N, av, aw, ax, ay, az, aA, aB, q, aC, r int64
	_, _ = ac, ad
	g = float64(0)
	V = m.G0
	b = V - 160
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_wrap_i64(o)
	if e&-129 == 67 {
		c = g
		goto a
	}
	if e < 6 {
		c = g
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		c = g
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto e
	}
	if J != 7 {
		goto j
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	if e == 7 {
		goto f
	}
	if e != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn1770(m, b+128, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = ao
	t = P
l:
	if base.I32_wrap_i64(p) != 0 {
		L = p
		u = t
		goto m
	}
n:
	Fn1881(m, b+96, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		c = g
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = K
	u = R
m:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	d = L
	f = u
o:
	B = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto p
	}
	if B == 0 {
		c = w
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	C = Fn3803(m, b+48, b+32)
	a = m.M
	if C != 2 {
		H = C
		goto g
	}
	ac = base.B2i32(i&4294967295 == 2)
	if i&4294967295 == 2 {
		goto q
	}
	j = v
r:
	h = base.I32_wrap_i64(d)
	ad = base.B2i32(h == 2)
	if h == 2 {
		goto s
	}
	l = h
t:
	if h == 2 {
		goto u
	}
	k = f
v:
	if i&4294967295 == 2 {
		goto w
	}
	N = i
x:
	D = base.I32_wrap_i64(N)
	if D&-129 != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(j)
	if E != 0 {
		G = E
		goto i
	}
y:
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 160
	return
e:
	Fn3696(m, 42, 55592)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	z = Z + base.I32_trunc_sat_f64_u(Q)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = ar
	t = base.F64_convert_i32_s(aa)
	goto l
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1768(m, b+144, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y != 7 {
		goto n
	}
	goto f
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	n = base.I32_wrap_i64(d)
	if n == 7 {
		goto d
	}
	if n != 33 {
		goto z
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn1770(m, b+128, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = ay
	x = S
A:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		y = x
		goto B
	}
C:
	Fn1881(m, b+144, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = aC
	y = U
B:
	if r != 0 {
		d = r
		f = y
		goto o
	}
	c = w
	goto a
g:
	if H == 0 {
		goto c
	}
	c = float64(1)
	goto a
q:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(v))
	goto r
s:
	l = 1
	goto t
u:
	k = base.F64_convert_i32_u(B)
	goto v
i:
	ae = *(*int32)(unsafe.Add(a, uint32(A+G)))
	H = base.B2i32(ae == 0)
	goto g
h:
	if D != 1 {
		goto c
	}
	if l&-129 != 67 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_u(k)
	if F == 0 {
		goto y
	}
	G = F
	goto i
w:
	N = 1
	goto x
d:
	T = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = A + base.I32_trunc_sat_f64_u(T)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aB
	x = base.F64_convert_i32_s(ai)
	goto A
z:
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	Fn1768(m, b+144, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ah != 7 {
		goto C
	}
	goto d
	goto d
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1803(m, b+320, b+240, b+224)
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
	if l != 79600 {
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
	Fn1625(m, l0, b+64, b+48)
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
	Fn1802(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1803(m, b+288, b+144, b+128)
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
	Fn2465(m, l0, b+112, b+96, b+80)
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
	Fn2465(m, l0, b+32, b+16, b)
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
	Fn1507(m, b+320, b+208)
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
	Fn1507(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1803(m, b+320, b+240, b+224)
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
	if l != 79616 {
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
	Fn1626(m, l0, b+64, b+48)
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
	Fn1802(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1803(m, b+288, b+144, b+128)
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
	Fn2465(m, l0, b+112, b+96, b+80)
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
	Fn2465(m, l0, b+32, b+16, b)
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
	Fn1507(m, b+320, b+208)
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
	Fn1507(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1628(m *base.Module, l0 int32, l1 int32) {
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
	Fn1761(m, b+208, b+112)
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
	aj = Fn3698(m, D, 72)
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
	Fn1760(m, b+208, b+32, b+16)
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
	Fn3781(m, b+208, e, b)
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
	Fn3696(m, 42, 25416)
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
	Fn3766(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[118]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	r = E * 12
	p = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = p + F
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		am = 72
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		e = p
		goto f
	}
	an = Fn3698(m, F, 72)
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
	Fn1680(m, b+192, b+96, b+80)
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
	Fn1760(m, b+176, b+64, b+48)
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
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1574(m, b+48, b+32)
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
	bf = *(*int32)(unsafe.Add(a, _consts[100]))
	if bf != 0 {
		goto u
	}
	Fn3700(m)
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
	Fn1515(m, b+48, b+16)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[118]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[3]))))
	H = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bp) <= uint32(s) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = s + al
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(s)>>4)))) = uint8(br)
	n = s
	goto e
N:
	n = aj
	goto e
O:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bT = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bT) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[121]))
	bo = Fn3670(m, bn, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = r + ai
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(r)>>4)))) = uint8(ah)
	aj = r
	goto n
u:
	bg = 0
	bP = *(*int64)(unsafe.Add(a, _consts[122]))
	bQ = *(*int64)(unsafe.Add(a, _consts[123]))
	aN = bP + bQ
	S = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	bR = *(*int64)(unsafe.Add(a, _consts[125]))
	if bR < 51 {
		U = S
		goto Q
	}
	bS = *(*int64)(unsafe.Add(a, _consts[126]))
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
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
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
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn3719(m, aN)
	a = m.M
ab:
	if uint32(k) < 8193 {
		goto ac
	}
	bh = Fn3720(m, k, ah)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[118]))))
	bi = Fn3718(m, F)
	a = m.M
	if bi == 0 {
		goto O
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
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
	bt = *(*int32)(unsafe.Add(a, _consts[100]))
	if bt != 0 {
		goto ad
	}
	Fn3700(m)
	a = m.M
	goto o
ae:
	n = ao
	goto e
af:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bY = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bY) >> 20)
	bB = *(*int32)(unsafe.Add(a, _consts[121]))
	bC = Fn3670(m, bB, 33562026, i)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = t + an
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(t)>>4)))) = uint8(am)
	ao = t
	goto p
ad:
	bu = 0
	bU = *(*int64)(unsafe.Add(a, _consts[122]))
	bV = *(*int64)(unsafe.Add(a, _consts[123]))
	aW = bU + bV
	V = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	bW = *(*int64)(unsafe.Add(a, _consts[125]))
	if bW < 51 {
		X = V
		goto ah
	}
	bX = *(*int64)(unsafe.Add(a, _consts[126]))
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
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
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
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn3719(m, aW)
	a = m.M
as:
	if uint32(l) < 8193 {
		goto at
	}
	bv = Fn3720(m, l, am)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[118]))))
	bw = Fn3718(m, I)
	a = m.M
	if bw == 0 {
		goto af
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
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
	bF = Fn3685(m, C)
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
	bG = Fn3685(m, d)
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
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1760(m, b+176, b+16, b)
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
	Fn1680(m, b+176, b+128, b+112)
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
	Fn1773(m, b+144, b+64)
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
	Fn1760(m, b+160, b+96, b+80)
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
	Fn1760(m, l0, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3773(m, d, f, b+128)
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
	Fn1765(m, b+256, b+96, b+80, b+64)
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
	Fn1765(m, b+272, b+224, b+208, b+192)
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
	Fn1773(m, b+256, b+112)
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
	Fn3773(m, d, g, b)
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
	Fn1765(m, b+256, b+176, b+160, b+144)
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
	Fn1765(m, b+240, b+48, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, N, O, P, Q, R, S, T, U, s, V, W, X, Y, t, Z int64
	var aa, ab, ac, ad, u int64
	var ae, b, v, af, ag, ah, ai, i, aj, l, c, e, ak, al, am, an int32
	var ao, ap, aq, ar, as, w, x, g, at, y, z, A, au, av, f, B int32
	var n, aw, ax, ay, h, az, C, j, k, D, E, F, aA, G, H, aB int32
	var I, J, aC, aD, aE, K, aF, aG, o, aH, aI, aJ, p, aK, aL, L int32
	var aM, aN, aO int32
	var aP, aQ, aR, aS, q, d float64
	_ = ar
	r = 0
	ae = m.G0
	b = ae - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto f
	}
	if v != 33 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn1789(m, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto a
	}
	Fn3696(m, 42, 62288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 144
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.I32_wrap_i64(s)
	if i < 6 {
		goto a
	}
	if i&-129 == 67 {
		goto a
	}
	aj = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aQ)
	e = l + c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&2 == aj {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = Fn1831(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn1831(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if al == c {
		goto d
	}
	if an == base.I32_trunc_sat_f64_u(aR) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
d:
	if i != 36 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1898(m, b+112, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&16 == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = as + 1
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aS
g:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_s(d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if c == 0 {
		goto a
	}
	aA = 0
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	if G == aA {
		goto a
	}
	H = int32(uint32(c) >> 4)
	if uint32(c) < uint32(G) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[129]))
	I = int32(uint32(c) >> 5)
	J = aB + I&134217472 + I&224
	ac = *(*int64)(unsafe.Add(a, uint32(J)))
	ad = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(ad^-1) == 0 {
		goto p
	}
o:
	aC = *(*int32)(unsafe.Add(a, _consts[130]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
p:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aE+H))))
	if K == 7 {
		goto a
	}
	if K == 246 {
		goto a
	}
	aF = 7
	aG = *(*int32)(unsafe.Add(a, _consts[131]))
	o = int32(uint32(c) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+o))))
	switch aH + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	goto a
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1768(m, b+112, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 7 {
		goto a
	}
	goto f
b:
	return
m:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	if i == 7 {
		goto s
	}
	x = 3
t:
	g = Fn1790(m, x, b+32, base.I32_trunc_sat_f64_u(q), 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	y = 0
	z = base.B2i32(g == y)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A == y {
		j = g
		k = z
		goto e
	}
	if g == 0 {
		j = g
		k = z
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[132]))
	av = *(*int32)(unsafe.Add(a, uint32(l+au+w*24)+8))
	f = l + av + 8
	B = g
	n = 1
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aw)
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = Fn1790(m, B, b+16, ay, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	C = base.B2i32(h == 0)
	if uint32(A) <= uint32(n) {
		j = h
		k = C
		goto e
	}
	if h != 0 {
		f = f + 12
		B = h
		n = n + 1
		goto u
	}
	j = h
	k = C
e:
	if k == 0 {
		goto v
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1534(m, b+112, b)
	a = m.M
	d = q
	goto g
s:
	x = 2
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = q
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto w
	}
	D = 2147483647
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	E = D
z:
	F = E
	goto n
w:
	D = -2147483648
	goto x
y:
	E = 0
	goto z
i:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)))) = uint8(aF)
	goto c
r:
	if c&8191 != 0 {
		goto c
	}
	goto i
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[133]))
	p = aJ + o*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aK&8 == aI {
		L = o
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	L = aL
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aN = base.I32_rem_u_s(c-L<<13, aM)
	if aN == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn1794(m *base.Module, l0 int32, l1 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	if P != 0 {
		e = float64(0)
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn1928(m, b+144, b+96)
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
	Fn1818(m, b+144, b+80)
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
	ab = Fn1677(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if ab != -1 {
		e = L
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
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
	F = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	z = Fn3803(m, b+16, b)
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)+352))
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
	Fn1768(m, b+128, b+48)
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
	R = Fn3682(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(R == 0))
	goto e
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = X
	goto l
n:
	Z = *(*int32)(unsafe.Add(a, _consts[132]))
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
func Fn1797(m *base.Module, l0 int32) int32 {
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
	Fn1770(m, b+96, b+48)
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
	Fn1881(m, b+64, f)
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
	ak = *(*int32)(unsafe.Add(a, _consts[132]))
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
	Fn1770(m, b+96, b+16)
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
	Fn1881(m, b+112, 7)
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
	av = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[134])) = av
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
	U = *(*int32)(unsafe.Add(a, _consts[134]))
	V = *(*int32)(unsafe.Add(a, _consts[128]))
	if U == V {
		d = T
		goto b
	}
	W = Fn1831(m)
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
	aa = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = aa + x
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
	Fn1768(m, b+112, b+32)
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
	Fn1768(m, b+112, b)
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
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	l = Fn1533(m, c+16, c, x, l4)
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
	ai = *(*int32)(unsafe.Add(a, _consts[100]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[129]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[130]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[131]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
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
func Fn1813(m *base.Module) int32 {
	b := m.M
	var H, a, j, I, k, l, n, h, d, J, K, L, c, i, o, p int32
	var q, N, O, P, Q, R, S, T, U, V, r int32
	var s, t, u, v, w, W, x, y, z, e, A, X, Y, B, f, C int64
	var Z, aa, D, g, E, ab, ac, F, G, ad, ae, af, ag int64
	_ = S
	H = m.G0
	a = H - 464
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[135]))
	if j != 0 {
		r = j
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	l = 7
	n = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[3]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[4])))
	J = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[5])))
	if uint32(J) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[4]))) = d + n
	K = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(d)>>4)))) = uint8(l)
	c = d
d:
	i = I + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977103872
	o = c + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(b, _consts[135])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	s = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = 4679849692035547136
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	Fn1812(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 4678437369349668864
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	z = 4679848592523919360
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	A = 4679849142279733248
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn1815(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	C = 4676828783838232576
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Z = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn1812(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn1812(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4635329916471083008
	R = *(*int32)(unsafe.Add(b, _consts[137]))
	if R != 0 {
		goto g
	}
	S = Fn1811(m)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	G = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	ad = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1812(m, a+400, a+32, a+16, a, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[135]))
	r = V
b:
	m.G0 = a + 464
	return r
c:
	L = Fn3698(m, n, l)
	b = m.M
	c = L
	goto d
e:
	q = o
	goto f
a:
	return 0
}
func Fn1853(m *base.Module) int32 {
	a := m.M
	var F, b, g, G, h, i, j, e, d, H, I, J, c, f, k, l int32
	var n, K, L, N, O, P, Q, R, S, T, U, o int32
	var p, q, r, s, t, V, u, v, w, x, W, X, y, z, A, Y int64
	var Z, aa, ab, ac, B, C, ad, ae, af, ag, D, E, ah, ai, aj, ak int64
	F = m.G0
	b = F - 464
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[138]))
	if g != 0 {
		o = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(H) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + j
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = G + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977038336
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(c)
	p = 4678504439558963200
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 4680249914268057600
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	Fn1812(m, b+448, b+240, b+224, b+208, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4680250464023871488
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn1812(m, b+448, b+192, b+176, b+160, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4635329916471083008
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
	y = 4679812308640202752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn1768(m, b+448, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4645322278144311296
	P = Fn1853(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn1532(m, b+384, b+128, b+112, b+96, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4679812308640202752
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn1812(m, b+448, b+80, b+64, b+48, 10)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = 4676847475535904768
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1812(m, b+448, b+32, b+16, b, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[138]))
	o = U
b:
	m.G0 = b + 464
	return o
c:
	J = Fn3698(m, j, i)
	a = m.M
	c = J
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	K = Fn3682(m, b+160)
	a = m.M
	i = K
	goto d
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	r = 34
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(R)%32))+uint32(_consts[3]))))
	l = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(S) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = j + s
	T = *(*int32)(unsafe.Add(a, _consts[6]))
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
	if base.I32_trunc_sat_f64_u(aq) == 73704 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	x = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1778(m, b+224, b+48, b+32, 132808088)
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
	Fn1787(m, b+192, b+16, b)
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
	N = Fn3682(m, b+64)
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
	U = Fn3698(m, s, r)
	a = m.M
	n = U
	goto j
c:
	h = 34
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(as) == 73704 {
		c = h
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	B = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn1778(m, b+224, b+128, b+112, 132808088)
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
	Fn1787(m, b+192, b+96, b+80)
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
	V = Fn3682(m, b+144)
	a = m.M
	if V == 0 {
		c = A
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, F, G, H, I, h, e, J, K, L, N, O, P, r, s int64
	var t, u, Q, R, v, w, S, T, U, x, V, W, X, y, Y, Z int64
	var aa, ab, ac int64
	var ad, b, ae, z, i, f, A, d, af, ag, ah, B, g, j, k, l int32
	var C, D, ai, aj, n, o, ak, al, am, an, ao, ap, aq int32
	var ar, as, E, p float64
	q = 0
	ad = m.G0
	b = ad - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 72 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(ar)
	f = z + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A < 1 {
		goto b
	}
	d = A + -1
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(af) <= uint32(d) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(z+ag+d<<3)))
	if c == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ah != 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	j = g + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(k) <= uint32(d) {
		n = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(l) <= uint32(d) {
		n = g
		goto d
	}
	if uint32(k) < uint32(l) {
		goto i
	}
	C = l
j:
	D = (C - d) << 3
	if D == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryFill(m, g+ai+d<<3, int32(0), D)
k:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aj
d:
	*(*int32)(unsafe.Add(a, uint32(n+i))) = d
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 288
	return
f:
	Fn3696(m, 42, 4816)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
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
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(as) == 0 {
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1910(m, b+208, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
n:
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn1761(m, b+272, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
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
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1927(m, b+272, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto e
h:
	if c&4398046511104 != 0 {
		B = b + 256
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
i:
	C = k
	goto j
m:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	goto n
a:
	return
o:
	p = base.F64_add(E, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn1763(m, b+240, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn1538(m, b+256, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn1927(m, b+256, b+48, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto e
}
func Fn2043(m *base.Module, l0 int32) {
	a := m.M
	var z, b, d, l, n, o, j, g, A, B, C, h, c, D, p, E int32
	var F, q, r, s, G, t, H, u, I, J int32
	var v, e, f, w, x, K, L, i, y, N int64
	var k float64
	z = m.G0
	b = z - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	n = 7
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	j = l * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(A) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = g + o
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(g)>>4)))) = uint8(n)
	h = g
c:
	c = d + h
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+2)) = p
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 33686018
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	F = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	q = h + p
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto d
	}
	s = r
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 7
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(G)
	t = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+90)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(c)+94)) = uint16(t)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = f
	H = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(H)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))) = -536561674296872
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))) = -536561674295056
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = -536561674295072
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = -536561674295088
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))) = -536561674296936
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = -536561674295288
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = -536561674295104
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = -536561674295112
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[154]))) = -536561674295136
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[155]))) = -536561674295152
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))) = -536561674295168
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = -536561674295176
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = -536561674295184
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))) = -536561674296856
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))) = -536561674295200
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))) = -536561674295408
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = 4507585357021200
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = 4697258328357601280
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn2021(m, b+80, b+48, 1049416, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1787(m, b+80, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 144
	return
b:
	C = Fn3698(m, o, n)
	a = m.M
	h = C
	goto c
d:
	s = q
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto g
a:
	return
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, S, T, U, V, W, X, u, Y, Z, aa, ab, v int64
	var i, w, ac, ad, ae, d, x, j, af, ag, ah, y, ai, aj, ak, al int64
	var am, an, ao, ap, aq, z int64
	var ar, b, k, as, l, at, A, n, B, h, C, D, au, c, f, av int32
	var aw, E, F, G, o, ax, ay, az, aA, H, aB, aC, aD, aE, aF, aG int32
	var aH, aI, p, I, J, K, L, N, O, e, P, aJ, q, Q, R float64
	g = 0
	ar = m.G0
	b = ar - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aH) == 0) != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 6 {
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn1778(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	A = b + 224
	n = b + 112
	B = 96
	h = b + B
	C = 1
	D = 0
	u = 0
	au = m.G0
	c = au - B
	m.G0 = c
	f = Fn3767(m, D, 6)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Z
	Fn3773(m, f, D, c+48)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	Fn3773(m, f, C, c+32)
	a = m.M
	v = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	Fn3773(m, f, 2, c+16)
	a = m.M
	i = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch av + -53 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		e = float64(0)
	}
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto h
	}
	E = base.I32_trunc_sat_f64_s(e)
m:
	if E&1 != 0 {
		goto n
	}
	P = base.F64_convert_i32_s(C)
o:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = P
	w = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	Fn3773(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(f)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = base.I32_trunc_sat_f64_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	o = G + F
	q = float64(0)
p:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn1682(m, b+192, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ay) < 3 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(az) <= 2 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(G+aA)+16))
	if d == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	if 1 < uint64(j+-1) {
		goto r
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
s:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 272
	return
c:
	Fn3696(m, 42, 55080)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn2118(m, b+256, b+160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn3696(m, 42, 55120)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3696(m, 42, 55168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if base.I32_trunc_sat_f64_u(p) == 75264 {
		goto t
	}
	N = float64(0)
u:
	if i == 6 {
		goto v
	}
	O = float64(0)
w:
	e = O
	goto e
l:
	if base.I32_trunc_sat_f64_u(p) == 75368 {
		goto x
	}
	K = float64(0)
y:
	if i == 6 {
		goto z
	}
	L = float64(0)
A:
	e = L
	goto e
k:
	if base.I32_trunc_sat_f64_u(p) == 75352 {
		goto B
	}
	I = float64(0)
C:
	if i == 6 {
		goto D
	}
	J = float64(0)
E:
	e = J
	goto e
B:
	I = float64(1)
	goto C
D:
	J = I
	goto E
x:
	K = float64(1)
	goto y
z:
	L = K
	goto A
t:
	N = float64(1)
	goto u
v:
	O = N
	goto w
h:
	aw = Fn3685(m, e)
	a = m.M
	E = aw
	goto m
n:
	P = float64(4)
	goto o
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	goto g
q:
	if d&4398046511104 != 0 {
		H = b + 256
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
b:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn2117(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = base.F64_add(q, float64(1))
	goto p
r:
	if j == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	aB = Fn3682(m, b+64)
	a = m.M
	if aB != 0 {
		goto s
	}
	goto b
	goto b
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, F, c, d, an, ao, t, g, G, H, I, J, o, K, ap int32
	var aq, L, N, h, u, ar, O, as, P, Q, at, R, p, au, v, w int32
	var q, S, T, av, r, x, s, aw, U, i, V, W, ax, X, Y, ay int32
	var Z, y, az, aA, aa, z, ab, ac, j, ad, aB, aC, A, B, C, aD int32
	var ae, aE, e, aF, af, ag, D, aG, E, aH, aI, aJ int32
	var ah, k, ai, aK, aL, aM, aN, aj, ak, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW int64
	var al, l, aX, n, f, aY, aZ float64
	am = m.G0
	b = am - 176
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ah) != 7 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(al)
	if F == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + F
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ao * 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = t + g
	if base.I32_wrap_i64(k) != 5 {
		goto h
	}
	if t < 1 {
		goto a
	}
	H = base.I32_trunc_sat_f64_u(l)
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	o = g
k:
	K = c + o
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != J {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+18))))
	if aq&255 == 5 {
		e = o
		goto b
	}
l:
	L = o + 20
	if L < G {
		o = L
		goto k
	}
a:
	if l4 == 0 {
		goto m
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn3808(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
c:
	m.G0 = b + 176
	return
b:
	if e == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(e-aF), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	D = base.I32_trunc_sat_f64_s(f)
o:
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = c + aG + D*20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if aH&1 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(E+-12)))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+-3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&8 != 0 {
		goto p
	}
	if t < 1 {
		goto a
	}
	h = g
q:
	u = c + h
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != l3 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O == base.I32_trunc_sat_f64_u(l) {
		e = h
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(O)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	as = Fn3789(m, b+64, b+48)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
r:
	P = h + 20
	if P < G {
		h = P
		goto q
	}
	goto a
i:
	J = H
	goto j
p:
	if N&32 == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Q = b + 160
	at = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	p = R + base.I32_trunc_sat_f64_u(aX)
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = R + au
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	q = w & 31
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(1) << (uint(w) % 32)
	if T < 16 {
		r = at
		goto e
	}
	if 15 < uint32(q) {
		goto t
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(q) % 32))
u:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(n)
e:
	x = int32(int64(v) + int64(int32(20)<<(uint(w)%32)))
	if r == 0 {
		goto v
	}
	base.MemoryFill(m, x, int32(0), r)
v:
	if S < 1 {
		goto w
	}
	s = 0
x:
	aw = *(*int32)(unsafe.Add(a, uint32(v+s*20)))
	U = aw
y:
	i = U & int32(int64(int32(2)<<(uint(q)%32))+int64(int32(-1)))
	if T < 32769 {
		goto z
	}
	V = 2
	W = x + int32(uint32(i)>>(uint(V)%32))*20 + i<<(uint(V)%32)&12
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax != 0 {
		goto g
	}
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	y = X
A:
	if y != S {
		s = y
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aj
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aj
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aA = az & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(aA)
s:
	aa = c + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	ab = int32(int64(aa) + int64(int32(20)<<(uint(z)%32)))
	ac = l3
B:
	j = ac & int32(int64(int32(2)<<(uint(z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(z)%32) < 32769 {
		goto C
	}
	ad = 2
	aB = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(j)>>(uint(ad)%32))*20+j<<(uint(ad)%32)&12)))
	A = aB
D:
	if A == 0 {
		goto a
	}
	B = g + -20 + A*20
	C = c + B
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != l3 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ae == base.I32_trunc_sat_f64_u(l) {
		e = B
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aE = Fn3789(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn3685(m, n)
	a = m.M
	r = av
	goto e
t:
	n = base.F64_convert_i32_s(int32(10) << (uint(q) % 32))
	goto u
F:
	Z = s + 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Z)
	y = Z
	goto A
g:
	U = i + 1
	goto y
z:
	Y = x + i>>3*20 + i<<1&14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ay == 0 {
		goto F
	}
	goto g
C:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j>>3*20+j<<1&14))))
	A = aC
	goto D
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto G
	}
	af = 2147483647
H:
	if base.F64_ne(f, f) != 0 {
		goto I
	}
	ag = af
J:
	D = ag
	goto o
G:
	af = -2147483648
	goto H
I:
	ag = 0
	goto J
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1778(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, G, H, q, c, r, s, t, I, J, K, L, u, N, O, P int64
	var d, v, w, Q, R int64
	var S, b, T, U, x, e, y, V, W, X, j, Y, Z, aa, z, ab int32
	var f, ac, ad, k, g, ae, af, ag, ah, h, l, A, B, ai, n, o int32
	var C, D, aj, ak int32
	var al, am, an, E, F, ao, i float64
	p = 0
	S = m.G0
	b = S - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 11 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn1572(m, b+160, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	al = *(*float64)(unsafe.Add(a, uint32(b)+160))
	x = base.I32_trunc_sat_f64_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = e + base.I32_trunc_sat_f64_u(am)
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(e+V)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_sub(base.F64_convert_i32_u(W), base.F64_convert_i32_s(X))
	j = e + x
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) < 2 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 < uint32(Z) {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	ab = Fn3801(m, b+80, b+64)
	a = m.M
	if ab == 1 {
		i = float64(0)
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	an = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = e + base.I32_trunc_sat_f64_u(an)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ac
	g = ad
h:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == g {
		h = k
		l = g
		goto i
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g)
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	af = Fn2124(m, b+48, b+32, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	h = af
	l = ah
i:
	E = float64(1)
	A = e + l
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B <= h {
		i = E
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = e + (ai + h<<3)
	o = h
j:
	d = *(*int64)(unsafe.Add(a, uint32(n)))
	if d != -1 {
		goto k
	}
	C = o + 1
	if B != C {
		n = n + 8
		o = C
		goto j
	}
	i = E
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 208
	return
e:
	Fn3696(m, 42, 58792)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+aa)+8))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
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
l:
	i = F
	goto c
k:
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn2176(m, b+128, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = float64(0)
	ao = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(ao, F) != 0 {
		k = o + 1
		g = l
		goto h
	}
	goto l
m:
	if d&4398046511104 != 0 {
		D = b + 128
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn2268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D int32
	var c, f, E, F, G, H, h, I, J, i, j, K, L, k, N, g int64
	var d, l, O, n, P, Q, o, e, p, q, R, S, T, U, V, W int64
	var X, Y int64
	var r, s, t float64
	u = m.G0
	b = u - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+384)) < 131073 {
		goto d
	}
	Fn1428(m, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if f != 1 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
b:
	m.G0 = b + 2448
	return
a:
	return
g:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn2265(m, b+2432, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(h+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
	g = f
c:
	switch base.I32_wrap_i64(g) + -4 {
	case 0:
		goto i
	case 1:
		t = float64(416176)
		goto f
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 1 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
e:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	j = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn2266(m, b+2432, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l1))) = N
	g = k
	goto c
h:
	if h == 0 {
		g = f
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	y = Fn3682(m, b+192)
	a = m.M
	if y == 0 {
		g = f
		goto c
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	l = 4690892774508068864
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn1710(m, b+352, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	n = 4690893736580743168
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1710(m, b+336, b+112, b+96)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	q = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1519(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn3694(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = float64(26712)
	goto f
j:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1515(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, h, i, H, I, j, J, K, g int32
	var L, N, O, P, k, Q int32
	var l, R, S, c, n, T, U, V, W, o, p, X, q, r, Y, s int64
	var t, Z, aa, ab int64
	var ac, e, f, u, v, w, x, y, d, z float64
	_ = N
	A = m.G0
	b = A - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+160)) < 131073 {
		goto c
	}
	Fn1428(m, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(ac))))
	f = base.F64_convert_i32_u(F)
h:
	if base.F64_ge(f, float64(2)) == 0 {
		goto d
	}
	h = base.F64_le(f, float64(3))
	if h == 0 {
		goto d
	}
	if h != 0 {
		goto i
	}
	u = float64(0)
j:
	d = u
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	z = float64(0)
	if base.F64_gt(d, z)|base.F64_lt(d, z) != 1 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn2280(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	m.G0 = b + 2240
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	d = y
	goto b
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	q = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	g = Fn3802(m, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	N = base.B2i32(uint32(g) < 2)
	if uint32(g) < 2 {
		goto l
	}
	if uint32(g) < 2 {
		goto m
	}
	x = float64(0)
n:
	d = x
	goto b
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	o = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	j = Fn3802(m, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = base.B2i32(j < 1)
	if K == 0 {
		goto f
	}
	if j < 1 {
		goto p
	}
	w = float64(0)
q:
	d = w
	goto b
r:
	k = base.F64_le(f, float64(8))
	goto e
s:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	H = Fn3802(m, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if uint32(H) < 2 {
		goto o
	}
	goto f
g:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn2466(m, b+2224, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4611686018427387904
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n
	if c != n {
		goto s
	}
	f = e
	goto h
d:
	i = base.F64_ge(f, float64(5))
	if i != 0 {
		goto r
	}
	if i != 0 {
		goto t
	}
	v = float64(0)
u:
	d = v
	goto b
i:
	u = float64(1)
	goto j
t:
	v = float64(1)
	goto u
p:
	w = float64(1)
	goto q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	s = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	O = Fn3802(m, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = base.B2i32(O < 1)
	goto e
m:
	x = float64(1)
	goto n
}
func Fn2290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, B, C, D, E, F, G, H, I, J, K, k int32
	var c, l, f, L, N, O, n, P, Q int32
	var o, R, p, q, e, S, r, T, g float64
	var U, V, s, t, u, W, X, v, w, Y, Z, aa, ab, ac, ad, ae int64
	var af, d, ag, h, x, ah, ai, aj, ak, al, am, i, an, ao int64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+192)) < 131073 {
		goto d
	}
	Fn1428(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	j = Fn3776(m, 402184)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	o = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 72 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(R))))
	q = base.F64_convert_i32_u(D)
k:
	if base.F64_eq(q, float64(1)) != 0 {
		goto e
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
l:
	m.G0 = b + 2256
	return
a:
	return
e:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = t
	u = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	F = Fn3802(m, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	w = 4690654455362748416
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	H = Fn3802(m, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 1 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = af
	e = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto f
	}
	c = base.I32_trunc_sat_f64_u(e)
o:
	if 2147483646 < uint32(c) {
		goto g
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + j
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(c) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(N) <= uint32(c) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+O+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	g = base.F64_reinterpret_i64(d)
	i = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto l
q:
	if base.I32_wrap_i64(s) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) != 1 {
		goto b
	}
	goto e
j:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn2466(m, b+2240, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if s != 1 {
		goto q
	}
	q = p
	goto k
m:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn1515(m, b+160, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
f:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	k = 0
s:
	c = k
	goto o
r:
	k = -1
	goto s
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = T
	i = am
	goto h
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn1760(m, b+160, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn2158(m, b+160, b, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
p:
	if d&4398046511104 == 0 {
		goto t
	}
	n = b + 160
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	S = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = S
	h = ag
u:
	if base.I32_wrap_i64(h) != 0 {
		g = r
		i = h
		goto h
	}
	goto c
t:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto u
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, a, u, v, w, x, e, y, z, f, A, B, C, D int32
	var c, E, F, g, h, G, H, I, J, i, j, K, L, k, N, O int64
	var l, P, Q, n, R, S, o, p, d, q, r, T, U, V, W int64
	var s, X, Y float64
	t = m.G0
	a = t - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+416)) < 131073 {
		goto d
	}
	Fn1428(m, a+416)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	s = *(*float64)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	switch w {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
e:
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn2267(m, l0, a)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 2464
		return
	}
a:
	return
f:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	X = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(X) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	Fn1766(m, a+400, a+208, a+192)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	j = 4692256856121278464
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	Fn1711(m, a+384, a+176, a+160)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if f < 6 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	l = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	Fn1766(m, a+368, a+144, a+128)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	o = 4692257268438138880
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	Fn1711(m, a+352, a+112, a+96)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	r = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	T = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn1519(m, a+272, a+80, a+64, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	Fn3694(m, a+16)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto f
	}
	goto e
h:
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto e
	}
	goto f
b:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = J
	goto i
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Q
	goto j
}
func Fn2365(m *base.Module) {
	a := m.M
	var O, b, i, j, h, e, P, Q, R, S, f, T, k, U, l, V int32
	var W, n, d, o, X, p, Y, q, r, Z, s, aa, ab, ac, t, u int32
	var ad, v, ae, w, x, af, y, ag, z, A, ah, B, ai, aj, ak, al int32
	var C, D, c, am, an, E, ao, ap, aq, F, ar, as, at, G, H, I int64
	var g, J, au, av, K, aw, ax, ay, L, az, aA, aB, N, aC, aD, aE int64
	_, _, _ = ac, aj, ak
	O = m.G0
	b = O - 304
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[3]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(P) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = e + j
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>4)))) = uint8(R)
	f = e
c:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T+f))) = 0
	k = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	l = U + f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V+f)+4)) = 1
	C = 4691585329394614272
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = 67
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	Fn2328(m, b+288, b+160, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, _consts[164])) = am
	n = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, _consts[165])) = an
	d = *(*int32)(unsafe.Add(a, _consts[166]))
	o = Fn3676(m, n, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p))) = d + 114
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(o)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn2329(m, b+224, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[167])) = ap
	q = 0
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[168])) = aq
	r = Fn3676(m, q, 6)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + Z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 120
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(r)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn2329(m, b+224, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[169])) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[170])) = at
	G = 4691595774755078144
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 67
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = 4690020724348289024
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	J = 4689990900095385600
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn2328(m, b+224, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 8
	au = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[171])) = au
	t = 0
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[172])) = av
	*(*int64)(unsafe.Add(a, _consts[173])) = 195
	*(*int64)(unsafe.Add(a, _consts[174])) = 4691597836339380224
	u = Fn3676(m, t, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + ad
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v))) = d + 123
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(u)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn2329(m, b+224, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[175])) = ax
	w = 0
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[176])) = ay
	x = Fn3676(m, w, 6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + af
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 125
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(x)
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn2329(m, b+224, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[177])) = aA
	z = 0
	aB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[178])) = aB
	A = Fn3676(m, z, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + ah
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 128
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(A)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn2331(m, b+224, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 8
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[179])) = aD
	ak = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[180])) = aE
	al = Fn3776(m, 458280)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[181])) = 72
	*(*float64)(unsafe.Add(a, _consts[182])) = base.F64_convert_i32_u(al)
	m.G0 = b + 304
	return
b:
	S = Fn3698(m, j, 37)
	a = m.M
	f = S
	goto c
a:
	return
}
func Fn2379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, v, f, e, w, x, y, z, A, B, C, D, k, i int32
	var E, F, o, p int32
	var d, g, h, G, H, l, n, b, q float64
	var j, r, I, J, K, L, N, s, O, P, Q, R, S int64
	_, _, _, _, _, _ = w, x, y, z, E, F
	t = m.G0
	c = t - 2128
	m.G0 = c
	if 33030144 <= uint32(c+64) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(c+64)) < 131073 {
		goto e
	}
	Fn1428(m, c+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
e:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto i
	}
	g = float64(1)
	if base.F64_eq(d, float64(9)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(10)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(11)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(12)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(13)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(32)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(160)) != 0 {
		b = g
		goto a
	}
	if base.F64_ne(d, float64(5760)) != 0 {
		goto c
	}
	b = g
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	q = float64(0)
	if base.F64_gt(b, q)|base.F64_lt(b, q) != 0 {
		goto j
	}
	if j != 1 {
		goto k
	}
	p = base.F64_eq(d, float64(65279))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
j:
	m.G0 = c + 2128
	return
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(c)+2112)) = 4665729213955833856
	r = 1
	*(*int64)(unsafe.Add(a, uint32(c)+2120)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I != r {
		goto l
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(G, float64(8192)) != 0 {
		goto g
	}
d:
	if j != 1 {
		goto m
	}
	l = float64(1)
	if base.F64_eq(d, float64(8232)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8233)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8239)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8287)) != 0 {
		b = l
		goto a
	}
	o = base.F64_eq(d, float64(12288))
h:
	b = base.F64_convert_i32_u(o)
	goto a
i:
	f = base.I32_trunc_sat_f64_u(d)
	h = float64(1)
	e = base.I32_wrap_i64(j)
	w = base.B2i32(e != 1)
	if e != 1 {
		goto n
	}
	if f == 9 {
		b = h
		goto a
	}
n:
	if e != 1 {
		goto o
	}
	if f == 10 {
		b = h
		goto a
	}
o:
	x = base.B2i32(e != 1)
	if e != 1 {
		goto p
	}
	if f == 11 {
		b = h
		goto a
	}
p:
	if e != 1 {
		goto q
	}
	if f == 12 {
		b = h
		goto a
	}
q:
	y = base.B2i32(e != 1)
	if e != 1 {
		goto r
	}
	if f == 13 {
		b = h
		goto a
	}
r:
	if e != 1 {
		goto s
	}
	if f == 32 {
		b = h
		goto a
	}
s:
	z = base.B2i32(e != 1)
	if e != 1 {
		goto t
	}
	if f == 160 {
		b = h
		goto a
	}
t:
	if e != 1 {
		goto c
	}
	if f == 5760 {
		b = h
		goto a
	}
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(c)+2112)) = 4665734711513972736
	s = 1
	*(*int64)(unsafe.Add(a, uint32(c)+2120)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O != s {
		goto u
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(H, float64(8202)) == 0 {
		goto d
	}
	b = float64(1)
	goto a
l:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+2112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+2120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	A = Fn3802(m, c+48, c+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if 1 < uint32(A) {
		goto d
	}
	goto g
u:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+2112))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+2120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	C = Fn3802(m, c+16, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 1 <= C {
		goto d
	}
	b = float64(1)
	goto a
m:
	k = base.I32_trunc_sat_f64_u(d)
	n = float64(1)
	i = base.I32_wrap_i64(j)
	E = base.B2i32(i != 1)
	if i != 1 {
		goto v
	}
	if k == 8232 {
		b = n
		goto a
	}
v:
	if i != 1 {
		goto w
	}
	if k == 8233 {
		b = n
		goto a
	}
w:
	F = base.B2i32(i != 1)
	if i != 1 {
		goto x
	}
	if k == 8239 {
		b = n
		goto a
	}
x:
	if i != 1 {
		goto y
	}
	if k == 8287 {
		b = n
		goto a
	}
y:
	if i != 1 {
		o = 0
		goto h
	}
	o = base.B2i32(k == 12288)
	goto h
k:
	if base.I32_wrap_i64(j) != 1 {
		p = 0
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(d) == 65279)
	goto f
}
func Fn2388(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B int32
	var c, C, D, E, F, G, H, I, J, d, K, L, N, O, P, Q int64
	var R, S, T, U, e, f, V, W, X, Y, g, h, Z, aa, ab, ac int64
	var ad, ae int64
	var i, j, af, k float64
	_, _ = p, q
	l = m.G0
	a = l - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+400)) < 131073 {
		goto b
	}
	Fn1428(m, a+400)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	p = 0
	C = *(*int64)(unsafe.Add(b, _consts[183]))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	q = 8
	D = *(*int64)(unsafe.Add(b, _consts[184]))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	E = *(*int64)(unsafe.Add(b, _consts[184]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, _consts[183]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn2465(m, a+384, a+240, a+224, a+208)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn3808(m, l0, a+192, 370864, 1718512)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(l0)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	R = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn3808(m, a+352, a+128, 370840, 1718656)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn3808(m, a+336, a+112, 370944, 1718728)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Fn2289(m, a+320, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn2472(m, a+368, a+48, a+32)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, _consts[185]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	ae = *(*int64)(unsafe.Add(b, _consts[186]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	Fn2472(m, a+256, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	B = *(*int32)(unsafe.Add(b, uint32(a)+264))
	af = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if B|base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	k = float64(402336)
h:
	*(*float64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2448
	return
a:
	return
c:
	N = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	Fn3808(m, a+352, a+160, 370864, 1718584)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	Fn2372(m, a+368, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
e:
	if d == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	t = Fn3682(m, a+176)
	b = m.M
	if t == 0 {
		goto d
	}
	goto c
g:
	k = float64(402328)
	goto h
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn2515(m, l0, 538, b+128, 0, b+112, b+96, l4+3, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
r:
	Fn3696(m, 42, 0)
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561850
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	X = Fn3670(m, W, 33561868, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = S + base.I32_trunc_sat_f64_u(an)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2647 <= uint32(g) {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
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
	Fn2516(m, l0, x&39, g, b+32, w, b+16, b, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	Fn3696(m, 42, 0)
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
	o = Fn3676(m, L, 4)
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
	r = Fn3676(m, O, 4)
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
	Fn2515(m, l0, g, b+80, w, b+64, b+48, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3640(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = h + 1
	X = *(*int32)(unsafe.Add(a, _consts[75]))
	if h < X {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	Y = 0
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	r = *(*int32)(unsafe.Add(a, _consts[75]))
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
	*(*int32)(unsafe.Add(a, _consts[75])) = i
	D = i
l:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[76]))
	E = Fn1424(m, aa, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = E
	if E != 0 {
		goto g
	}
	Fn2090(m)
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
	Fn3699(m, 33561723)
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
	ab = *(*int32)(unsafe.Add(a, _consts[76]))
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
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[187])) = al
	aL = *(*int64)(unsafe.Add(a, _consts[188]))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[188])) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aL
	aN = *(*int64)(unsafe.Add(a, _consts[189]))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[189])) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	am = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[190])) = am
	k = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == ak {
		goto c
	}
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[100]))
	if N == an {
		goto c
	}
	if uint32(k) < uint32(N) {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	O = int32(uint32(k) >> 5)
	P = ao + O&134217472 + O&224
	aP = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aQ^-1) == 0 {
		goto c
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[130]))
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
	aT = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn1631(m, b+128, b+104, b+88)
	a = m.M
	goto b
x:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = d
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
	Fn1562(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	goto b
a:
	ah = Fn3818(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	if J == ad {
		goto a
	}
	if uint32(j) < uint32(J) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, _consts[129]))
	K = int32(uint32(j) >> 5)
	L = ae + K&134217472 + K&224
	aB = *(*int64)(unsafe.Add(a, uint32(L)))
	aC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(aC^-1) == 0 {
		goto a
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn3813(m, b+24, c, b+8)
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
