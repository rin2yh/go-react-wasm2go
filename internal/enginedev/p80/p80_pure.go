package p80

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p79"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, d, t int32
	var c, e, u, v, w, x, f, g, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, h, P, Q, i, R, S, T, U int64
	var V, W, j int64
	var X float64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(l-(a+352)) < 131073 {
		goto c
	}
	Fn1428(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	e = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if e != 2 {
		goto d
	}
	X = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(b, _consts[0]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	v = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	Fn3808(m, a+336, a+112, 84800, 1181816)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	Fn3808(m, a+320, a+96, 84816, 1181888)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	g = 4684497877441970176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	Fn2508(m, a+288, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 2400
	return
a:
	return
d:
	I = *(*int64)(unsafe.Add(b, _consts[0]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = I
	J = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	Fn3808(m, a+336, a+240, 84800, 1181960)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn3808(m, a+320, a+224, 84816, 1182032)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.I32_wrap_i64(e)
	switch d {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 33:
		goto m
	case 67:
		goto e
	default:
	}
	if d == 195 {
		goto e
	}
j:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4673071752606121984
b:
	h = 4684504199633829888
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	R = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	T = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	Fn3635(m, a+288, a+192, a+176, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
e:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4658498825491578880
	goto b
m:
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	Fn1897(m, a+304, a+208)
	b = m.M
	goto b
k:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4680518744861048832
	goto b
l:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4673067354559610880
	goto b
g:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4647925921678884864
	goto b
i:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4680517645349421056
	goto b
h:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4641803840935428096
	goto b
}
func Fn94(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, h, i, j, w, x, y, k, z, A, l, n, B int32
	var c, e, o, d, C, D, E, f, F, G, H, I, J, K, L, N int64
	var O, p, q, P, Q, R, S, T, U, V, W, r int64
	var X, Y, g, s, Z float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+288)) < 131073 {
		goto e
	}
	Fn1428(m, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(X)
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if e != c {
		goto i
	}
	if h != 0 {
		goto d
	}
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2352
	return
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	Y = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn2465(m, b+2336, b+176, b+160, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = g
	if 1 < uint64(f+-1) {
		goto j
	}
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) != 1 {
		goto f
	}
	goto c
i:
	if e != 7 {
		goto d
	}
	if h == 0 {
		goto c
	}
	goto d
g:
	H = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn3808(m, b+272, b+112, 84800, 1388528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn3808(m, b+256, b+96, 84816, 1388600)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = k + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = L
	Z = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = Z
	n = base.I32_wrap_i64(e)
	switch n {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto h
	default:
	}
	if n == 195 {
		goto h
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673071752606121984
a:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 4685647141970903040
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn3635(m, b+192, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto c
f:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	k = y
	goto g
j:
	if f == 0 {
		k = i
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	x = Fn3682(m, b+128)
	a = m.M
	if x != 0 {
		goto c
	}
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658498825491578880
	goto a
q:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn1897(m, b+240, b+80)
	a = m.M
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680518744861048832
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673067354559610880
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4647925921678884864
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680517645349421056
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4641803840935428096
	goto a
}
func Fn113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, i, c, G, H, I, J, K, j, k, l, h int32
	var f, L, N, O, e, g, n, P, Q, R, S int32
	var d, o, T, U, p, V, W, X, Y, q, r, s, Z, aa, ab, ac int64
	var ad, ae, af, t, u, v, w, ag, ah, ai, aj, ak, al, am, x, y int64
	var z, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, A, B, az, aA, aB, aC float64
	C = m.G0
	b = C - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+480)) < 131073 {
		goto b
	}
	Fn1428(m, b+480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	Fn1335(m, b+464, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	c = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ay
	if o != 6 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn1928(m, b+368, b+192)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(p+-1) {
		goto f
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	aC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aC
	j = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[11]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if uint32(L) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))) = f + l
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(f)>>4)))) = uint8(k)
	e = f
h:
	g = i + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn3770(m, e, n, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(e)
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn1777(m, l0, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if Q != 0 {
		goto k
	}
	Fn3696(m, 42, 84208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn3808(m, b+384, b+272, 87288, 1690568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn2470(m, b+432, b+256, b+240, b+224, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn3808(m, b+416, b+160, 87288, 1403864)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn2470(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
f:
	if p == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	G = Fn3682(m, b+176)
	a = m.M
	if G == 0 {
		goto d
	}
	goto c
g:
	O = Fn3698(m, l, k)
	a = m.M
	e = O
	goto h
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn1560(m, b+288, b+16, 148144, b, 1403936, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 2528
	return
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, C, h, f, D, E, k, c, l, F, G, H int32
	var I, n, o, d, p, J, K int32
	var e, q, L, N, O, P, i, r, Q, R, S, s, T, U, V, W int64
	var X, Y, t, Z, aa, ab, u, ac, ad, ae, af, ag, ah, ai, v, aj int64
	var ak, w, al, am, an, ao, ap int64
	var x, j, aq, y, ar, as, at, au, av, aw, ax float64
	z = m.G0
	b = z - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn1428(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = base.I32_wrap_i64(q)
	if g != 33 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn1897(m, b+256, b+192)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	C = Fn3788(m, b+176, 26712, 6)
	a = m.M
	x = base.F64_convert_i32_s(C)
f:
	i = q & 4294967295
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(x, float64(0)) != 0 {
		goto c
	}
	if i != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto c
	}
g:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	f = h + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3440)))
	aq = *(*float64)(unsafe.Add(a, uint32(f)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn2482(m, b+240, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+240))
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
d:
	m.G0 = b + 2368
	return
a:
	return
e:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(g&-5)) & base.B2i32(g&-129 != 67))
	goto f
c:
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn774(m, b+304, l1, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 3
	Fn1512(m, b+288, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = o + base.I32_trunc_sat_f64_u(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = av
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(v)
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ax
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if p != 0 {
		goto j
	}
	J = Fn3776(m, 145968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn2021(m, b+240, b+16, 1063520, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto d
i:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn774(m, b+288, l1, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 3
	Fn1512(m, b+272, k)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = h + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = j
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = at
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Y)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if l != 0 {
		goto l
	}
	F = Fn3776(m, 145928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(F)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn2021(m, b+240, b+112, 1063448, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3440)))
	au = *(*float64)(unsafe.Add(a, uint32(f)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn2485(m, b+240, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto d
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto m
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto k
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, n, o, p, aa, ab, ac, q, r, s int32
	var ad, t, u, v, w, ae, x, y, z, A, B, af, ag, ah, ai int32
	var aj, ak, C, al, am, an, D, E, F, ao, ap, aq, ar, G, H, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, I int64
	var aO, c, J, h, K, d, L, i, N, e, O, j, P, g, f, Q float64
	var k, R, S, l, T float64
	U = m.G0
	b = U - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(V-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn3808(m, b+240, b+176, 146216, 1403144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = al
	if base.I32_wrap_i64(C) != 7 {
		goto d
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto c
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn3808(m, b+224, b+160, 146232, 1403216)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if F == 1 {
		n = l4
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn1524(m, b+224, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = b + 224
e:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	if p&4194048 == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn3808(m, b+208, b+128, 147208, 1403288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn3808(m, b+208, b+112, 140600, 1403360)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aw == 1 {
		q = b + 224
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn1524(m, b+208, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = b + 208
h:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if az == 1 {
		t = b + 240
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1524(m, b+192, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = b + 192
k:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	w = v & s
	if F == 1 {
		x = l4
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn1524(m, b+208, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = b + 208
n:
	g = base.F64_convert_i32_s(w)
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = w
		goto q
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto r
	}
	S = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), S)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto s
	}
	T = l
t:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
r:
	B = A
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(B | z)
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn1560(m, b+208, b+48, 147208, b+32, 1403432, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn285(m, b+208, l1, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2304
	return
a:
	return
u:
	Fn3696(m, 42, 84208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto v
	}
	J = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto w
	}
	K = h
x:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
v:
	p = o
	goto g
w:
	K = base.F64_add(h, J)
	goto x
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto y
	}
	L = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto z
	}
	N = i
A:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
y:
	s = r
	goto j
z:
	N = base.F64_add(i, L)
	goto A
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto B
	}
	O = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto C
	}
	P = j
D:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
B:
	v = u
	goto m
C:
	P = base.F64_add(j, O)
	goto D
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto E
	}
	Q = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto F
	}
	R = k
G:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
E:
	z = y
	goto p
F:
	R = base.F64_add(k, Q)
	goto G
s:
	T = base.F64_add(l, S)
	goto t
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, j, D, k, l, n, o, i, f, E, F, G, e int32
	var g, p, H, h, I, J, K, L, N, O int32
	var c, q, P, Q, R, S, T, U, d, r, V, W, X, s, Y, Z int64
	var aa, t, ab, ac, u, ad, ae, af, ag, ah, ai, aj, v, w, ak, al int64
	var am, an, ao, ap, x int64
	var aq, ar, y, z, as float64
	A = m.G0
	b = A - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(B-(b+480)) < 131073 {
		goto d
	}
	Fn1428(m, b+480)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if q != 7 {
		goto e
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto b
	}
e:
	j = base.I32_wrap_i64(q)
	if j == 6 {
		goto b
	}
	if j != 33 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	Fn1897(m, b+368, b+272)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	D = Fn3788(m, b+256, 26696, 8)
	a = m.M
	if D != 0 {
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[11]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if uint32(E) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = f + o
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(f)>>4)))) = uint8(n)
	e = f
h:
	g = k + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	Fn3770(m, e, p, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(e)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn1658(m, b+464, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = k + l1
	ar = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn2484(m, b+432, b+160, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(t+-1) {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+432))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2528
	return
a:
	return
g:
	G = Fn3698(m, o, n)
	a = m.M
	e = G
	goto h
c:
	as = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	Fn2493(m, b+304, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn3808(m, b+400, b+80, 84800, 1419416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn3808(m, b+384, b+64, 84816, 1419488)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = 4685890408918548480
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn2470(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	if t == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	J = Fn3682(m, b+128)
	a = m.M
	if J != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, k, d, F, G, H, I, o, J, f, p, K, q int32
	var L, N, O, r, s, t, l, g, P, Q, R, e, h, u, S, T int32
	var U, i, V, v, W, w, X, Y int32
	var c, x, Z, y, aa, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var z, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, A, j, ax int64
	var ay, az, B int64
	var aA, aB, aC, aD, aE float64
	C = m.G0
	b = C - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+416)) < 131073 {
		goto c
	}
	Fn1428(m, b+416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	d = k + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+912)))
	aA = *(*float64)(unsafe.Add(a, uint32(d)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn3808(m, b+384, b+240, 86928, 1162592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if G != 7 {
		goto d
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[19]))
	i = H
b:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	aE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aE
	V = 0
	v = Fn3676(m, V, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	w = v + W
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 892
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(v)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn2465(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2464
		return
	}
a:
	return
e:
	Fn3696(m, 42, 88960)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = *(*float64)(unsafe.Add(a, uint32(d)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aC
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn3808(m, b+352, b+224, 86928, 1162664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if n == 0 {
		goto e
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+352))
	o = base.I32_trunc_sat_f64_u(aD)
	if n != 7 {
		goto f
	}
	if o == 0 {
		goto e
	}
f:
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	p = Fn3676(m, J, 6)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	q = p + K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 891
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(p)
	if base.I32_wrap_i64(n) != 72 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(k+o)+12))
	if L == 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn3808(m, b+320, b+144, 84400, 1349936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn2465(m, b+288, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = f
	goto b
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	Fn3808(m, b+304, b+208, 84400, 1687760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn2465(m, b+288, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	s = 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[11]))))
	l = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	if uint32(P) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = g + t
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(s)
	e = g
j:
	h = k + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn3770(m, e, u, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1775(m, b+288, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = f
	goto b
i:
	R = Fn3698(m, t, s)
	a = m.M
	e = R
	goto j
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, k, B, C, D, f, E, F, G, H, I, J int32
	var e, l, K, L, N, c, O, P, n, Q, R, S, T, U, V, W int64
	var o, p, X, Y, Z, aa, ab, ac, g, ad, ae, q, af, ag, ah, ai int64
	var aj, ak, al, r int64
	var am, d, s, t, u, h, v, i, w, j float64
	x = m.G0
	b = x - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(y-(b+336)) < 131073 {
		goto d
	}
	Fn1428(m, b+336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	k = A + l1
	am = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	l = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	Fn2484(m, b+2384, b+240, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	if 1 < uint64(c+-1) {
		goto i
	}
	s = float64(0)
	if base.F64_gt(d, s)|base.F64_lt(d, s) == 1 {
		goto e
	}
	h = d
j:
	v = float64(0)
	if base.F64_gt(h, v)|base.F64_lt(h, v) == 1 {
		goto f
	}
b:
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i
	if 1 < uint64(g+-1) {
		goto k
	}
	w = float64(0)
	if base.F64_gt(i, w)|base.F64_lt(i, w) != 1 {
		goto c
	}
	j = float64(4)
g:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn81(m, b+2384, l1, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	T = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn3808(m, b+304, b+160, 84800, 1461968)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn3808(m, b+288, b+144, 84816, 1462040)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	p = 4686247475319668736
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn2470(m, b+2384, b+128, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	S = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	E = Fn3682(m, b+192)
	a = m.M
	if E == 0 {
		goto b
	}
	goto f
e:
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(n+-1) {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u) ^ 1
h:
	h = base.F64_convert_i32_u(f)
	goto j
i:
	if c == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	C = Fn3682(m, b+208)
	a = m.M
	if C == 0 {
		goto l
	}
	goto e
m:
	if base.B2i32(n == 0) != 0 {
		f = 1
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	D = Fn3682(m, b+176)
	a = m.M
	f = base.B2i32(D == 0)
	goto h
c:
	j = float64(0)
	goto g
k:
	if g == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	I = Fn3682(m, b+64)
	a = m.M
	if I == 0 {
		goto c
	}
	j = float64(4)
	goto g
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, d, w, e, x, y, f, z int32
	var g, A, B, C, D, E, F, G, H int32
	var I, J, h, K, L, N, O, P, Q, R, S, T, U, V, W, i int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, j, k, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var l int64
	var aB, aC, aD, c, n, aE float64
	o = m.G0
	b = o - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+432)) < 131073 {
		goto b
	}
	Fn1428(m, b+432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	Fn3808(m, b+416, b+336, 193528, 1419632)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l4))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	Fn299(m, b+416, l1, b+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	Fn293(m, b+400, l1, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	d = v + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aC
	w = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if w == u {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	e = 1
	Fn1560(m, b+368, b+288, 87488, b+272, 1419704, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn1560(m, b+368, b+256, 146016, b+240, 1419776, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l6)))
	f = base.I32_trunc_sat_f64_u(aD)
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if i == 0 {
		goto d
	}
	g = base.B2i32(f != 0)
e:
	c = base.F64_convert_i32_u((base.B2i32(i != 7) | g) & 1)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	n = float64(0)
	if base.F64_gt(c, n)|base.F64_lt(c, n) != 1 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn309(m, b+368, l1, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1560(m, b+368, b+208, 84320, b+192, 1419848, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn294(m, l5, l1, b+176, b+160, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if D != 7 {
		goto h
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto i
	}
h:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	k = 4685894532087152640
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn596(m, b+368, l1, b+128, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn300(m, b+368, l1, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn295(m, b+368, l1, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
k:
	m.G0 = b + 2480
	return
a:
	return
c:
	Fn3696(m, 42, 84208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f != 0 {
		g = e
		goto e
	}
	c = float64(0)
	goto f
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto k
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, d, w, e, x, f, y, g int32
	var z, A, B, C, D, E, F, G int32
	var H, I, h, J, K, L, N, O, P, Q, R, i, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, j, k, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, l int64
	var aw, ax, ay, c, n, az float64
	o = m.G0
	b = o - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+400)) < 131073 {
		goto b
	}
	Fn1428(m, b+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn3808(m, b+384, b+304, 193528, 1419920)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	h = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l4))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	Fn299(m, b+384, l1, b+288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn293(m, b+368, l1, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	d = v + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	ax = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ax
	w = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if w == u {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	e = 1
	Fn1560(m, b+336, b+256, 87488, b+240, 1419992, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	f = base.I32_trunc_sat_f64_u(ay)
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if i == 0 {
		goto d
	}
	g = base.B2i32(f != 0)
e:
	c = base.F64_convert_i32_u((base.B2i32(i != 7) | g) & 1)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = c
	n = float64(0)
	if base.F64_gt(c, n)|base.F64_lt(c, n) != 1 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn309(m, b+336, l1, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn1560(m, b+336, b+208, 84320, b+192, 1420064, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn294(m, l5, l1, b+176, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if C != 7 {
		goto h
	}
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(az) == 0 {
		goto i
	}
h:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = 4685895356720873472
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn596(m, b+336, l1, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn300(m, b+336, l1, b+80, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn295(m, b+336, l1, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
k:
	m.G0 = b + 2448
	return
a:
	return
c:
	Fn3696(m, 42, 84208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f != 0 {
		g = e
		goto e
	}
	c = float64(0)
	goto f
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto k
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, c, C, f, g, D, E, F, G, h, i, H int32
	var I, J, K int32
	var d, j, L, k, l, N, O, P, Q, n, R, S, T, o, U, V int64
	var W, p, X, e, Y, q, Z, aa, ab, ac, r, ad, ae, af, s, ag int64
	var ah, ai, aj, ak, t int64
	var al, u, v, am, an, ao, w, x, ap, aq, ar float64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+320)) < 131073 {
		goto f
	}
	Fn1428(m, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	c = B + l1
	al = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	Fn3808(m, b+288, b+208, 92576, 1531232)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*float64)(unsafe.Add(a, uint32(b)+288))
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if l != 1 {
		goto g
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(v, u) != 0 {
		goto e
	}
b:
	ao = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn3808(m, b+224, b+96, 92576, 1531304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if e != 1 {
		goto h
	}
	if q != 1 {
		goto c
	}
	if base.F64_eq(x, w) != 0 {
		goto d
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2368
	return
a:
	return
e:
	am = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = am
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn379(m, b+224, l1, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = an
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn379(m, b+224, l1, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	f = base.I32_wrap_i64(k)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto i
	}
	if f&-129 == 67 {
		goto j
	}
i:
	if g != f {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(u) {
		goto e
	}
	goto b
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	D = Fn3789(m, b+192, b+176)
	a = m.M
	if D == 0 {
		goto b
	}
	goto e
k:
	Fn3696(m, 42, 84208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn379(m, b+224, l1, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	aq = *(*float64)(unsafe.Add(a, uint32(c)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ar = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	if s == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1560(m, b+224, b+16, 91784, b, 1531376, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
h:
	h = base.I32_wrap_i64(q)
	i = base.I32_wrap_i64(e)
	if i&-129 != 67 {
		goto l
	}
	if h&-129 == 67 {
		goto m
	}
l:
	if i != h {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(w) {
		goto d
	}
	goto c
m:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	H = Fn3789(m, b+80, b+64)
	a = m.M
	if H == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, K, L, c, N, i, O, j, k, l, P, n, o int32
	var Q, R, S, T, U, V, p int32
	var q, W, X, r, f, Y, Z, aa, ab, ac, ad, s, ae, af, ag, ah int64
	var ai, t, aj, ak, al, am, an, u, ao, v, ap, w, aq, ar, x, y int64
	var z, A, B, e, C, g, D, as, d, E, h, F, at, au, av, aw float64
	var ax, ay, G, az float64
	H = m.G0
	b = H - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(I-(b+320)) < 131073 {
		goto c
	}
	Fn1428(m, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn3808(m, b+304, b+176, 146928, 1587104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+304))
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	c = L + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn3808(m, b+256, b+160, 92576, 1587176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = B
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(i) & 255
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if Z == 1 {
		j = b + 256
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn1524(m, b+208, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = b + 208
f:
	e = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
h:
	if i&255 == 1 {
		d = B
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn1524(m, b+192, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = as
i:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
k:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(o & l)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn380(m, b+208, l1, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = at
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn380(m, b+208, l1, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	if S != 7 {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto b
	}
	if base.I32_wrap_i64(r) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto d
	}
l:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	av = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn3808(m, b+208, b+16, 92576, 1587248)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	if base.I32_wrap_i64(v) != 7 {
		goto d
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto m
	}
d:
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = ax
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(w)
	if 2 < uint32(base.I32_wrap_i64(w)) {
		goto e
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2368
	return
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		k = 0
		goto n
	}
	C = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), C)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto o
	}
	D = g
p:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
n:
	l = k
	goto h
o:
	D = base.F64_add(g, C)
	goto p
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto q
	}
	E = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), E)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	F = h
s:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
q:
	o = n
	goto k
r:
	F = base.F64_add(h, E)
	goto s
e:
	Fn3725(m, l1)
	a = m.M
	goto b
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn3808(m, b+272, b, 148144, 1587320)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if V == 7 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
u:
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = az
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto b
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	ay = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = base.I32_trunc_sat_f64_u(ay)
	if p != 0 {
		goto v
	}
	G = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = G
	if p == 0 {
		goto b
	}
	goto u
v:
	G = float64(1)
	goto w
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, d, e, v, w, x, y, z, A, B, C int32
	var D int32
	var c, E, F, f, g, G, H, I, J, h, i, K, L, j, k, N int64
	var O, l, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var n int64
	var at, au, av, o, p float64
	q = m.G0
	b = q - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+432)) < 131073 {
		goto c
	}
	Fn1428(m, b+432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn430(m, b+368, b, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	d = u + l1
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(at) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	Fn1766(m, b+416, b+288, b+272)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	Fn1711(m, b+368, b+256, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	j = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = au
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto h
	}
	Fn3725(m, l1)
	a = m.M
h:
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	av = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = av
	if k != 6 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn1928(m, b+320, b+144)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(l+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn2465(m, b+368, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
l:
	m.G0 = b + 2480
	return
a:
	return
b:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	goto g
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn3808(m, b+384, b+224, 84024, 1681928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn2470(m, b+368, b+208, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn3808(m, b+400, b+112, 84024, 1258856)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn2470(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
j:
	if l == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	x = Fn3682(m, b+128)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto l
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, j, k, H, I, J, K, L, N, l, n, O, P, o, f int32
	var g, c, p, Q, R, q, S, r, T, s, t, u, U, v, V, W int32
	var X, Y, Z, aa, ab, ac, w, x, h, y, z, ad, i, ae int32
	var d, af, ag, ah, ai, aj, ak, A, B, al, am, C, D, e, E, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, F int64
	var aL float64
	_, _, _, _, _ = N, P, Q, W, Y
	G = m.G0
	b = G - 2464
	m.G0 = b
	j = -1
	k = 0
g:
	if j == 1 {
		u = k
		goto b
	}
	if 33030144 <= uint32(b+416) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+416)) < 131073 {
		goto c
	}
	Fn1428(m, b+416)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn3808(m, b+384, b+216, 87728, 1304576)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn3808(m, b+304, b+200, 158616, 1304648)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn3808(m, b+288, b+184, 146200, 1304720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	if l < O {
		r = n
		goto d
	}
	P = 0
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	if o <= f {
		p = f
		goto h
	}
	g = f
i:
	if g != 0 {
		goto j
	}
	c = 8
k:
	if c < o {
		g = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	p = c
h:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	q = Fn1424(m, R, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = q
	if q != 0 {
		goto l
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2464
	return
e:
	goto m
a:
	ac = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if u != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	v = U + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	aL = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aL
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn467(m, b+256, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = X + -1
	goto e
d:
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	s = T + r*164 + -164
	t = b + 236
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto b
l:
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	r = S
	goto d
j:
	c = g << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = Z + -1
	ay = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn3808(m, b+336, b+168, 5712, 1305368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn1394(m, b+240, l1, b+152, b+136, b+120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
n:
	w = int32(aK)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 236
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad == y {
		goto r
	}
	i = 0
s:
	if i != 0 {
		goto t
	}
	Fn21(m, h, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = i
	k = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = z
	goto s
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, l, n, j, h, P, Q, R, S, d, T, i, o int32
	var p, U, q, V, r, s, W, X, Y, Z, aa, ab, t, ac, ad, ae int32
	var g, af, u, v, ag, w, ah, ai, aj, x, ak, y, al, am, an, ao int32
	var e, z, ap, aq, ar, A, B, as, at, C, f, D, E, F, k, au int64
	var G, av, aw, ax, ay, az, H, I, c, aA, aB, aC, aD, aE, J int64
	var aF, aG, K, aH, aI, aJ float64
	L = m.G0
	b = L - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(N-(b+480)) < 131073 {
		goto b
	}
	Fn1428(m, b+480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[11]))))
	j = l * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if uint32(P) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = h + n
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(h)>>4)))) = uint8(R)
	d = h
e:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(T+d))) = l1
	i = d + 32
	o = 0
f:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	q = U + i
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = z
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	r = V + i
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = z
	s = o + 2
	if 2 != s {
		i = i + 32
		o = s
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(W+d)+4)) = 2
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if X != 72 {
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = *(*float64)(unsafe.Add(a, uint32(l4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(aF))))
	t = Y
	K = base.F64_convert_i32_u(aa)
h:
	if t != 0 {
		goto i
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto j
	}
i:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn2472(m, b+464, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	E = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn2096(m, b+448, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	g = ae + d
	aH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aH
	F = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto k
	}
	Fn3725(m, d)
	a = m.M
k:
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto l
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto c
	}
l:
	af = 0
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	v = Fn3676(m, af, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	w = v + ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = u + 1143
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(v)
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn2492(m, b+336, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn466(m, b+336, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aJ
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto m
	}
	Fn3725(m, d)
	a = m.M
m:
	aj = 0
	x = Fn3676(m, aj, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	y = x + ak
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = u + 1144
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(x)
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn467(m, b+336, al, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto n
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
o:
	m.G0 = b + 2528
	return
a:
	return
d:
	S = Fn3698(m, n, 37)
	a = m.M
	d = S
	goto e
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn2466(m, b+432, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	t = base.B2i32(ar != 1)
	K = aG
	goto h
c:
	Fn3696(m, 42, 88960)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto o
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, W, b, A, p, q, r, B, X, Y, Z, aa, k, l, n, h int32
	var ab, ac, C, D, ad, ae, E, s, t, i, F, af, ag, G, ah, H int32
	var ai, I, J, c, d, e, K, aj, ak, al, am, L, an, ao, ap, u int32
	var v, w, aq, N, O, x, P, Q, ar, y, as, at, au, av int32
	var z, f, g, aw, ax float64
	var R, o, ay, az, aA, aB, S, T, aC, aD, U, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, V, aN, aO int64
	_, _, _ = ae, af, al
	j = 0
	W = m.G0
	b = W - 2240
	m.G0 = b
	A = -1
	p = j
	z = float64(0)
	q = j
	r = j
	B = j
j:
	if A == 1 {
		c = p
		g = z
		d = q
		e = r
		K = B
		goto d
	}
	if 33030144 <= uint32(b+160) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(X-(b+160)) < 131073 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = r
	Fn1428(m, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	k = aa + l1
	l = k + 144
	n = k + 136
	f = *(*float64)(unsafe.Add(a, uint32(k)+136))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	if h != 1 {
		goto k
	}
	if base.F64_eq(f, float64(3)) != 0 {
		goto f
	}
	if base.F64_eq(f, float64(1)) != 0 {
		goto f
	}
	if base.F64_ne(f, float64(2)) != 0 {
		goto c
	}
f:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(n))) = 4613937818241073152
c:
	ac = 0
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	if C < ad {
		H = D
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = n
	ae = 0
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	if E <= s {
		F = s
		goto l
	}
	t = s
m:
	if t != 0 {
		goto n
	}
	i = 8
o:
	if i < E {
		t = i
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = i
	F = i
l:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	G = Fn1424(m, ag, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = G
	if G != 0 {
		goto p
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 2240
	return
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto a
r:
	if U == 0 {
		goto s
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto a
b:
	aq = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aq == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
d:
	if K != 0 {
		goto v
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn2476(m, b+120, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[38]))
	L = ak
w:
	*(*float64)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, _consts[38])) = L + -1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	if uint32(c&255) < 3 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	Fn3725(m, l1)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if an != 1 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn3694(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(h) < 3 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = n
	Fn3725(m, l1)
	a = m.M
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	I = ai + H*164 + -164
	J = b + 84
	if J == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	c = h
	g = f
	d = l
	e = n
	K = 0
	goto d
p:
	ah = *(*int32)(unsafe.Add(a, _consts[38]))
	H = ah
	goto g
n:
	i = t << 1
	goto o
z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	S = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	L = am
	goto w
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ap != 2 {
		goto r
	}
	if U == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto h
	}
	if v&2147483519 == 67 {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0) != 0 {
		w = u
		goto A
	}
h:
	w = b + 16
A:
	aI = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto a
t:
	N = int32(aK)
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	x = *(*int32)(unsafe.Add(a, uint32(N)))
	P = b + 84
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q == 0 {
		goto i
	}
	if P == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == P {
		goto B
	}
	y = 0
C:
	if y != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)+2236))
		at = *(*int32)(unsafe.Add(a, uint32(b)+2232))
		au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2231)))
		ax = *(*float64)(unsafe.Add(a, uint32(b)+2216))
		A = y
		p = au
		z = ax
		q = at
		r = as
		B = O
		goto j
	}
	Fn21(m, x, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	y = Q
	goto C
s:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto a
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, o, p, i, e, N, O, P, Q, c, R, f int32
	var q, r, S, s, T, t, u, U, d, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, v, ak, w int32
	var g, x, y, z, al, am, j, an, ao, ap, aq, ar, as, k, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, A, aD, B, aE, aF, aG, aH, aI int64
	var aJ, C, aK, aL, aM, aN, aO, l int64
	var aP, aQ, D, E, aR, F, aS, h, G, aT, H, aU, n float64
	I = m.G0
	b = I - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(J-(b+240)) < 131073 {
		goto d
	}
	Fn1428(m, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[11]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if uint32(N) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = e + p
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	P = 37
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(e)>>4)))) = uint8(P)
	c = e
k:
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(R+c))) = l1
	f = c + 32
	q = 0
l:
	r = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	s = S + f
	*(*uint8)(unsafe.Add(a, uint32(s+-16))) = uint8(r)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s+-24))) = x
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	t = T + f
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(t+-8))) = x
	u = q + 2
	if 2 != u {
		f = f + 32
		q = u
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(U+c)+4)) = 2
	d = L + c
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aP
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto m
	}
	Fn3725(m, c)
	a = m.M
m:
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aQ
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto n
	}
	Fn3725(m, c)
	a = m.M
n:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn3808(m, b+224, b+192, 209576, 1515320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	if 1 < uint64(j+-1) {
		goto o
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+224))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = aS
p:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h
	if 1 < uint64(k+-1) {
		goto q
	}
	G = float64(0)
	if base.F64_gt(h, G)|base.F64_lt(h, G) == 1 {
		goto g
	}
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn3808(m, b+2288, b+80, 90096, 1515536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = B
	if A != B {
		goto r
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(aT, float64(0)) == 0 {
		goto h
	}
c:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	v = Fn3676(m, ai, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	w = v + ak
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1058
	l = 6
	n = base.F64_convert_i32_u(v)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2304
	return
a:
	return
j:
	Q = Fn3698(m, p, 37)
	a = m.M
	c = Q
	goto k
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn3808(m, b+2288, b+160, 90096, 1515392)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	as = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	F = base.F64_convert_i32_u(base.B2i32(as == 1) & base.F64_eq(aR, float64(0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
	h = F
	goto p
o:
	if j == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	W = Fn3682(m, b+176)
	a = m.M
	if W == 0 {
		goto f
	}
	goto e
g:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn3808(m, b+208, b+128, 209576, 1515464)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn642(m, b+2288, aa, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	if k == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Y = Fn3682(m, b+144)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto g
h:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn3808(m, l0, b+32, 209592, 1515608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = C
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aK != C {
		goto s
	}
	H = float64(0)
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(aU, H) != 0 {
		goto c
	}
	l = 7
	n = H
	goto i
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	ad = Fn3802(m, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto c
	}
	goto h
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	ag = Fn3802(m, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto c
	}
	l = 7
	n = float64(0)
	goto i
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, c, e, F, n, G, H, o, g, I, J, K, L int32
	var p, N, O, P, q, Q, R, r, S, T, U, V int32
	var d, s, W, h, X, Y, i, Z, aa, ab, ac, ad, t, ae, j, af int64
	var ag, u, ah, ai, v, w, x, aj, ak, f, al, am, an, ao, y int64
	var ap, k, z, A, aq, l, B, ar, as, at float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+320)) < 131073 {
		goto d
	}
	Fn1428(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	e = c + l1
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	n = c + F
	ap = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn3808(m, b+2368, b+176, 209576, 1515752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = k
	if 1 < uint64(h+-1) {
		goto g
	}
	z = float64(0)
	if base.F64_gt(k, z)|base.F64_lt(k, z) == 1 {
		goto e
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	p = c + L
	aq = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aq
	t = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn3808(m, b+2368, b+96, 209680, 1515896)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = l
	if 1 < uint64(j+-1) {
		goto h
	}
	B = float64(0)
	if base.F64_gt(l, B)|base.F64_lt(l, B) == 1 {
		goto f
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
j:
	m.G0 = b + 2384
	return
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = c + o
	A = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(o)
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	Fn3808(m, b+240, b+144, 209576, 1515824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn642(m, b+2368, J, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	if h == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	H = Fn3682(m, b+160)
	a = m.M
	if H == 0 {
		goto b
	}
	goto e
k:
	Fn3696(m, 42, 84208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	q = c + P
	ar = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ar
	u = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn3808(m, b+2368, b+64, 209680, 1515968)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	as = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	r = c + R
	v = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	at = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = at
	if v == 0 {
		goto k
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1560(m, b+2368, b+48, 209680, b+32, 1516040, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn2476(m, b+2368, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
h:
	if j == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	O = Fn3682(m, b+80)
	a = m.M
	if O == 0 {
		goto c
	}
	goto f
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto j
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I int32
	var c, J, K, L, N, O, P, Q, R, h, S, T, U, V, e, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al int64
	var am, an, ao, i, j, ap, aq, ar, as, d, at, au, k int64
	var av, aw, l, n, g, o, p, q float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+336)) < 131073 {
		goto e
	}
	Fn1428(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn3808(m, b+2384, b+240, 90096, 1508768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if L != 1 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(av, float64(0)) != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn3808(m, b+2384, b+224, 209592, 1508840)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if P != 1 {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto c
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn3808(m, b+320, b+208, 209624, 1508912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(h+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2400
	return
a:
	return
j:
	Fn3696(m, 42, 84208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn3808(m, b+2384, b+176, 209576, 1508984)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = g
	if 1 < uint64(e+-1) {
		goto k
	}
	o = float64(0)
	if base.F64_gt(g, o)|base.F64_lt(g, o) == 1 {
		goto f
	}
g:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn3808(m, b+2384, b+96, 209680, 1511144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	if 1 < uint64(f+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
	goto b
i:
	if h == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	x = Fn3682(m, b+192)
	a = m.M
	if x != 0 {
		goto b
	}
	goto c
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn3808(m, b+304, b+144, 209576, 1511072)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn642(m, b+2384, l1, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	if e == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	z = Fn3682(m, b+160)
	a = m.M
	if z == 0 {
		goto g
	}
	goto f
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn3808(m, b+304, b+64, 209680, 1511216)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto j
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn1560(m, b+288, b+48, 209680, b+32, 1511288, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	at = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn2476(m, b+288, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	if f == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	D = Fn3682(m, b+80)
	a = m.M
	if D == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, h, c, k, C, D, E, F, f, G, l, H, I int32
	var J, K, L, N int32
	var d, n, o, O, g, P, Q, p, R, i, S, T, U, q, V, W int64
	var X, r, s, Y, Z, aa, ab, t, ac, ad, ae, af, ag, ah, u int64
	var v, ai, e, w, aj, x, j, y, ak, al, am float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+288)) < 131073 {
		goto c
	}
	Fn1428(m, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	c = h + l1
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	k = base.I32_wrap_i64(n)
	if uint32(k) < 3 {
		goto g
	}
	Fn3725(m, l1)
	a = m.M
g:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn3808(m, b+2336, b+160, 368, 1118744)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	if 1 < uint64(g+-1) {
		goto h
	}
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) == 1 {
		j = e
		goto i
	}
d:
	aj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn3808(m, b+240, b+128, 85752, 1118816)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = x
	if 1 < uint64(i+-1) {
		goto j
	}
	j = x
i:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) != 1 {
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
l:
	m.G0 = b + 2352
	return
a:
	return
m:
	Fn3696(m, 42, 84208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn1512(m, b+224, 2)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = h + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = v
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if l != 0 {
		goto n
	}
	H = Fn3776(m, 94104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn2021(m, b+2336, b+96, 1056824, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1779(m, b+2336, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = am
	if t == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1560(m, b+2336, b+16, 85752, b, 1118888, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	F = Fn3682(m, b+112)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
j:
	if i == 0 {
		goto b
	}
	goto f
h:
	if g == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	D = Fn3682(m, b+144)
	a = m.M
	if D == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto o
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto l
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, X, b, w, k, l, n, x, Y, Z, y, aa, d, z, ab, A int32
	var B, C, D, ac, ad, E, o, p, h, F, ae, af, G, ag, H, ah int32
	var I, J, e, c, f, K, ai, aj, ak, al, L, am, an, ao, q, r int32
	var s, ap, N, O, t, P, Q, aq, u, ar, as, at, au int32
	var v, R, g, av, aw float64
	var S, j, ax, ay, az, aA, aB, aC, aD, aE, T, U, aF, aG, V, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, W, aQ, aR int64
	_, _, _ = ad, ae, ak
	i = 0
	X = m.G0
	b = X - 2272
	m.G0 = b
	w = -1
	k = i
	l = i
	v = float64(0)
	n = i
	x = i
h:
	if w == 1 {
		e = k
		c = l
		g = v
		f = n
		K = x
		goto c
	}
	if 33030144 <= uint32(b+192) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y-(b+192)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = n
	Fn1428(m, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	d = aa + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+960)))
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+960)) = uint8(ab)
	R = *(*float64)(unsafe.Add(a, uint32(d)+952))
	*(*int64)(unsafe.Add(a, uint32(d)+952)) = 4607182418800017408
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	C = d + 960
	D = d + 952
	ac = *(*int32)(unsafe.Add(a, _consts[39]))
	if A < ac {
		H = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = D
	ad = 0
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if E <= o {
		F = o
		goto i
	}
	p = o
j:
	if p != 0 {
		goto k
	}
	h = 8
l:
	if h < E {
		p = h
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = h
	F = h
i:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[40]))
	G = Fn1424(m, af, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = G
	if G != 0 {
		goto m
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 2272
	return
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto a
o:
	if V == 0 {
		goto p
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto a
b:
	ap = int32(m.ExcTag)
	aN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if K != 0 {
		goto s
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = f
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn2470(m, b+152, b+96, b+80, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	aj = *(*int32)(unsafe.Add(a, _consts[38]))
	L = aj
t:
	*(*float64)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, _consts[38])) = L + -1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	if uint32(c&255) < 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = f
	Fn3725(m, l1)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if am != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = f
	aF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn3694(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	I = ah + H*164 + -164
	J = b + 116
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	e = C
	c = z
	g = R
	f = D
	K = 0
	goto c
m:
	ag = *(*int32)(unsafe.Add(a, _consts[38]))
	H = ag
	goto e
k:
	h = p << 1
	goto l
w:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[38]))
	T = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	L = al
	goto t
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ao != 2 {
		goto o
	}
	if V == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2251)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = f
	aH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	q = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto f
	}
	if r&2147483519 == 67 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(av) != 0) != 0 {
		s = q
		goto x
	}
f:
	s = b + 16
x:
	aL = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto a
q:
	N = int32(aN)
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	P = b + 116
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q == 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if aq == P {
		goto y
	}
	u = 0
z:
	if u != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2268))
		aw = *(*float64)(unsafe.Add(a, uint32(b)+2256))
		as = *(*int32)(unsafe.Add(a, uint32(b)+2252))
		at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2251)))
		w = u
		k = as
		l = at
		v = aw
		n = ar
		x = O
		goto h
	}
	Fn21(m, t, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = Q
	goto z
p:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto a
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, s, c, d, I, e, h, J, t, u, v, K, L int32
	var N, O, P, w, Q, R, S, T, i, U, j, k, l int32
	var f, V, W, X, Y, n, o, p, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, x, ak, al, am, q, an, ao, ap, aq, ar, as, at, y int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, z, A, aG, r, B, C, D, E, g, aH float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+336)) < 131073 {
		goto c
	}
	Fn1428(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 7 {
		goto j
	}
	d = s
k:
	if d == 0 {
		e = s
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
l:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[47])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + J
	u = h & 65535
	v = u << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	aF = *(*float64)(unsafe.Add(a, uint32(t+v+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aF
m:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn3808(m, b+256, b+208, 134840, 1138040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	if 1 < uint64(p+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	w = c + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2320)))
	aG = *(*float64)(unsafe.Add(a, uint32(w)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn2472(m, b+256, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = q
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	if 1 < uint64(q+-1) {
		goto o
	}
	r = float64(0)
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(B, r)|base.F64_lt(B, r) == 1 {
		goto g
	}
	g = r
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = g
p:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	aH = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0) != 0 {
		l = j
		goto r
	}
h:
	l = b
r:
	aA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
s:
	m.G0 = b + 2384
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(aE)
	goto k
d:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Fn1555(m, b+256, b+224, 134520, 1137968)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn3808(m, b+272, b+176, 134840, 1138112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn2465(m, b+288, b+160, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	if p == 0 {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	N = Fn3682(m, b+192)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn2472(m, b+240, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(y+-1) {
		goto t
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = float64(0)
	i = base.F64_gt(D, E) | base.F64_lt(D, E)
i:
	g = base.F64_convert_i32_s(i)
	goto b
o:
	C = float64(0)
	if q == 0 {
		g = C
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	R = Fn3682(m, b+80)
	a = m.M
	if R == 0 {
		g = C
		goto b
	}
	goto g
t:
	if base.B2i32(y == 0) != 0 {
		i = 0
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	T = Fn3682(m, b+32)
	a = m.M
	i = T
	goto i
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto s
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, d, A, B, h, l, e, f, C, g, i, D, n int32
	var o, p, E, q, F, G, H, I, J int32
	var r, j, K, L, N, O, P, Q, R, S, T, U, V, W, X, k int64
	var Y, s, t, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, u int64
	var c, v, w, al, am int64
	var an, ao, ap float64
	x = m.G0
	b = x - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(y-(b+448)) < 131073 {
		goto c
	}
	Fn1428(m, b+448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = base.I32_wrap_i64(j)
	if d != 33 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	Fn1897(m, b+400, b+256)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	A = Fn3788(m, b+240, 26712, 6)
	a = m.M
	if A != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn1897(m, b+384, b+224)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	B = Fn3788(m, b+208, 26696, 8)
	a = m.M
	h = base.B2i32(B == 0)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	if j == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	if j != 7 {
		goto d
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto d
	}
b:
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 7 {
		goto h
	}
	f = l
i:
	if f == 0 {
		g = l
		goto j
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = C
j:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	n = e + D
	o = i & 65535
	p = o << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	k = U
	q = n + p + i&65528 + 8
k:
	ap = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn3808(m, b+416, b+96, 86160, 1093112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	t = 4680651785768009728
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn2508(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
m:
	m.G0 = b + 2496
	return
a:
	return
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	v = 4680667728686612480
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	Fn1510(m, b+368, b+192, b+176, b+160, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn3694(m, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(d&-5) < 3 {
		goto n
	}
	if d&-129 != 67 {
		goto b
	}
n:
	h = base.B2i32(d != 6)
	goto g
h:
	f = base.I32_trunc_sat_f64_u(ao)
	goto i
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn1555(m, b+288, b+112, 86272, 1093040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	k = X
	q = b + 288
	goto k
l:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto m
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, b, aq, ar, as, v, i, k, at, c, w, au, x, l, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, y, aF, n, z, A, aG, B, aH int32
	var o, C, D, aI, E, aJ, p, F, G, aK, H, aL, q, I, J, aM int32
	var aN int32
	var j, K, aO, L, h, N, O, P, Q, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, R, S, T, U, V, r, W, X, Y, Z, aa, s, ab, ac, ad int64
	var ae, af, t, ag, ah, ai, aj, ak, u, al, am, aX, aY int64
	var aZ, a0, a1, an, ao, d, e, f, g float64
	ap = m.G0
	b = ap - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aq-(b+240)) < 131073 {
		goto g
	}
	Fn1428(m, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	v = as + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(v)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aZ
	K = int64(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	i = b + 176
	k = b + 112
	at = m.G0
	c = at - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w == 6 {
		goto s
	}
	if w != 33 {
		goto t
	}
	au = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = *(*float64)(unsafe.Add(a, uint32(k)))
	l = x + base.I32_trunc_sat_f64_u(a0)
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av == au {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aw != 0 {
		goto v
	}
u:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
b:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	Fn1892(m, i, c)
	a = m.M
h:
	m.G0 = c + 48
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(Q+-1) {
		goto w
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+176))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto i
	}
j:
	Fn3696(m, 42, 84456)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = *(*float64)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(a1))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[49]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aA)>>4) & 1)
	goto h
t:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = *(*int64)(unsafe.Add(a, uint32(x+ax)))
	if h == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn3677(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
i:
	Fn1512(m, b+208, 32)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	Fn3808(m, b+192, b+80, 376, 1362248)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1787(m, b+160, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto y
	}
	U = T
z:
	r = U
k:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	Y = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Y) {
		goto B
	}
	Z = Y
C:
	s = Z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto e
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	ad = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ad) {
		goto E
	}
	ae = ad
F:
	t = ae
m:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	ai = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ai) {
		goto H
	}
	aj = ai
I:
	u = aj
n:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	aX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn2514(m, l0, b+32, b+16, b, 4, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.G0 = b + 2288
	return
w:
	if Q == 0 {
		goto j
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aB = Fn3682(m, b+96)
	a = m.M
	if aB == 0 {
		goto j
	}
	goto i
c:
	r = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
x:
	if base.F64_ge(d, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
K:
	r = base.I64_extend_i32_u(A) | -2212217395085312
	goto k
y:
	U = 9221120237041090560
	goto z
o:
	aE = 0
	y = Fn3676(m, aE, 4)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	n = y + aF
	V = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(V) < 4294967296 {
		goto L
	}
	z = 2
M:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	A = y
	goto K
L:
	z = 1
	goto M
d:
	s = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
O:
	s = base.I64_extend_i32_u(D) | -2212217395085312
	goto l
B:
	Z = 9221120237041090560
	goto C
p:
	aG = 0
	B = Fn3676(m, aG, 4)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	o = B + aH
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(aa) < 4294967296 {
		goto P
	}
	C = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	D = B
	goto O
P:
	C = 1
	goto Q
e:
	t = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
D:
	if base.F64_ge(f, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
S:
	t = base.I64_extend_i32_u(G) | -2212217395085312
	goto m
E:
	ae = 9221120237041090560
	goto F
q:
	aI = 0
	E = Fn3676(m, aI, 4)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	p = E + aJ
	af = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(af) < 4294967296 {
		goto T
	}
	F = 2
U:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	G = E
	goto S
T:
	F = 1
	goto U
f:
	u = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
G:
	if base.F64_ge(g, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
V:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
W:
	u = base.I64_extend_i32_u(J) | -2212217395085312
	goto n
H:
	aj = 9221120237041090560
	goto I
r:
	aK = 0
	H = Fn3676(m, aK, 4)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	q = H + aL
	ak = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(g, float64(0))
	if uint64(ak) < 4294967296 {
		goto X
	}
	I = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	J = H
	goto W
X:
	I = 1
	goto Y
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, i, j, h, f, G, H, I int32
	var J, e, K, k, g, l, L, N, O, P, Q, R, n, o, c, S int32
	var p, T, U, V, W, X, Y int32
	var d, Z, aa, ab, ac, ad, q, ae, af, r, s, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, t, aw, ax, u, ay int64
	var v, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, w, x, aK, aL float64
	y = m.G0
	b = y - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+352)) < 131073 {
		goto b
	}
	Fn1428(m, b+352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn3808(m, b+336, b+224, 91744, 1370096)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if C != 7 {
		goto c
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto d
	}
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn3808(m, b+320, b+208, 91744, 1370168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = ad
	w = aJ
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn3808(m, b+304, b+192, 88760, 1370240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn1153(m, b+272, l1, b+176, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l3))) = an
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn1560(m, b+272, b+112, 147208, b+96, 1370312, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn3808(m, b+272, b+80, 95968, 1370384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	x = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn3808(m, b+272, b+64, 95992, 1370456)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	aK = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = 3
	Fn1512(m, b+288, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = o + base.I32_trunc_sat_f64_u(aL)
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if p != 0 {
		goto g
	}
	T = Fn3776(m, 182584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(T)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn2021(m, b+272, b+48, 1070360, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if V == 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn1560(m, b+272, b+16, 146200, b, 1370528, 1)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aH
		m.G0 = b + 2400
		return
	}
a:
	return
d:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[11]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if uint32(G) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))) = f + j
	H = *(*int32)(unsafe.Add(a, _consts[14]))
	I = 72
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(f)>>4)))) = uint8(I)
	e = f
k:
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	g = k + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	l = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(F+e))) = 0
	q = 72
	w = base.F64_convert_i32_u(e)
	goto e
j:
	J = Fn3698(m, j, 72)
	a = m.M
	e = J
	goto k
i:
	Fn3696(m, 42, 84208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto h
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C int32
	var c, D, E, F, G, H, I, J, K, L, N, O, P, d, e, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, f, ai, aj, ak, al, am, an, g int64
	var ao, ap, aq, h, i float64
	j = m.G0
	a = j - 4464
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+320)) < 131073 {
		goto d
	}
	Fn1428(m, a+320)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	Fn3808(m, a+2416, a+272, 87488, 1230848)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if F != 1 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.F64_eq(ao, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = H
	Fn3808(m, a+2416, a+256, 87488, 1230920)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if I != 1 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.F64_ne(ap, float64(31)) != 0 {
		goto b
	}
h:
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	Fn299(m, a+304, l1, a+240)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	Fn287(m, a+2416, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	if 33030144 <= uint32(a+2416) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(r-(a+2416)) < 131073 {
		goto e
	}
	Fn1428(m, a+2416)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = T
	Fn1209(m, a+2368, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	Fn471(m, a+288, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if v != 7 {
		goto i
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto j
	}
i:
	W = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	Fn300(m, a+2416, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	if 33030144 <= uint32(a+2416) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(x-(a+2416)) < 131073 {
		goto f
	}
	Fn1428(m, a+2416)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	Fn1183(m, a+2400, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	Fn3808(m, a+2400, a+48, 146928, 1222424)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(f+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 4464
	return
a:
	return
c:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn1183(m, a+2384, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aj
	B = Fn3682(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, l, n, f, o, D, E, F, G, H, I, p int32
	var d, J, K, L, q, N, O, P int32
	var g, Q, R, r, S, T, s, t, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, u, e, ak, i, v, al, am, j int64
	var an, ao, ap, aq, h, ar, as int64
	var w, c, x, at, y, au, k float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+272)) < 131073 {
		goto d
	}
	Fn1428(m, b+272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn3808(m, b+2336, b+192, 155704, 1399184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l1))) = w
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_trunc_sat_f64_u(w)
	f = l + n
	o = base.I32_wrap_i64(r)
	c = float64(0)
j:
	if o == 72 {
		goto k
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn2466(m, b+2336, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = x
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = t
	if s != t {
		goto l
	}
	if base.F64_lt(c, x) != 0 {
		goto e
	}
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2352
	return
a:
	return
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2476(m, b+2336, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
n:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(J) <= uint32(d) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(K) <= uint32(d) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+L+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	j = 1
	k = base.F64_reinterpret_i64(e)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c, base.F64_convert_i32_u(I)) != 0 {
		goto m
	}
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if o&-129 != 67 {
		goto p
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn1680(m, b+2336, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	goto b
l:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	E = Fn3802(m, b+160, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto f
	}
	goto e
p:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn2472(m, b+2336, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto q
	}
	p = 0
r:
	d = p
	goto n
q:
	p = -1
	goto r
h:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn2472(m, b+240, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(n)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn2158(m, b+2336, b+32, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	j = am
	k = au
	goto i
o:
	if e&4398046511104 == 0 {
		goto s
	}
	q = b + 2336
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	at = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	i = ak
	y = at
t:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		k = y
		goto i
	}
	goto c
s:
	i = int64(uint64(e)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto t
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, f, g, h, E, F, G, H, I, q, J int32
	var K, L, N, O, P, Q, R, i, j, k, S, l, n, o int32
	var T, U, V, r, W, X, Y, Z, aa, ab, ac, ad, ae, af, p, s int64
	var c, ag, ah, ai, aj, ak, al, t, u, d, am, an, ao, ap, aq, ar int64
	var v, w, x, y, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var e, aE, aF, aG, aH, aI, aJ, aK float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+400)) < 131073 {
		goto d
	}
	Fn1428(m, b+400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn3808(m, b+368, b+272, 87488, 1451888)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	if r != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(e, float64(5))&base.F64_ne(e, float64(26))&base.F64_ne(e, float64(27))&base.F64_ne(e, float64(6)) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	f = b + 256
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0) != 0 {
		h = f
		goto k
	}
f:
	h = b + 240
k:
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
b:
	m.G0 = b + 2448
	return
a:
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn3808(m, b+352, b+224, 145080, 1451960)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l5))) = s
	if base.I32_wrap_i64(p) != 7 {
		goto l
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto g
	}
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	H = Fn3676(m, F, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	q = H + I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 196
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn1276(m, b+384, b+208, l2, b+192, b+176, b+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if K != 7 {
		goto c
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn3808(m, b+304, b+144, 148128, 1452032)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l5))) = u
m:
	N = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if N != 7 {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto g
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn1276(m, b+384, b+128, l2, b+112, b+96, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if P != 7 {
		goto c
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn3808(m, b+304, b+32, 148128, 1452032)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l5))) = w
	goto m
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	l = b + 64
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto h
	}
	if n&2147483519 == 67 {
		goto h
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		o = l
		goto p
	}
h:
	o = b + 48
p:
	aA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto q
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto i
	}
	if j&2147483519 == 67 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != 0) != 0 {
		k = i
		goto r
	}
i:
	k = b
r:
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto b
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	d = m.G0
	b = d - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e-(b+400)) < 131073 {
		goto b
	}
	Fn1428(m, b+400)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn3808(m, b+384, b+288, 87728, 1364120)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	Fn3808(m, b+352, b+272, 88760, 1364192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	Fn3808(m, b+336, b+256, 86232, 1364264)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	Fn3808(m, b+320, b+240, 89032, 1364336)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn1369(m, b+304, l1, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = V
	c = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn3808(m, b+368, b+128, 89032, 1364408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if n == 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn1560(m, b+304, b+112, 144488, b+96, 1364480, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn3808(m, b+304, b+80, 89456, 1364552)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	q = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if q == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1560(m, b+304, b+64, 89456, b+48, 1364624, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn3808(m, b+304, b+32, 89520, 1364696)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	t = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if t == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn1560(m, b+304, b+16, 89520, b, 1364768, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aC
		m.G0 = b + 2448
		return
	}
a:
	return
e:
	Fn3696(m, 42, 84208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, l, n, N, O, P, o, p, Q, R, q, g, h, d, r int32
	var S, T, s, U, t, V, u, v, w, W, x, X, Y, Z, aa, ab int32
	var ac, ad, e, ae, af, y, ag, ah, c, ai, aj, ak, al, z, A, i int32
	var B, C, am, j, an int32
	var D, f, E, ao, ap, aq, F, G, ar, as, at, au, H, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, I, aF, aG, aH, aI int64
	var aJ, k, J, K, aK, aL float64
	_, _, _, _, _, _ = P, R, S, Y, aa, ac
	L = m.G0
	b = L - 2384
	m.G0 = b
	l = -1
	n = 0
h:
	if l == 1 {
		w = n
		goto c
	}
	if 33030144 <= uint32(b+336) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(N-(b+336)) < 131073 {
		goto d
	}
	Fn1428(m, b+336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = 0
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = p
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	if o < Q {
		t = p
		goto e
	}
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if q <= g {
		r = g
		goto i
	}
	h = g
j:
	if h != 0 {
		goto k
	}
	d = 8
l:
	if d < q {
		h = d
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	r = d
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	s = Fn1424(m, T, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = s
	if s != 0 {
		goto m
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto n
f:
	goto o
a:
	al = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if al == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if w != 0 {
		goto r
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	x = W + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	aJ = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn2465(m, l0, b+40, b+24, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = Z + -1
	m.G0 = b + 2384
	return
e:
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	u = V + t*164 + -164
	v = b + 204
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto c
m:
	U = *(*int32)(unsafe.Add(a, _consts[38]))
	t = U
	goto e
k:
	d = h << 1
	goto l
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = ab + -1
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	ar = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	ac = 8
	as = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	at = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	ad = Fn3806(m, b+184, b+168)
	a = m.M
	if ad != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	e = base.I32_wrap_i64(H)
	if e != 33 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn1897(m, b+240, b+152)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	ae = Fn3788(m, b+136, 26712, 6)
	a = m.M
	k = base.F64_convert_i32_s(ae)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = k
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	Fn3808(m, b+320, b+120, 47120, 1367432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if y != 33 {
		goto v
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn1897(m, b+224, b+104)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	ag = Fn3788(m, b+88, 26696, 8)
	a = m.M
	K = base.F64_convert_i32_s(ag)
w:
	if base.F64_eq(K, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	c = ah + l1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint8(H)
	aK = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = aK
	if uint32(e) < 3 {
		goto x
	}
	Fn3725(m, l1)
	a = m.M
x:
	ai = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = 4607182418800017408
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	aL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn3694(m, b+72)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
b:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn3694(m, b+56)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
t:
	k = base.F64_convert_i32_u(base.B2i32(2 < uint32(e&-5)) & base.B2i32(e&-129 != 67))
	goto u
v:
	if y == 6 {
		goto y
	}
	J = float64(0)
z:
	K = J
	goto w
y:
	J = float64(1)
	goto z
p:
	z = int32(aI)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 204
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C == 0 {
		goto g
	}
	if B == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am == B {
		goto A
	}
	j = 0
B:
	if j != 0 {
		goto C
	}
	Fn21(m, i, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	l = j
	n = A
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	j = C
	goto B
}
func Fn1475(m *base.Module, l0 int32) {
	a := m.M
	var r, S, b, s, k, t, T, U, V, g, W, X, Y, u, v, Z int32
	var aa, w, l, n, e, x, ab, ac, y, ad, z, ae, A, B, d, C int32
	var af, ag, D, E, o, h, ah, ai, aj, ak, f, al, F, i, G, am int32
	var an, ao, ap, aq, ar, as, at, au, H, I, p, J, K, av, q, aw int32
	var ax int32
	var c, ay, az, aA, aB, aC, aD, L, aE, aF, aG, j, N, aH, aI, aJ int64
	var aK, aL, aM, aN, O, P, aO, aP, aQ, aR, aS, Q int64
	var aT, R float64
	_, _, _ = Y, aa, ab
	r = 0
	S = m.G0
	b = S - 2496
	m.G0 = b
	s = -1
	k = r
	t = r
f:
	if s == 1 {
		d = k
		C = t
		goto b
	}
	if 33030144 <= uint32(b+432) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T-(b+432)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = k
	Fn1428(m, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	aT = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	V = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = V
	g = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn1471(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn1471(m, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if u < Z {
		z = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	l = *(*int32)(unsafe.Add(a, _consts[39]))
	if w <= l {
		x = l
		goto g
	}
	n = l
h:
	if n != 0 {
		goto i
	}
	e = 8
j:
	if e < w {
		n = e
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	x = e
g:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	y = Fn1424(m, ac, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = y
	if y != 0 {
		goto k
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2496
	return
a:
	au = int32(m.ExcTag)
	aS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if C != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	ay = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn3808(m, b+352, b+168, 81984, 1051488)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn2472(m, b+336, b+152, b+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	D = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[11]))))
	o = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if uint32(ah) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = h + E
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	f = h
q:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	i = F + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(an+f))) = am
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	R = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn1679(m, b+272, b+120, b+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn3641(m, b+256, b+88, b+72, b+56, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
r:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = ar + -1
	*(*int32)(unsafe.Add(a, _consts[63])) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn1470(m, b+208, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1470(m, b+192, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
d:
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
	A = ae + z*164 + -164
	B = b + 188
	if B == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	d = g
	C = 0
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
	z = ad
	goto d
i:
	e = n << 1
	goto j
s:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto r
p:
	ak = Fn3698(m, E, 72)
	a = m.M
	f = ak
	goto q
m:
	H = int32(aS)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 188
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if K == 0 {
		goto e
	}
	if J == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if av == J {
		goto t
	}
	q = 0
u:
	if q != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		s = q
		k = aw
		t = I
		goto f
	}
	Fn21(m, p, I)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = K
	goto u
}
func Fn1493(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, D, ba, U, V, W, bb, q, b, E, i, r, k, j, bc, bd int32
	var be, X, l, bf, bg, F, Y, Z, bh, G, aa, ab, ac, s, bi, t int32
	var bj, bk, ad, bl, ae, f, H, bm, af, ag, ah, ai, aj, ak, bn, bo int32
	var al, bp, am, bq, I, g, br, n, J, bs, o, an, ao, K, bt, ap int32
	var aq, ar, L, as, h, bu, u, at, au, bv, av, aw, ax, bw, ay, az int32
	var v, N, aA, aB, aC, bx, aD, O, aE, aF, aG, aH, by, P, bz, aI int32
	var bA, Q, bB, aJ, bC, aK, aL, aM, aN, aO, bD, bE, aP, bF, p, aQ int32
	var aR, bG, aS, bH, aT, bI, bJ, bK, aU, bL, aV, aW, bM, c, aX, bN int32
	var aY, bO, bP, bQ, R, w, x, y, z, S, aZ, a0, a1 int32
	var bR, A, bS, a2, e, T, bT, bU, bV, bW, bX, a3, a4, bY, d, bZ int64
	var b0, b1, a5 int64
	var a6, B, a7, C, a8, b2, b3 float64
	_, _, _, _, _, _ = ba, bc, br, bG, bL, bO
	a9 = m.G0
	D = a9 - 80
	m.G0 = D
	ba = 4
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1 <= U+V {
		goto m
	}
	a0 = D
	a1 = 0
n:
	m.G0 = a0 + 80
	return a1
m:
	W = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	q = l0
	b = D
	E = U
	i = V
	r = W
	k = bb
	j = W
o:
	bc = base.B2i32(i <= j)
	if i <= j {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[66]))
	X = bd + j<<2
q:
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	if l == bf {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[68]))
	if l == bg {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	if i <= j {
		ae = l
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(k+l)))
	Y = b + 44
	if F != 0 {
		goto s
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	ad = Z
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bl == 0 {
		aY = r
		goto u
	}
	ae = ad
r:
	f = r
	H = 0
v:
	e = *(*int64)(unsafe.Add(a, uint32(k+ae+H<<3)))
	if e == -1 {
		c = f
		goto a
	}
	if uint64(e) < 18444492273895866368 {
		goto w
	}
	if e&4398046511104 != 0 {
		goto x
	}
	T = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a6
	bT = int64(*(*int32)(unsafe.Add(a, _consts[69])))
	if T != bT {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = a6
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	ah = b + 24
	B = *(*float64)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai != 4 {
		a7 = B
		goto y
	}
	if base.F64_lt(B, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	a7 = base.F64_add(B, float64(-2.251799813685248e+15))
y:
	aj = 1
	ak = base.I32_trunc_sat_f64_s(a7)
	if ak < aj {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ak) < uint32(bn) {
		al = aj
		goto z
	}
g:
	bo = Fn3735(m, B, ai)
	a = m.M
	al = bo
z:
	if al != 0 {
		c = f
		goto a
	}
	bp = 0
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	if am == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, _consts[72]))
	v = am
	N = bq
h:
	aA = N + -1
	aB = aA & base.I32_wrap_i64(int64(uint64(e*-7046029254386353131)>>40))
	aC = *(*int32)(unsafe.Add(a, uint32(v+aB<<2)))
	if aC == 0 {
		c = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[73]))
	aD = aB
	O = aC
B:
	aE = O << 3
	bY = *(*int64)(unsafe.Add(a, uint32(bx+aE)))
	if bY == e {
		goto C
	}
	aF = (aD + 1) & aA
	aG = *(*int32)(unsafe.Add(a, uint32(v+aF<<2)))
	if aG != 0 {
		aD = aF
		O = aG
		goto B
	}
	c = f
a:
	aX = H + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aX) < uint32(bN) {
		f = c
		H = aX
		goto v
	}
	aY = c
u:
	bO = 4
	bP = *(*int32)(unsafe.Add(a, _consts[64]))
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	R = q
	w = b
	x = bP
	y = bQ
	z = aY
	S = k
e:
	aZ = j + 1
	if aZ < x+y {
		q = R
		b = w
		E = x
		i = y
		r = z
		k = S
		j = aZ
		goto o
	}
	a0 = w
	a1 = z
	goto n
p:
	be = *(*int32)(unsafe.Add(a, _consts[74]))
	X = be + (j-i)<<2
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	G = bh + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aa) < uint32(ab) {
		goto D
	}
	ac = ab
E:
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if s == F+16 {
		goto b
	}
	if s < 1 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[75]))
	t = bi + int32(uint32(s)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(t)))
	A = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(s)>>4))) % 64)
	if bR&A == 0 {
		goto b
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[76]))
	if bk == bj {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bS&A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if a2&A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a2 | A
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ac
	ad = s
	goto t
D:
	ac = aa
	goto E
x:
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bV = int64(*(*int32)(unsafe.Add(a, _consts[69])))
	if bU != bV {
		c = f
		goto a
	}
	ag = b + 64
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	bm = *(*int32)(unsafe.Add(a, _consts[69]))
	if bm != 1 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	goto f
A:
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	g = 64
G:
	if uint32(g) < uint32(I<<1) {
		g = g << 1
		goto G
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	a3 = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(a3)
	J = Fn1422(m, n+16, 4)
	a = m.M
	if J != 0 {
		goto I
	}
H:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	h = bs
d:
	*(*int32)(unsafe.Add(a, _consts[71])) = h
	if uint32(I) < 2 {
		v = h
		N = g
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[73]))
	u = 1
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(bu+u<<3)))
	if a4 == 0 {
		goto K
	}
	at = (g + 16777215) & base.I32_wrap_i64(int64(uint64(a4*-7046029254386353131)>>40))
	au = h + at<<2
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	if bv == 0 {
		ay = au
		goto L
	}
	av = at
M:
	aw = (av + 1) & (g + -1)
	ax = h + aw<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bw != 0 {
		av = aw
		goto M
	}
	ay = ax
L:
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
K:
	az = u + 1
	if az != I {
		u = az
		goto J
	}
	v = h
	N = g
	goto h
I:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(n)<<5 | 4
	o = J + 16
	if n == 0 {
		h = o
		goto d
	}
	an = n & 7
	if an == 0 {
		ar = o
		goto N
	}
	ao = an
	K = o
O:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bt)
	ap = K + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		K = ap
		goto O
	}
	ar = ap
N:
	if uint32(n) < 8 {
		h = o
		goto d
	}
	L = ar
P:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	as = L + 8
	if as != o+n {
		L = as
		goto P
	}
	h = o
	goto d
C:
	aH = q + O
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if by != 0 {
		c = f
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(P)
	bz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[80]))
	if aI == bz {
		c = P
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(l) < uint32(bA) {
		c = P
		goto a
	}
	Q = 1
	bB = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(l)>>4)<<(uint(Q)%32)))))
	*(*int32)(unsafe.Add(a, _consts[81])) = aJ
	if aJ == bB {
		c = Q
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[73]))
	d = *(*int64)(unsafe.Add(a, uint32(bC+aE)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = b + 8
	C = *(*float64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM != 4 {
		a8 = C
		goto R
	}
	if base.F64_lt(C, float64(2.251799813685248e+15)) != 0 {
		goto j
	}
	a8 = base.F64_add(C, float64(-2.251799813685248e+15))
R:
	aN = 1
	aO = base.I32_trunc_sat_f64_s(a8)
	if aO < aN {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(aO) < uint32(bD) {
		aP = aN
		goto S
	}
j:
	bE = Fn3735(m, C, aM)
	a = m.M
	aP = bE
S:
	if aP != 0 {
		goto c
	}
	bF = m.G0
	p = bF - 16
	m.G0 = p
	if uint64(d) < 18444492273895866368 {
		goto k
	}
	if d&4398046511104 == 0 {
		goto T
	}
	Fn3677(m, p, d)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a5 = b1
U:
	aQ = base.I32_wrap_i64(a5)
	if uint32(aQ) < 3 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(p)))
	Fn3708(m, b2, aQ)
	a = m.M
k:
	m.G0 = p + 16
c:
	aR = *(*int32)(unsafe.Add(a, _consts[82]))
	if aR < 1 {
		goto V
	}
	bG = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[82])) = aS
	bH = *(*int32)(unsafe.Add(a, _consts[83]))
	aT = bH + aS<<3
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn3710(m, bI, bJ)
	a = m.M
	goto c
Q:
	if d&4398046511104 != 0 {
		aK = b + 64
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto i
T:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	a5 = int64(uint64(d)>>43) & 255
	goto U
l:
	c = Q
	goto a
V:
	bK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[84]))
	if aU == bK {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (aV + 1) & 15
	aW = aV << 4
	b3 = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	Fn3711(m, b3, bM)
	a = m.M
	goto c
	goto l
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 40
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 40
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73720 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 45
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 45
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73784 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 43
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 43
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73792 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 44
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 44
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73832 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 42
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 42
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73840 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	B = 47
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[11]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 47
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1879(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1768(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1778(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4663767685211881472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1812(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn3698(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1507(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn3676(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 73848 {
		goto a
	}
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1787(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn3682(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, p, ah, ai, aj, ak, al, q, t, u, am, an, e, v, w int32
	var r, g, ao, ap, aq, ar, c, as, h, x, y, at, z, au, A, B int32
	var av, i, f, aw, C, ax, D, E, ay, F, G, H, s, j, az, aA int32
	var aB, aC, d, aD, k, I, J, aE, K, aF, L, N, aG, l, O, aH int32
	var P, aI, Q, aJ, aK, R, S, aL, aM, aN, aO int32
	var aP, T, U float64
	var aQ, aR, V, W, aS, aT, aU, aV, aW, aX, n, X, Y, aY, aZ, a0 int64
	var a1, a2, Z, aa, ab, ac, ad, a3, a4, a5, a6, a7, a8, o, ae, af int64
	var a9, ba, bb, bc int64
	_ = aw
	ag = m.G0
	b = ag - 368
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&-129 == 67 {
		goto b
	}
	if p < 6 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aP) == 0) != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	Fn1563(m, b+352, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 6 {
		goto c
	}
	V = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn1760(m, b+352, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ak != 6 {
		goto d
	}
	al = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	t = 2
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))) = t
	*(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))) = 4506417125916672
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	u = 1049216
	Fn3770(m, u, al, b+208)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn3770(m, u, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))) = t
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	X = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn3641(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 368
	return
f:
	Fn3696(m, 42, 51720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3696(m, 42, 51720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 52840)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	T = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[11]))))
	r = v * 12
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if uint32(ao) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = g + w
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = 37
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(g)>>4)))) = uint8(aq)
	c = g
h:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(as+c))) = an
	h = c + 32
	x = 0
i:
	y = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	z = at + h
	*(*uint8)(unsafe.Add(a, uint32(z+-16))) = uint8(y)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(z+-24))) = Z
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	A = au + h
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(A+-8))) = Z
	B = x + 2
	if 2 != B {
		h = h + 32
		x = B
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(av+c)+4)) = 2
	i = e + c
	f = base.I32_wrap_i64(a2)
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = T
	aw = base.B2i32(uint32(f) < 3)
	if uint32(f) < 3 {
		goto j
	}
	Fn3725(m, c)
	a = m.M
j:
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = U
	Fn3725(m, c)
	a = m.M
	ax = 0
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	E = Fn3676(m, ax, C)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	F = E + ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = D + 5
	G = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[11]))))
	s = G * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if uint32(az) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12]))) = j + H
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = 37
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(aB)
	d = j
l:
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aD+d))) = 0
	k = d + 32
	I = 0
m:
	J = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	K = aE + k
	*(*uint8)(unsafe.Add(a, uint32(K+-16))) = uint8(J)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(K+-24))) = aa
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	L = aF + k
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(L+-8))) = aa
	N = I + 2
	if 2 != N {
		k = k + 32
		I = N
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aG+d)+4)) = 2
	l = e + d
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = T
	if uint32(f) < 3 {
		goto n
	}
	Fn3725(m, d)
	a = m.M
n:
	O = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = U
	Fn3725(m, d)
	a = m.M
	aH = 0
	P = Fn3676(m, aH, O)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = P + aI
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q))) = D + 7
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(P)
	ac = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1760(m, b+352, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aK != 6 {
		goto f
	}
	R = 2
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = R
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))) = 4506417125916672
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	S = 1049216
	Fn3770(m, S, 0, b+80)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn3770(m, S, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))) = R
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	ae = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn3641(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
g:
	ar = Fn3698(m, w, 37)
	a = m.M
	c = ar
	goto h
k:
	aC = Fn3698(m, H, 37)
	a = m.M
	d = aC
	goto l
}
func Fn1586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, ae, b, F, i, af, G, H, v, w, n, I, o, p, J, ag int32
	var K, L, x, q, ah, ai, aj, ak, e, N, O, r, P, al, l, Q int32
	var j, am, an, ao, R, ap, y, aq, S, T, z, ar, U, V, A, s int32
	var as, at, au, av, c, aw, W, t, X, ax, ay int32
	var Y, B, f, Z, az, aA, aB, aC, g, aD, aE, aF, aG, C, aH, aI int64
	var aJ, D, aa, d, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, ab, k, u, E, aT, h, aU, ac float64
	ad = 0
	Y = 0
	ae = m.G0
	b = ae - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = F + base.I32_trunc_sat_f64_u(aS)
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = base.F64_convert_i32_u(af)
	k = base.F64_add(ab, ab)
	if base.F64_gt(k, float64(-2.147483649e+09)) == ad {
		goto d
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto d
	}
	v = base.I32_trunc_sat_f64_s(k)
h:
	w = 0
	if w < v {
		goto i
	}
	n = w
j:
	I = 4
	if I < n {
		goto k
	}
	o = I
l:
	if 16777217 <= n {
		goto m
	}
	p = o << 3
	J = p + 16
	if uint32(J) < 8193 {
		goto n
	}
	ag = Fn3698(m, J, 72)
	a = m.M
	e = ag
e:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	r = O + e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	P = e + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	if p == N {
		goto o
	}
	base.MemoryFill(m, O+P, int32(0), p)
o:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al == 0 {
		goto p
	}
	u = float64(0)
	l = 0
q:
	if -1 < l {
		j = l
		goto r
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto s
	}
	Q = 0
t:
	j = Q
r:
	if 2147483646 < uint32(j) {
		goto f
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto f
	}
	E = float64(0)
	B = 0
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(am) <= uint32(j) {
		h = E
		g = B
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(an) <= uint32(j) {
		h = E
		g = B
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(F+ao+j<<3)))
	if f == 0 {
		h = E
		g = B
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	h = base.F64_reinterpret_i64(f)
	g = 1
a:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = h
	y = base.I32_wrap_i64(g)
	if y&-129 == 67 {
		goto c
	}
	if y < 6 {
		goto c
	}
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1760(m, b+336, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(C) != 6 {
		goto v
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	S = b + 336
	Fn3781(m, S, e, b+128)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn3781(m, S, e, b+112)
	a = m.M
	T = l + 1
	if T < l {
		goto w
	}
	z = T
x:
	ac = base.F64_convert_i32_s(z)
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(ac, base.F64_convert_i32_u(ar)) != 0 {
		u = ac
		l = z
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679910165175074816
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	U = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[11]))))
	A = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	if uint32(as) <= uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12]))) = s + V
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(s)>>4)))) = uint8(au)
	c = s
z:
	aw = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	t = W + c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 7
	X = c + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(56))
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn3773(m, c, 0, b+96)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn3773(m, c, 1, b+80)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn3773(m, c, 2, b+64)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn3773(m, c, 3, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn3773(m, c, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3773(m, c, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn3773(m, c, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 352
	return
d:
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	G = 2147483647
B:
	if base.F64_ne(k, k) != 0 {
		goto C
	}
	H = G
D:
	v = H
	goto h
A:
	G = -2147483648
	goto B
C:
	H = 0
	goto D
i:
	n = v
	goto j
k:
	o = n
	goto l
m:
	Fn3766(m, base.I64_extend_i32_u(o))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+23)>>3))+uint32(_consts[95]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[11]))))
	x = K * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	if !(uint32(ah) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))) = q + L
		ai = *(*int32)(unsafe.Add(a, _consts[14]))
		aj = 72
		*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(q)>>4)))) = uint8(aj)
		e = q
		goto e
	}
	ak = Fn3698(m, L, 72)
	a = m.M
	e = ak
	goto e
v:
	Fn3696(m, 42, 61320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3696(m, 42, 61272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = -1
	goto t
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = aT
	g = aC
	goto a
f:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn1760(m, b+336, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto g
u:
	if f&4398046511104 != 0 {
		R = b + 336
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	h = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto a
b:
	return
w:
	z = 2147483647
	goto x
y:
	av = Fn3698(m, V, 72)
	a = m.M
	c = av
	goto z
}
func Fn1696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, aV, b, p, c, q, W, r, s, B, aW, aX, aY, X, aZ, Y int32
	var Z, k, aa, ab, ac, ad, a0, g, l, a1, a2, a3, C, a4, ae, D int32
	var t, a5, a6, af, a7, a8, a9, ba, ag, E, ah, ai, F, u, bb, bc int32
	var bd, aj, be, h, n, bf, bg, bh, G, bi, ak, H, v, bj, bk, al int32
	var bl, bm, bn, bo, w, x, I, J, am, i, y, K, bp, bq, br, an int32
	var bs, ao, ap, aq, ar, as, at, au, av, L, aw, bt, bu, ax, ay, bv int32
	var bw int32
	var bx, by, az, o, bz, aA, d, j float64
	var e, bA, N, bB, bC, aB, bD, bE, bF, bG, aC, O, bH, bI, aD, aE int64
	var P, aF, Q, aG, aH, z, aI, aJ, aK, bJ, bK, bL, aL, R, bM, bN int64
	var aM, aN, S, aO, T, aP, aQ, A, aR, aS, aT, bO, f, bP, U, bQ int64
	var bR, aU, bS, bT int64
	_, _, _, _, _, _ = a2, a7, ba, bg, bl, bo
	V = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = p + base.I32_trunc_sat_f64_u(bx)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 1 {
		ag = V
		E = V
		goto e
	}
	W = 0
	r = W
	s = W
	B = p
n:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aW) <= uint32(r) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aX) <= uint32(r) {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(B+aY)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
p:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
q:
	o = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		goto r
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto f
	}
	if base.F64_gt(o, float64(1.114111e+06)) != 0 {
		goto f
	}
	if base.F64_le(o, float64(65535)) == 0 {
		goto s
	}
	Y = s + 1
	if Y < s {
		goto t
	}
	Z = Y
u:
	k = Z
v:
	aa = r + 1
	if q != aa {
		r = aa
		s = k
		B = B + 8
		goto n
	}
	ab = k << 1
	ac = ab + 6
	if uint32(ac) < 8193 {
		ag = ab
		E = k
		goto e
	}
	ad = 67
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	l = ac
g:
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a1 != 0 {
		goto w
	}
	Fn3700(m)
	a = m.M
	goto g
f:
	Fn3696(m, 45, 19800)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 45, 19800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 0
	J = p + x
	if I < w {
		goto x
	}
	am = I
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if q < 1 {
		goto z
	}
	i = I
	y = 0
	K = p
A:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bp) <= uint32(y) {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bq) <= uint32(y) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(K+br)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
D:
	d = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_le(d, float64(65535)) == 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	aq = base.I32_trunc_sat_f64_s(d)
G:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(J+i<<(uint(ar)%32))+4)) = uint16(aq)
	as = i + ar
	if as < i {
		goto H
	}
	at = as
I:
	ax = at
J:
	ay = y + 1
	if q != ay {
		i = ax
		y = ay
		K = K + 8
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	m.G0 = b + 64
	return
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+13)>>3))+uint32(_consts[95]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[11]))))
	F = ah * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	if uint32(bb) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12]))) = u + ai
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = 67
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	w = E
	x = u
	goto c
h:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn1515(m, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	goto h
o:
	if e&4398046511104 == 0 {
		goto L
	}
	X = b + 48
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	by = *(*float64)(unsafe.Add(a, uint32(b)+48))
	N = bA
	az = by
M:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if base.I32_wrap_i64(N) != 1 {
		goto h
	}
	goto p
L:
	N = int64(uint64(e)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto M
a:
	return
s:
	k = s + 2
	goto v
t:
	Z = 2147483647
	goto u
N:
	w = k
	x = af
	goto c
O:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bJ = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bJ) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[98]))
	ba = Fn3670(m, a9, 33562026, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12]))) = t + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(t)>>4)))) = uint8(ad)
	af = t
	goto i
w:
	a2 = 0
	bF = *(*int64)(unsafe.Add(a, _consts[99]))
	bG = *(*int64)(unsafe.Add(a, _consts[100]))
	aC = bF + bG
	O = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	bH = *(*int64)(unsafe.Add(a, _consts[102]))
	if bH < 51 {
		Q = O
		goto Q
	}
	bI = *(*int64)(unsafe.Add(a, _consts[103]))
	aD = bI << 1
	aE = 134217728
	if aD < aE {
		goto R
	}
	P = aE
S:
	if O < P {
		goto T
	}
	aF = O
U:
	Q = aF
Q:
	aG = 134217728
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(aH) < uint64(aG) {
		goto V
	}
	z = 0
W:
	aI = 1048576
	if uint64(aI) < uint64(z) {
		goto X
	}
	aJ = aI
Y:
	if uint64(z) < uint64(Q) {
		goto Z
	}
	aK = Q
aa:
	if aC < aK {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, aC)
	a = m.M
ab:
	if uint32(l) < 8193 {
		goto ac
	}
	a3 = Fn3720(m, l, ad)
	a = m.M
	af = a3
	goto i
R:
	P = aD
	goto S
T:
	aF = P
	goto U
V:
	z = int64(uint64(aG-aH) >> 2)
	goto W
X:
	aJ = z
	goto Y
Z:
	aK = aJ
	goto aa
ac:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[95]))))
	a4 = Fn3718(m, C)
	a = m.M
	if a4 == 0 {
		goto O
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[11]))))
	D = C * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	if uint32(a5) <= uint32(t) {
		l = ae
		goto g
	}
	goto P
K:
	aj = 67
	be = m.G0
	h = be - 32
	m.G0 = h
	n = ai
j:
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
	if bf != 0 {
		goto ad
	}
	Fn3700(m)
	a = m.M
	goto j
ae:
	w = E
	x = al
	goto c
af:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bO = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bO) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[98]))
	bo = Fn3670(m, bn, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12]))) = v + ak
	bk = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(v)>>4)))) = uint8(aj)
	al = v
	goto k
ad:
	bg = 0
	bK = *(*int64)(unsafe.Add(a, _consts[99]))
	bL = *(*int64)(unsafe.Add(a, _consts[100]))
	aL = bK + bL
	R = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	bM = *(*int64)(unsafe.Add(a, _consts[102]))
	if bM < 51 {
		T = R
		goto ah
	}
	bN = *(*int64)(unsafe.Add(a, _consts[103]))
	aM = bN << 1
	aN = 134217728
	if aM < aN {
		goto ai
	}
	S = aN
aj:
	if R < S {
		goto ak
	}
	aO = R
al:
	T = aO
ah:
	aP = 134217728
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(aQ) < uint64(aP) {
		goto am
	}
	A = 0
an:
	aR = 1048576
	if uint64(aR) < uint64(A) {
		goto ao
	}
	aS = aR
ap:
	if uint64(A) < uint64(T) {
		goto aq
	}
	aT = T
ar:
	if aL < aT {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, aL)
	a = m.M
as:
	if uint32(n) < 8193 {
		goto at
	}
	bh = Fn3720(m, n, aj)
	a = m.M
	al = bh
	goto k
ai:
	S = aM
	goto aj
ak:
	aO = S
	goto al
am:
	A = int64(uint64(aP-aQ) >> 2)
	goto an
ao:
	aS = A
	goto ap
aq:
	aT = aS
	goto ar
at:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[95]))))
	bi = Fn3718(m, G)
	a = m.M
	if bi == 0 {
		goto af
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[11]))))
	H = G * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	if uint32(bj) <= uint32(v) {
		n = ak
		goto j
	}
	goto ag
x:
	am = w
	goto y
l:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn1515(m, b+32, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
d:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	goto l
B:
	if f&4398046511104 == 0 {
		goto au
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+48))
	U = bP
	aA = bz
av:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	if base.I32_wrap_i64(U) != 1 {
		goto l
	}
	goto C
au:
	U = int64(uint64(f)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto av
E:
	j = base.F64_add(d, float64(-65536))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto m
	}
	L = base.I32_trunc_sat_f64_s(j)
aw:
	aw = J + i<<1
	bt = L&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(bt)
	bu = int32(uint32(L)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(aw)+4)) = uint16(bu)
	ax = i + 2
	goto J
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	ao = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	ap = ao
aA:
	aq = ap
	goto G
ax:
	ao = -2147483648
	goto ay
az:
	ap = 0
	goto aA
H:
	at = 2147483647
	goto I
m:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aB
	}
	au = 2147483647
aC:
	if base.F64_ne(j, j) != 0 {
		goto aD
	}
	av = au
aE:
	L = av
	goto aw
aB:
	au = -2147483648
	goto aC
aD:
	av = 0
	goto aE
}
func Fn1719(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i int32
	var c, d, e, f, j, k, l, n int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4679810109616947200
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1518(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3694(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, e, k, d, q, N, O, P, Q, r, R, S, s, T, U int32
	var V, W, X, Y, Z, aa, ab, l, f, t, n, ac, u, v, w, ad int32
	var ae, x, af, ag, ah, ai, aj, ak int32
	var g, y, z, A, al, am, an, ao, ap, aq, ar, h, as, B, at, C int64
	var au, av, D, aw, ax, ay, az, c, aA, aB, E, aC, F, aD, o, aE int64
	var aF, aG, aH, aI, aJ int64
	var aK, G, aL, aM, p, aN, H, I, J, aO, i, j, aP, aQ, K float64
	L = m.G0
	b = L - 192
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aK)
	if g != 7 {
		goto k
	}
	if e == 0 {
		goto e
	}
k:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(y)
	if k < 6 {
		goto f
	}
	if k&-129 == 67 {
		goto f
	}
	d = base.I32_wrap_i64(g)
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	z = g & 4294967295
	if base.B2i32(z == 7)&base.B2i32(e == 0) != 0 {
		goto b
	}
	if d == 33 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	q = base.I32_wrap_i64(A)
	if q == 7 {
		goto g
	}
	if q != 33 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn1770(m, b+160, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = ao
	p = aL
m:
	if base.I32_wrap_i64(h) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	B = h
	H = p
n:
	if k != base.I32_wrap_i64(B) {
		goto o
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto b
	}
o:
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	s = base.I32_wrap_i64(C)
	if s == 7 {
		goto i
	}
	if s != 33 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1818(m, b+176, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = float64(0)
	i = base.F64_convert_i32_u(base.F64_gt(I, J) | base.F64_lt(I, J) ^ 1)
d:
	if base.F64_ne(i, float64(0)) != 0 {
		goto r
	}
s:
	Z = Fn1831(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z != 7 {
		goto t
	}
	if Z == e {
		goto u
	}
t:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	c = y
	j = G
v:
	l = base.I32_trunc_sat_f64_u(j)
	if c != 7 {
		goto w
	}
	if l == 0 {
		goto c
	}
w:
	if c != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	n = 1
y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn1768(m, b+176, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	if base.I32_wrap_i64(E) == 7 {
		goto z
	}
	x = n
A:
	Fn1881(m, b+128, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = aD
	K = aQ
B:
	if o != 0 {
		c = o
		j = K
		goto v
	}
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1787(m, b+176, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 192
	return
e:
	Fn3696(m, 42, 3592)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 3632)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 42, 3680)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3696(m, 42, 3736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1881(m, b+144, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+144))
	B = as
	H = aN
	goto n
g:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = Q + base.I32_trunc_sat_f64_u(aM)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = ar
	p = base.F64_convert_i32_s(R)
	goto m
l:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn1768(m, b+176, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != 7 {
		goto h
	}
	goto g
a:
	return
i:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aO))+4)))
	i = base.F64_convert_i32_u(Y & 1)
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn1768(m, b+160, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W != 7 {
		goto s
	}
	goto i
q:
	if base.B2i32(D == 0) != 0 {
		i = base.F64_convert_i32_u(int32(1))
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	U = Fn3682(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(U == 0))
	goto d
C:
	Fn3696(m, 42, 3784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = ab + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if F == 0 {
		x = v
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	o = F
	K = base.F64_convert_i32_s(ad)
	goto B
x:
	f = base.I32_wrap_i64(c)
	if f != d {
		goto D
	}
	if l == e {
		goto C
	}
D:
	if f == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	t = 7
	if f == t {
		u = l
		v = t
		goto j
	}
	n = f
	goto y
z:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = base.I32_trunc_sat_f64_u(aP)
	v = n
	goto j
}
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, w, V, c, x, W, l, X, aN, Y, Z, y, z, aO int32
	var aa, A, ab, ac, B, C, n, ad, aP, ae, e, D, aQ, af, aR, ag int32
	var ah, aS, ai, o, aT, E, F, p, aj, ak, aU, q, G, r, aV, al int32
	var f, am, an, aW, ao, ap, aX, aq, H, aY, aZ, ar, I, as, at, g int32
	var au, a0, a1, J, K, L, a2, av, a3, h, a4, s, i, t, N, O int32
	var P, aw, ax, a5, a6, Q, d, u, R, S, T, ay, az, a7, a8, U int32
	var a9, ba, bb int32
	var j, aA, bc, k, bd float64
	var be, bf, v, bg, aB, aC, aD, bh, bi, bj, aE, aF, aG, aH, bk, aI int64
	var aJ, bl, bm, bn, bo, aK int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 72 {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(4.294967295e+09)) != 0 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn1928(m, b+208, b+96)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = base.I32_trunc_sat_f64_u(aA)
	if v != 7 {
		goto m
	}
	if w == 0 {
		goto a
	}
m:
	V = 352
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+352))
	W = x + V
	if x < 4 {
		y = V
		z = 374761393
		goto n
	}
	l = 356
	X = 374761393
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)))
	Y = base.I32_rotl(aN*-1028477379+X, int32(17)) * 668265263
	Z = l + 4
	if Z <= W {
		l = Z
		X = Y
		goto o
	}
	y = l + 0
	z = Y
n:
	if y == W {
		A = z
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aa = -1
	A = base.I32_rotl(aO&int32(int64(aa<<(uint(x<<3)%32))^int64(aa))*-1028477379+z, int32(17)) * 668265263
p:
	if w == 0 {
		goto a
	}
	ab = (int32(uint32(A)>>15) ^ A) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	B = int32(uint32(ac)>>16) ^ ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1534(m, b+208, b+80)
	a = m.M
	C = c + w
	n = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ad&8 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aP * 20
	if ae < 1 {
		goto a
	}
	e = n
r:
	D = c + e
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ != B {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if af == 352 {
		h = e
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(af)
	aC = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aR = Fn3789(m, b+16, b)
	a = m.M
	if aR != 0 {
		h = e
		goto b
	}
s:
	ag = e + 20
	if ag < ae+n {
		e = ag
		goto r
	}
a:
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(bd)
	if base.F64_gt(j, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(j)
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	N = t + s
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= uint32(i) {
		Q = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(P) <= uint32(i) {
		Q = t
		goto e
	}
	if uint32(O) < uint32(P) {
		goto t
	}
	aw = P
u:
	ax = (aw - i) << 3
	if ax == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryFill(m, t+a5+i<<3, int32(0), ax)
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = a6
e:
	*(*int32)(unsafe.Add(a, uint32(Q+s))) = i
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 224
	return
w:
	Fn3696(m, 42, 6216)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3696(m, 45, 6192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn1765(m, b+208, b+144, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto f
b:
	if h == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h)+16)))
	if a4&8 == 0 {
		goto w
	}
	goto a
q:
	if ad&32 == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	ah = b + 208
	aS = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = *(*float64)(unsafe.Add(a, uint32(b+64)))
	o = ai + base.I32_trunc_sat_f64_u(bc)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = ai + aT
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	p = F & 31
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(1) << (uint(F) % 32)
	if ak < 16 {
		q = aS
		goto g
	}
	if 15 < uint32(p) {
		goto y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(p) % 32))
z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_s(k)
g:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if q == 0 {
		goto A
	}
	base.MemoryFill(m, G, int32(0), q)
A:
	if aj < 1 {
		goto B
	}
	r = 0
C:
	aV = *(*int32)(unsafe.Add(a, uint32(E+r*20)))
	al = aV
D:
	f = al & int32(int64(int32(2)<<(uint(p)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto E
	}
	am = 2
	an = G + int32(uint32(f)>>(uint(am)%32))*20 + f<<(uint(am)%32)&12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if aW != 0 {
		goto i
	}
	ao = r + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = ao
F:
	if H != aj {
		r = H
		goto C
	}
B:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = aE
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aE
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aZ = aY & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aZ)
x:
	ar = c + n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	as = int32(int64(ar) + int64(int32(20)<<(uint(I)%32)))
	at = B
G:
	g = at & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto H
	}
	au = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(g)>>(uint(au)%32))*20+g<<(uint(au)%32)&12)))
	J = a0
I:
	if J == 0 {
		goto a
	}
	K = n + -20 + J*20
	L = c + K
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 != B {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if av == 352 {
		h = K
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(av)
	aG = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	a3 = Fn3789(m, b+48, b+32)
	a = m.M
	if a3 != 0 {
		h = K
		goto b
	}
J:
	at = g + 1
	goto G
h:
	aU = Fn3685(m, k)
	a = m.M
	q = aU
	goto g
y:
	k = base.F64_convert_i32_s(int32(10) << (uint(p) % 32))
	goto z
K:
	aq = r + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aq)
	H = aq
	goto F
i:
	al = f + 1
	goto D
E:
	ap = G + f>>3*20 + f<<1&14
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aX == 0 {
		goto K
	}
	goto i
H:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(as+g>>3*20+g<<1&14))))
	J = a1
	goto I
d:
	if base.F64_gt(j, float64(0)) != 0 {
		goto L
	}
	d = 0
M:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	R = u + s
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(d) {
		U = u
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(d) {
		U = u
		goto j
	}
	if uint32(S) < uint32(T) {
		goto N
	}
	ay = T
O:
	az = (ay - d) << 3
	if az == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, u+a7+d<<3, int32(0), az)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = a8
j:
	*(*int32)(unsafe.Add(a, uint32(U+s))) = d
	goto f
t:
	aw = O
	goto u
L:
	d = -1
	goto M
N:
	ay = S
	goto O
c:
	return
}
func Fn2086(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, N, c, p, q, O, P, j, k, Q, r, R, S, T, s, aE int64
	var t, U int64
	var V, W, u, v, X, l, w, Y, h, Z, aa, x, f, y, aF, n int32
	var ab, aG, ac int32
	var z, ad, A, ae, B, af, ag, aH, aI, ah, ai, aj, C, ak, al, am float64
	var an, aJ, aK, ao, ap, d, D, E, aq, aL, aM, F, aN, aO, aP, aQ float64
	var aR, aS, ar, G, H, I, as, aT, aU, aV, at, au, av, aW, aX, i float64
	var J, aY, aZ, a0, a1, a2, K, aw, L, ax, g, o, ay, az, aA, aB float64
	var aC, aD, e float64
	_, _ = aF, aG
	b = base.I64_reinterpret_f64(l1)
	N = 52
	V = base.I32_wrap_i64(int64(uint64(b)>>(uint(N)%64))) & 2047
	W = V + -1086
	c = base.I64_reinterpret_f64(l0)
	u = base.I32_wrap_i64(int64(uint64(c) >> (uint(N) % 64)))
	if uint32(u+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(W) {
		k = c
		f = 0
		goto b
	}
g:
	p = b << 1
	if uint64(p+-1) < 18437736874454810623 {
		goto h
	}
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if p == 0 {
		e = z
		goto a
	}
	q = c << 1
	if 18437736874454810624 < uint64(q) {
		goto i
	}
	if uint64(p) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return e
b:
	Q = -134217728
	ah = base.F64_reinterpret_i64(b & Q)
	r = k + -4604531861337669632
	R = k - r&-4503599627370496
	ai = base.F64_reinterpret_i64((R + 2147483648) & -4294967296)
	y = base.I32_wrap_i64(int64(uint64(r)>>45)) & 127 << 5
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[105]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[106]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[108]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[110]))
	aO = *(*float64)(unsafe.Add(a, _consts[111]))
	aP = *(*float64)(unsafe.Add(a, _consts[112]))
	aQ = *(*float64)(unsafe.Add(a, _consts[113]))
	aR = *(*float64)(unsafe.Add(a, _consts[114]))
	aS = *(*float64)(unsafe.Add(a, _consts[115]))
	ar = base.F64_add(base.F64_add(base.F64_add(am, base.F64_sub(D, E)), base.F64_add(base.F64_mul(ap, base.F64_add(al, aq)), base.F64_add(base.F64_add(base.F64_mul(an, aL), aM), base.F64_add(d, base.F64_sub(ao, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aN), aO)), base.F64_add(base.F64_mul(d, aP), aQ))), base.F64_add(base.F64_mul(d, aR), aS))))
	G = base.F64_add(E, ar)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & Q)
	I = base.F64_mul(ah, H)
	T = base.I64_reinterpret_f64(I)
	n = base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))) & 2047
	if uint32(n+-969) < 63 {
		ab = n
		goto e
	}
	if 968 < uint32(n) {
		goto k
	}
	if f != 0 {
		goto l
	}
	as = float64(1)
m:
	return as
h:
	if uint64(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	A = base.F64_mul(l0, l0)
	if -1 < c {
		B = A
		goto o
	}
	v = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(v) < 1023 {
		l = 0
		goto c
	}
	if 1075 < uint32(v) {
		l = 2
		goto c
	}
	O = int64(1) << (uint(base.I64_extend_i32_u(1075-v)) % 64)
	if (O+-1)&b != 0 {
		l = 0
		goto c
	}
	if O&b == 0 {
		goto p
	}
	X = 1
q:
	l = X
c:
	if l == 1 {
		goto r
	}
	ae = A
s:
	B = ae
o:
	if -1 < b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
j:
	if q == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(uint64(q) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	ad = base.F64_mul(l1, l1)
u:
	return ad
t:
	ad = float64(0)
	goto u
n:
	if -1 < c {
		j = c
		aa = u
		x = 0
		goto f
	}
	w = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(w) < 1023 {
		h = 0
		goto d
	}
	if 1075 < uint32(w) {
		h = 2
		goto d
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&b != 0 {
		h = 0
		goto d
	}
	if P&b == 0 {
		goto v
	}
	Y = 1
w:
	h = Y
d:
	if h != 0 {
		goto x
	}
	af = base.F64_sub(l0, l0)
	return base.F64_div(af, af)
p:
	X = 2
	goto q
r:
	ae = base.F64_neg(A)
	goto s
f:
	if 4294967167 < uint32(W) {
		goto y
	}
	ag = float64(1)
	if j == 4607182418800017408 {
		e = ag
		goto a
	}
	if uint32(V) < 958 {
		e = ag
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(j)) {
		goto z
	}
	aH = Fn2083(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aH
x:
	if h == 1 {
		goto A
	}
	Z = 0
B:
	j = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aa = u & 2047
	x = Z
	goto f
v:
	Y = 2
	goto w
A:
	Z = 262144
	goto B
y:
	if aa != 0 {
		k = j
		f = x
		goto b
	}
	k = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	f = x
	goto b
z:
	aI = Fn2083(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[116]))
	at = *(*float64)(unsafe.Add(a, _consts[117]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[118]))
	aX = *(*float64)(unsafe.Add(a, _consts[119]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[120]))
	aZ = *(*float64)(unsafe.Add(a, _consts[121]))
	a0 = *(*float64)(unsafe.Add(a, _consts[122]))
	a1 = *(*float64)(unsafe.Add(a, _consts[123]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[124])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	t = aE + (s+base.I64_extend_i32_u(f))<<45
	if ab != 0 {
		goto C
	}
	if s&2147483648 != 0 {
		goto D
	}
	aw = base.F64_reinterpret_i64(t + -4544132024016830464)
	aC = base.F64_mul(base.F64_add(base.F64_mul(aw, K), aw), float64(5.486124068793689e+303))
E:
	return aC
k:
	if uint32(n) < 1033 {
		ab = 0
		goto e
	}
	if -1 < T {
		goto F
	}
	aT = Fn2083(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn2083(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aU
C:
	aD = base.F64_reinterpret_i64(t)
	e = base.F64_add(base.F64_mul(aD, K), aD)
	goto a
D:
	U = t + 4602678819172646912
	L = base.F64_reinterpret_i64(U)
	ax = base.F64_mul(L, K)
	g = base.F64_add(ax, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) == 0 {
		aB = g
		goto G
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	ay = base.F64_add(g, o)
	az = base.F64_sub(base.F64_add(ay, base.F64_add(base.F64_add(ax, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, ay)))), o)
	if base.F64_eq(az, float64(0)) != 0 {
		goto J
	}
	aA = az
K:
	aB = aA
G:
	aC = base.F64_mul(aB, float64(2.2250738585072014e-308))
	goto E
H:
	o = float64(-1)
	goto I
J:
	aA = base.F64_reinterpret_i64(U & int64(-9223372036854775807-1))
	goto K
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, aY, aZ, W, z, a0, a1, X, Y, A, Z, B, aa, ab, t, ac int64
	var ad, ae, a2, a3, a4, af, C, a5, a6, ag, ah, D, ai, E, aj, ak int64
	var u, al, am, an, a7, a8, a9, ba, d, ao, ap, F, bb, aq, bc, bd int64
	var ar, as int64
	var be, b, at, au, G, n, bf, e, o, bg, bh, bi, H, bj, v, I int32
	var f, bk, bl, bm, bn, bo, J, bp, bq, br, bs, av, w, K, g, bt int32
	var bu, bv, bw, bx, by, bz, h, p, bA, bB, bC, L, bD, x, N, i int32
	var bE, bF, bG, bH, bI, O, bJ, bK, bL, bM, q, aw, P, bN, r, c int32
	var s, bO, ax, y, bP, ay, az, bQ, bR, bS, aA, bT, Q, bU, bV, bW int32
	var R, bX, bY, aB, bZ, b0, b1, b2, aC, aD, b3, S, aE, b4, b5, b6 int32
	var b7, aF, aG, aH, aI, aJ, aK, aL, b8, aM, aN, aO, aP, aQ, b9, aR int32
	var aS, aT, aU, aV int32
	var j, ca, T, k, aW, U, aX, l float64
	_, _, _, _, _, _ = bh, bp, bs, bB, bJ, bM
	V = 0
	be = m.G0
	b = be - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	G = base.I32_trunc_sat_f64_s(j)
k:
	n = G << 2
	if uint32(n) < 8193 {
		goto l
	}
	bf = m.G0
	e = bf - 32
	m.G0 = e
	o = n
f:
	bg = *(*int32)(unsafe.Add(a, _consts[70]))
	if bg != 0 {
		goto m
	}
	Fn3700(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	at = 2147483647
o:
	if base.F64_ne(j, j) != 0 {
		goto p
	}
	au = at
q:
	G = au
	goto k
n:
	at = -2147483648
	goto o
p:
	au = 0
	goto q
b:
	aw = 2147483647
	if uint32(q) < uint32(aw) {
		goto r
	}
	P = aw
s:
	bN = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if n == bN {
		goto t
	}
	base.MemoryFill(m, r+P, int32(0), n)
t:
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ca)
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	if c == 0 {
		goto a
	}
	bO = 0
	ax = *(*int32)(unsafe.Add(a, _consts[70]))
	if ax == bO {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(a8)
	if uint32(c) < uint32(ax) {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[75]))
	ay = int32(uint32(c) >> 5)
	az = bP + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ba^-1) == 0 {
		goto v
	}
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[126]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
v:
	if y < 1 {
		goto a
	}
	if uint32(y+-196) < 52 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>4)))))
	if aA == y&255 {
		goto a
	}
	if aA == 246 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[127]))
	Q = int32(uint32(c) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+Q))))
	switch bU + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = r + b2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 1 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = float64(0)
	S = 0
z:
	d = *(*int64)(unsafe.Add(a, uint32(r+b3+S<<3)))
	if d == -1 {
		goto A
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	b4 = Fn2102(m, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(b4)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aF = b7 + -1
	k = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	aI = r + b6
	aJ = aH & aF
	aK = 2
	aL = aI + aJ<<(uint(aK)%32)
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(b8+1) < uint32(aK) {
		aR = aL
		goto F
	}
	aM = aJ
G:
	aN = 1
	aO = (aM + aN) & aF
	aP = 2
	aQ = aI + aO<<(uint(aP)%32)
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(aP) <= uint32(b9+aN) {
		aM = aO
		goto G
	}
	aR = aQ
F:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn3800(m, b+128, b+16, b)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aU = base.I32_trunc_sat_f64_s(l)
H:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
A:
	aV = S + 1
	if aV != aD {
		T = base.F64_add(T, float64(1))
		S = aV
		goto z
	}
y:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 144
	return
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[95]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[11]))))
	K = av * 12
	g = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	if uint32(bt) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12]))) = g + w
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	bw = 254
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(g)>>4)))) = uint8(bw)
	if w == bu {
		q = g
		goto b
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, by+g, bx, w)
	q = g
	goto b
J:
	q = J
	goto b
K:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	a2 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[98]))
	bs = Fn3670(m, br, 33562026, e)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12]))) = f + v
	bl = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = -2
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(f)>>4)))) = uint8(bm)
	if v == 0 {
		J = f
		goto c
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bo+f, bn, v)
	J = f
	goto c
m:
	bh = 0
	aY = *(*int64)(unsafe.Add(a, _consts[99]))
	aZ = *(*int64)(unsafe.Add(a, _consts[100]))
	W = aY + aZ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	a0 = *(*int64)(unsafe.Add(a, _consts[102]))
	if a0 < 51 {
		B = z
		goto M
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[103]))
	X = a1 << 1
	Y = 134217728
	if X < Y {
		goto N
	}
	A = Y
O:
	if z < A {
		goto P
	}
	Z = z
Q:
	B = Z
M:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(ab) < uint64(aa) {
		goto R
	}
	t = 0
S:
	ac = 1048576
	if uint64(ac) < uint64(t) {
		goto T
	}
	ad = ac
U:
	if uint64(t) < uint64(B) {
		goto V
	}
	ae = B
W:
	if W < ae {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, W)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bi = Fn3720(m, o, 0)
	a = m.M
	J = bi
	goto c
N:
	A = X
	goto O
P:
	Z = A
	goto Q
R:
	t = int64(uint64(aa-ab) >> 2)
	goto S
T:
	ad = t
	goto U
V:
	ae = ad
	goto W
Y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[95]))))
	bj = Fn3718(m, H)
	a = m.M
	if bj == 0 {
		goto K
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[11]))))
	I = H * 12
	f = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	if uint32(bk) <= uint32(f) {
		o = v
		goto f
	}
	goto L
I:
	bz = m.G0
	h = bz - 32
	m.G0 = h
	p = w
i:
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	if bA != 0 {
		goto Z
	}
	Fn3700(m)
	a = m.M
	goto i
aa:
	q = O
	goto b
ab:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	a7 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a7) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[98]))
	bM = Fn3670(m, bL, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12]))) = i + x
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(i)>>4)))) = uint8(bG)
	if x == 0 {
		O = i
		goto d
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bI+i, bH, x)
	O = i
	goto d
Z:
	bB = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[99]))
	a4 = *(*int64)(unsafe.Add(a, _consts[100]))
	af = a3 + a4
	C = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	a5 = *(*int64)(unsafe.Add(a, _consts[102]))
	if a5 < 51 {
		E = C
		goto ad
	}
	a6 = *(*int64)(unsafe.Add(a, _consts[103]))
	ag = a6 << 1
	ah = 134217728
	if ag < ah {
		goto ae
	}
	D = ah
af:
	if C < D {
		goto ag
	}
	ai = C
ah:
	E = ai
ad:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(ak) < uint64(aj) {
		goto ai
	}
	u = 0
aj:
	al = 1048576
	if uint64(al) < uint64(u) {
		goto ak
	}
	am = al
al:
	if uint64(u) < uint64(E) {
		goto am
	}
	an = E
an:
	if af < an {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, af)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bC = Fn3720(m, p, 0)
	a = m.M
	O = bC
	goto d
ae:
	D = ag
	goto af
ag:
	ai = D
	goto ah
ai:
	u = int64(uint64(aj-ak) >> 2)
	goto aj
ak:
	am = u
	goto al
am:
	an = am
	goto an
ap:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[95]))))
	bD = Fn3718(m, L)
	a = m.M
	if bD == 0 {
		goto ab
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[11]))))
	N = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	if uint32(bE) <= uint32(i) {
		p = x
		goto i
	}
	goto ac
r:
	P = q
	goto s
j:
	b1 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>4)))) = uint8(y)
	goto a
x:
	if c&8191 != 0 {
		goto a
	}
	goto j
w:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[128]))
	R = bW + Q*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bX&8 == bV {
		aB = Q
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aB = bY
aq:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	b0 = base.I32_rem_u_s(c-aB<<13, bZ)
	if b0 == 0 {
		goto j
	}
	goto a
B:
	if d&4398046511104 != 0 {
		aE = b + 128
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
C:
	return
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aG = 0
		goto ar
	}
	aW = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(U, float64(0)) != 0 {
		goto as
	}
	aX = U
at:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ar:
	aH = aG
	goto E
as:
	aX = base.F64_add(U, aW)
	goto at
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto au
	}
	aS = 2147483647
av:
	if base.F64_ne(l, l) != 0 {
		goto aw
	}
	aT = aS
ax:
	aU = aT
	goto H
au:
	aS = -2147483648
	goto av
aw:
	aT = 0
	goto ax
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, l, c, n, G, H, I, i, J, K, L, o, N int32
	var O, p, q, j, g, P, Q, R, S, f, T, r, h, s, k, U int32
	var V, W, X, t, u, Y, Z, v, aa, ab, ac, ad, ae int32
	var af, ag, w, d, x, y, z, ah, ai, aj, ak, al, am, an, ao, ap int64
	var e, A, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, C float64
	D = m.G0
	b = D - 272
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != 11 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn1572(m, b+256, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = base.I32_trunc_sat_f64_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = c + base.I32_trunc_sat_f64_u(aC)
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_sub(base.F64_convert_i32_u(H), base.F64_convert_i32_s(I))
	i = c + l
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(J) < 2 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 < uint32(K) {
		goto i
	}
h:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	N = Fn3801(m, b+144, b+128)
	a = m.M
	if N == -1 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn1571(m, b+256, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	aD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[11]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if uint32(P) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = g + q
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(R)
	f = g
k:
	T = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	h = r + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	s = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, r+s, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(f)
	k = c + f
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1573(m, b+256, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(aF, float64(0)) != 0 {
		goto m
	}
	C = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 272
	return
g:
	Fn3696(m, 42, 58864)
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
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(c+L)+8))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		o = b + 256
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
o:
	Fn3696(m, 42, 54920)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = float64(0)
	goto n
j:
	S = Fn3698(m, q, 72)
	a = m.M
	f = S
	goto k
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2174(m, b+256, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
m:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+X)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	if al != 11 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aE))+8))
	if u == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Y = Fn2102(m, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(Y)
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	v = Fn2103(m, b+48, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+u+v<<2)))
	if ab != 0 {
		goto l
	}
f:
	goto p
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	goto d
q:
	if e&4398046511104 != 0 {
		t = b + 256
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
}
func Fn2258(m *base.Module, l0 int32) {
	a := m.M
	var O, b, P, Q, t, u, v, o, h, R, S, T, U, e, V, w int32
	var i, x, W, c, X, f, y, j, Y, Z, aa, ab, ac, ad, k, ae int32
	var z, af, ag, ah, ai, aj, ak, A, B, p, q, C, al, r, l, g int32
	var s, am, an, ao, D, E, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, F int32
	var n, aA, aB, G, aC, aD, aE, aF, aG, d, H, I, aH, aI, aJ, aK int64
	var aL, aM, J, aN, aO, K, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, L, N float64
	_, _ = aa, ah
	O = m.G0
	b = O - 4368
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(P-(b+240)) < 131073 {
		goto g
	}
	Fn1428(m, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[11]))))
	o = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if uint32(R) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = h + v
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = 72
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(T)
	e = h
k:
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	i = w + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	x = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	base.MemoryFill(m, w+x, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e+c))) = W
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	aA = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn2476(m, b+224, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+232)))
	if G != 7 {
		k = 0
		goto d
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(aX)
	y = c + f
	j = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if j == 0 {
		k = f
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Y = Fn1797(m, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		k = f
		goto d
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, _consts[131]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ac+j*24)+22)))
	if ad == 0 {
		goto l
	}
	k = f
d:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn1595(m, b+2320, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	z = base.I32_trunc_sat_f64_u(aY)
	af = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = t
	B = k
	p = af
	q = 65536
	C = z
m:
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	if p == 0 {
		goto n
	}
	r = c + C
	aZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	l = 0
	g = A + c + 4
	s = c
o:
	if q != 65536 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(am) <= uint32(l) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+ao)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
r:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	if q == ar {
		goto c
	}
	if G != 7 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, _consts[132]))
	if as == al {
		goto c
	}
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn1878(m, b+176, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(J+-1) {
		goto t
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto c
	}
b:
	F = l + 1
	if p != F {
		l = F
		g = g + 12
		s = s + 8
		goto o
	}
n:
	m.G0 = b + 4368
	return
a:
	return
j:
	U = Fn3698(m, v, 72)
	a = m.M
	e = U
	goto k
l:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[131]))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj+j*24)+8))
	A = ak + 8
	B = f
	p = ag
	q = j
	C = 0
	goto m
e:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = I
	goto f
p:
	E = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+E))))
	if ap&E == 0 {
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if H == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aq)
	goto r
q:
	if d&4398046511104 != 0 {
		D = b + 2320
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
c:
	if 33030144 <= uint32(b+2320) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(av-(b+2320)) < 131073 {
		goto h
	}
	Fn1428(m, b+2320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = K
	if aG != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(ax)
i:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn2467(m, b+2288, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	if J == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	au = Fn3682(m, b+64)
	a = m.M
	if au == 0 {
		goto b
	}
	goto c
u:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	Fn2466(m, b+2304, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, f, C, D, E, F int32
	var c, g, h, G, H, I, J, K, L, N, O, e, P, Q, R, S int64
	var T, U, i, V, W, j, k, X, Y, Z, aa, l, n, ab, ac, o int64
	var d, p, q, ad, ae, af, ag int64
	var ah, ai, r, s, aj float64
	t = m.G0
	b = t - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+528)) < 131073 {
		goto d
	}
	Fn1428(m, b+528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	g = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	Fn2242(m, l0, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto f
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto e
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn2371(m, b+432, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 7 {
		goto g
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto b
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn2465(m, b+416, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(i+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	m.G0 = b + 2576
	return
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn1766(m, b+512, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	n = 4690647445976121344
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn1711(m, b+496, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	q = 4679806811082063872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1516(m, b+352, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn3694(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if i == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	B = Fn3682(m, b+144)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	goto i
}
func Fn2315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var l, n, d, o, L, N int32
	var c, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, p, ab int64
	var ac, q, g, ad, ae, r, s, af, ag, t, e, u, ah, ai, aj, ak int64
	var v, al, am, an int64
	var ao, ap, i, h, j, aq, k, f, ar, as float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(x-(b+368)) < 131073 {
		goto c
	}
	Fn1428(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn2273(m, b+352, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn3776(m, 403104)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn3808(m, b+336, b+176, 401952, 1716128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if C != 0 {
		goto d
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto d
	}
	i = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	j = i
g:
	if base.F64_eq(j, float64(0)) != 0 {
		goto e
	}
	f = j
	e = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	J = Fn3776(m, 403176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn2271(m, b+304, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 2
	Fn1512(m, b+256, l)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = n + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = f
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = as
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	if o != 0 {
		goto h
	}
	L = Fn3776(m, 403240)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(L)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn2021(m, b+256, b+16, 1701368, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = b + 2416
	return
a:
	return
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn2293(m, b+256, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	af = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn2472(m, b+240, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	I = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if I|base.I32_trunc_sat_f64_u(aq) != 0 {
		goto j
	}
	k = float64(1)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = k
	f = k
	e = t
	goto b
l:
	if base.I32_wrap_i64(g) != 1 {
		f = h
		e = g
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = h
		e = g
		goto b
	}
	goto e
m:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn1975(m, b+320, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if g != 1 {
		goto l
	}
	j = h
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(A)
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn3808(m, l0, b+160, 401952, 1716200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn2269(m, b+288, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aa != 1 {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.F64_add(ap, float64(1))
	goto f
j:
	k = float64(7)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
}
func Fn2353(m *base.Module, l0 int32) {
	b := m.M
	var C, a, D, E, F, G, H, I, J, l, n, c, o, K, L int32
	var p, d, q, e, r, s, t, u, f, N, v, g, w, h, O, x int64
	var i, y, j, P, z, k, A, Q, R, B, S, T, U int64
	var V, W, X, Y, Z, aa float64
	C = m.G0
	a = C - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(D-(a+512)) < 131073 {
		goto b
	}
	Fn1428(m, a+512)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	p = 4692062380002115584
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	q = 4689989938022711296
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	Fn2328(m, a+496, a+240, a+224, a+208)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 4692079010115485696
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	s = 67
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	t = 4689989938022711296
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = u
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	V = *(*float64)(unsafe.Add(b, uint32(a)+496))
	N = *(*int64)(unsafe.Add(b, uint32(a)+504))
	Fn2328(m, a+496, a+192, a+176, a+160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 4692214387484655616
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	w = 4689989938022711296
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	W = *(*float64)(unsafe.Add(b, uint32(a)+496))
	O = *(*int64)(unsafe.Add(b, uint32(a)+504))
	Fn2328(m, a+496, a+144, a+128, a+112)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = 4692221809188143104
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = x
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i
	y = 4689989938022711296
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	X = *(*float64)(unsafe.Add(b, uint32(a)+496))
	P = *(*int64)(unsafe.Add(b, uint32(a)+504))
	Fn2328(m, a+496, a+96, a+80, a+64)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = 4692231704792793088
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	A = 4689989800583757824
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	Y = *(*float64)(unsafe.Add(b, uint32(a)+496))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+504))
	Fn2241(m, a+496, a+48, a+32)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+496))
	R = *(*int64)(unsafe.Add(b, uint32(a)+504))
	l = 5
	Fn1512(m, l0, l)
	b = m.M
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	aa = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = n + base.I32_trunc_sat_f64_u(aa)
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(Q)
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(O)
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(P)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(R)
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = W
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = V
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = X
	*(*float64)(unsafe.Add(b, uint32(c)+48)) = Y
	*(*float64)(unsafe.Add(b, uint32(c)+56)) = Z
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(l)
	o = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[138])))
	if o != 0 {
		goto c
	}
	K = Fn3776(m, 494296)
	b = m.M
	B = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(K)
	S = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn2021(m, a+496, a+16, 1702880, a)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = a + 2560
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(o)
	goto d
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, s, O, t, u, v, p, g, P, Q, R, d, h int32
	var w, S, T, x, y, z, q, i, U, V, W, e, j, A, X, Y int32
	var Z, aa, ab, B, C, ac, ad, ae, k, af, ag, ah, D, E, F, r int32
	var l, ai, aj, ak, f, n, G, al int32
	var o, am, an, H, ao, ap, aq, ar, as, I, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, J, aM int64
	var aN, aO int64
	var aP float64
	_ = ag
	K = m.G0
	b = K - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+368)) < 131073 {
		goto c
	}
	Fn1428(m, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if s == 195 {
		goto g
	}
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn3808(m, b+352, b+128, 497472, 1724992)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if Z == 6 {
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn2464(m, b+288, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
b:
	m.G0 = b + 2464
	return
a:
	return
g:
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[11]))))
	r = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if uint32(ai) <= uint32(l) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = l + F
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l)>>4)))) = uint8(E)
	f = l
k:
	n = ah + f
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn3770(m, f, G, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	Fn1709(m, l0, b+256, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[11]))))
	q = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	U = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if uint32(U) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12]))) = i + z
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(y)
	e = i
m:
	j = T + e
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	Fn3770(m, e, A, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(e)
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	Fn1759(m, l0, b+208, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	u = 72
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[11]))))
	p = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if uint32(P) <= uint32(g) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))) = g + v
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(u)
	d = g
o:
	h = O + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn3770(m, d, w, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(d)
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	Fn1701(m, l0, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	R = Fn3698(m, v, u)
	a = m.M
	d = R
	goto o
l:
	W = Fn3698(m, z, y)
	a = m.M
	e = W
	goto m
p:
	ae = m.G0
	k = ae - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561850
	af = *(*int32)(unsafe.Add(a, _consts[98]))
	ag = Fn3670(m, af, 33561868, k)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	B = base.I32_trunc_sat_f64_u(aP)
	C = *(*int32)(unsafe.Add(a, uint32(ab+B)))
	if 2647 <= uint32(C) {
		goto p
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[139])))
	m.T0[ac].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(B)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
j:
	ak = Fn3698(m, F, E)
	a = m.M
	f = ak
	goto k
}
func Fn3695(m *base.Module) {
	a := m.M
	var p, ab, b, B, C, D, E, F, ac, ad, G, f, s, H, q, h int32
	var ae, af, r, t, ag, ah, ai, I, e, aj, u, ak, al, am, J, an int32
	var K, ao, ap, v, k, aq, ar, l, L, N, O, P, as, Q, R, w int32
	var S, T, at, x, au, av, aw, ax, ay, az, aA, aB int32
	var U, V, W, d, i, aC, aD, g, X, aE, aF, aG, aH, aI, aJ, aK int64
	var n, y int64
	var Y, Z, aa, c, z, aL, aM, j, aN, aO, aP, o, A float64
	_, _, _, _, _ = ae, aj, an, ay, aB
	p = 0
	ab = m.G0
	b = ab - 128
	m.G0 = b
	B = -1
	U = 0
	Y = float64(0)
	C = p
	D = p
	E = p
	F = p
i:
	if B == 1 {
		goto j
	}
	ac = 0
	V = *(*int64)(unsafe.Add(a, _consts[44]))
	Z = *(*float64)(unsafe.Add(a, _consts[43]))
	ad = *(*int32)(unsafe.Add(a, _consts[140]))
	if ad == ac {
		y = V
		A = Z
		goto b
	}
	G = 0
	W = V
	aa = Z
	f = b + 56
k:
	s = G
	d = W
	c = aa
	H = D
	q = E
	h = F
e:
	switch s {
	case 0:
		goto l
	default:
	}
	if H != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1590(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[140]))
	if aA == az {
		y = n
		A = o
		goto b
	}
	s = 0
	d = n
	c = o
	goto e
b:
	aB = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = y
	*(*float64)(unsafe.Add(a, _consts[43])) = A
	m.G0 = b + 128
	return
j:
	G = 1
	W = U
	aa = Y
	f = C
	goto k
m:
	if d != 38 {
		n = d
		o = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		n = 38
		o = c
		goto c
	}
	ay = 0
	aK = *(*int64)(unsafe.Add(a, _consts[44]))
	aP = *(*float64)(unsafe.Add(a, _consts[43]))
	n = aK
	o = aP
	goto c
n:
	as = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = L + e*164
	P = b + 28
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	s = 1
	H = 0
	q = e
	h = N
	goto e
s:
	v = K
t:
	if v != 0 {
		goto u
	}
	k = 8
v:
	if k <= e {
		v = k
		goto t
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	l = Fn1424(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[141]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*float64)(unsafe.Add(a, _consts[142]))
	t = r + base.I32_trunc_sat_f64_u(aL)
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ag) < 6 {
		j = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ah) < 6 {
		j = z
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(r+ai)+40))
	if i == 0 {
		j = z
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	j = base.F64_reinterpret_i64(i)
a:
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aN = *(*float64)(unsafe.Add(a, uint32(b)+64))
	u = r + base.I32_trunc_sat_f64_u(aN)
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) < 5 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(al) <= 4 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+am)+32))
	if g != 0 {
		goto x
	}
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
d:
	an = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[140])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[142])) = aF
	*(*int32)(unsafe.Add(a, _consts[38])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	L = ao
	N = h
	goto f
w:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		I = b + 80
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		aM = *(*float64)(unsafe.Add(a, uint32(b)+80))
		j = aM
		goto a
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
x:
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	k = v << 1
	goto v
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = int32(aI)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == S {
		goto y
	}
	x = 0
z:
	if x != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+124))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		aO = *(*float64)(unsafe.Add(a, uint32(b)+104))
		av = *(*int32)(unsafe.Add(a, uint32(b)+100))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
		B = x
		U = aJ
		Y = aO
		C = au
		D = R
		E = av
		F = aw
		goto i
	}
	Fn21(m, w, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = T
	goto z
}
func Fn3736(m *base.Module, l0 int32) {
	a := m.M
	var d, J, at, au, c, b, aS, av, aT, K, aU, aV, aW, aX, aY, L int32
	var aw, ax, N, aZ, O, ay, az, e, s, P, a0, Q, a1, a2, R, S int32
	var h, a3, a4, a5, T, a6, t, aA, a7, U, V, i, a8, a9, ba, W int32
	var aB, bb, aC, aD, aE, bc, j, aF, bd, be, bf, bg, bh, X, aG, aH int32
	var u, bi, bj, Y, v, bk, bl, bm, Z, bn, bo, aI, bp, bq, br, bs int32
	var bt, bu, bv, k, l, aJ, aa, aK, f, w, ab, bw, ac, bx, by, ad int32
	var ae, n, bz, bA, bB, af, bC, x, aL, bD, ag, ah, o, bE, bF, bG int32
	var ai, aM, aj, ak, aN, aO, g, y, al, bH, am, bI, bJ, an, ao, p int32
	var bK, bL, bM, ap, bN, z, aP, bO, aq, ar, q, bP, bQ, bR, as, aQ int32
	var bS, bT, A, bU, r, bV, bW, aR, B, C int64
	var D, bX, E, bY, F, bZ, G, b0, H, b1, I, b2 float64
	_, _, _, _, _, _, _ = a2, a7, br, by, bD, bJ, bO
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	J = d + l0
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(at) < uint32(au) {
		goto q
	}
	c = au
r:
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b != l0+16 {
		goto s
	}
	if l0 < 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	av = int32(uint32(l0) >> 5)
	bS = *(*int64)(unsafe.Add(a, uint32(aS+av&67108608+av&224)))
	if int64(uint64(bS)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, _consts[127]))
	K = int32(uint32(l0) >> 13)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+K))))
	switch aU + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	return
q:
	c = at
	goto r
s:
	if b < 1 {
		goto a
	}
	bb = 0
	aC = *(*int32)(unsafe.Add(a, _consts[75]))
	aD = int32(uint32(b) >> 5)
	bU = *(*int64)(unsafe.Add(a, uint32(aC+aD&67108608+aD&224)))
	aE = int32(uint32(b) >> 4)
	r = int64(1) << (uint(base.I64_extend_i32_u(aE)) % 64)
	if bU&r == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, _consts[127]))
	j = int32(uint32(b) >> 13)
	aF = bc + j
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bd + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		X = bb
	}
j:
	aG = 3
	aH = int32(uint32(X) >> (uint(aG) % 32))
	u = aC + int32(uint32(b)>>8)&8388604<<(uint(aG)%32)
	bV = *(*int64)(unsafe.Add(a, uint32(u)))
	if bV&r == 0 {
		goto f
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[76]))
	if bj == bi {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if bW&r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
z:
	aR = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aR&r != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aR | r
f:
	if uint32(c) < uint32(aH) {
		goto A
	}
	Y = aH
B:
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	if v != 0 {
		goto C
	}
	k = d
	l = 0
e:
	if Y == 0 {
		goto a
	}
	aJ = Y
	aa = k + b
D:
	B = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(B) < 18444492273895866368 {
		goto b
	}
	aK = base.I32_wrap_i64(int64(uint64(B) >> 43))
	f = aK & 255
	if uint32(f) < 3 {
		goto b
	}
	w = base.I32_wrap_i64(B)
	if f != 4 {
		goto E
	}
	if B&4398046511104 == 0 {
		goto b
	}
	F = base.F64_add(base.F64_convert_i32_u(w), float64(2.251799813685248e+15))
	ab = 4
	bw = *(*int32)(unsafe.Add(a, _consts[143]))
	if bw != 0 {
		goto F
	}
	Fn3711(m, F, ab)
	a = m.M
b:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		aa = aa + 8
		goto D
	}
	goto a
k:
	if N == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[70]))
	O = d + b
	ay = N
G:
	A = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(A) < 18444492273895866368 {
		goto c
	}
	az = base.I32_wrap_i64(int64(uint64(A) >> 43))
	e = az & 255
	if uint32(e) < 3 {
		goto c
	}
	s = base.I32_wrap_i64(A)
	if e != 4 {
		goto H
	}
	if A&4398046511104 == 0 {
		goto c
	}
	D = base.F64_add(base.F64_convert_i32_u(s), float64(2.251799813685248e+15))
	P = 4
	a0 = *(*int32)(unsafe.Add(a, _consts[143]))
	if a0 != 0 {
		goto I
	}
	Fn3711(m, D, P)
	a = m.M
c:
	aB = ay + -1
	if aB != 0 {
		O = O + 8
		ay = aB
		goto G
	}
	goto a
t:
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	if uint64(bT) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	N = c
	goto k
l:
	if uint32(L) <= 15 {
		goto a
	}
	aw = int32(uint32(L+-16) >> 3)
	if uint32(c) < uint32(aw) {
		goto J
	}
	ax = aw
K:
	N = ax
	goto k
v:
	aX = *(*int32)(unsafe.Add(a, _consts[128]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+K*12)+8))
	L = aY << 13
	goto l
u:
	aV = *(*int32)(unsafe.Add(a, _consts[128]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+K*12))))
	L = aW
	goto l
J:
	ax = c
	goto K
H:
	if s == 0 {
		goto c
	}
	if uint32(aZ) <= uint32(s) {
		goto L
	}
	if az&127 == 67 {
		goto c
	}
L:
	E = base.F64_convert_i32_u(s)
	a6 = *(*int32)(unsafe.Add(a, _consts[143]))
	if a6 != 0 {
		goto M
	}
	Fn3711(m, E, e)
	a = m.M
m:
	goto c
I:
	Q = base.I32_trunc_sat_f64_s(D)
	if Q == 0 {
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
	if Q < 1 {
		goto N
	}
	if !(uint32(Q) < uint32(a1)) {
	}
N:
	a2 = 0
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S == 16 {
		h = R << 4
		a3 = 0
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))) = a3
		a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = P
		bX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = D
		*(*int32)(unsafe.Add(a, _consts[85])) = (R + 1) & 15
		Fn3711(m, bX, a4)
		a = m.M
		goto c
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144]))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87]))) = P
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[86]))) = D
	goto c
M:
	t = base.I32_trunc_sat_f64_s(E)
	if t != 0 {
		goto O
	}
	if e != 4 {
		goto g
	}
O:
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	if e&-129 != 67 {
		goto P
	}
	if uint32(t) < uint32(aA) {
		goto g
	}
P:
	if t < 1 {
		goto Q
	}
	if !(uint32(t) < uint32(aA)) {
	}
Q:
	a7 = 0
	U = *(*int32)(unsafe.Add(a, _consts[85]))
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	if V != 16 {
		goto R
	}
	i = U << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = e
	bY = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = E
	*(*int32)(unsafe.Add(a, _consts[85])) = (U + 1) & 15
	Fn3711(m, bY, a9)
	a = m.M
	goto m
g:
	goto m
R:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144]))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87]))) = e
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[86]))) = E
	goto g
w:
	aj = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(aj) <= uint32(b) {
		goto a
	}
	if uint64(base.I64_extend_i32_u(aj)) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	if c == 0 {
		goto a
	}
	ak = d + b
	aN = c
S:
	C = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(C) < 18444492273895866368 {
		goto d
	}
	aO = base.I32_wrap_i64(int64(uint64(C) >> 43))
	g = aO & 255
	if uint32(g) < 3 {
		goto d
	}
	y = base.I32_wrap_i64(C)
	if g != 4 {
		goto T
	}
	if C&4398046511104 == 0 {
		goto d
	}
	H = base.F64_add(base.F64_convert_i32_u(y), float64(2.251799813685248e+15))
	al = 4
	bH = *(*int32)(unsafe.Add(a, _consts[143]))
	if bH != 0 {
		goto U
	}
	Fn3711(m, H, al)
	a = m.M
d:
	aQ = aN + -1
	if aQ != 0 {
		ak = ak + 8
		aN = aQ
		goto S
	}
	goto a
y:
	bg = *(*int32)(unsafe.Add(a, _consts[128]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j*12)+8))
	X = bh << 13
	goto j
x:
	be = *(*int32)(unsafe.Add(a, _consts[128]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+j*12))))
	X = bf
	goto j
A:
	Y = c
	goto B
C:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bk + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		k = d
		l = v
		goto e
	}
n:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	bt = 250
	*(*uint8)(unsafe.Add(a, uint32(bs+aE))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, _consts[70]))
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	k = bv
	l = bu
	goto e
W:
	if b&8191 != 0 {
		k = d
		l = v
		goto e
	}
	goto n
V:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[128]))
	Z = bm + j*12
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if bn&8 == bl {
		aI = j
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = bo
X:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bq = base.I32_rem_u_s(b-aI<<13, bp)
	if bq == 0 {
		goto n
	}
	k = d
	l = v
	goto e
E:
	if w == 0 {
		goto b
	}
	if uint32(l) <= uint32(w) {
		goto Y
	}
	if aK&127 == 67 {
		goto b
	}
Y:
	G = base.F64_convert_i32_u(w)
	bC = *(*int32)(unsafe.Add(a, _consts[143]))
	if bC != 0 {
		goto Z
	}
	Fn3711(m, G, f)
	a = m.M
o:
	goto b
F:
	ac = base.I32_trunc_sat_f64_s(F)
	if ac == 0 {
	}
	bx = *(*int32)(unsafe.Add(a, _consts[70]))
	if ac < 1 {
		goto aa
	}
	if !(uint32(ac) < uint32(bx)) {
	}
aa:
	by = 0
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
	if ae == 16 {
		n = ad << 4
		bz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))) = ab
		bZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))) = F
		*(*int32)(unsafe.Add(a, _consts[85])) = (ad + 1) & 15
		Fn3711(m, bZ, bA)
		a = m.M
		goto b
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144]))) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87]))) = ab
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[86]))) = F
	goto b
Z:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto ab
	}
	if f != 4 {
		goto h
	}
ab:
	aL = *(*int32)(unsafe.Add(a, _consts[70]))
	if f&-129 != 67 {
		goto ac
	}
	if uint32(x) < uint32(aL) {
		goto h
	}
ac:
	if x < 1 {
		goto ad
	}
	if !(uint32(x) < uint32(aL)) {
	}
ad:
	bD = 0
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	ah = *(*int32)(unsafe.Add(a, _consts[84]))
	if ah != 16 {
		goto ae
	}
	o = ag << 4
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87]))) = f
	b0 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = G
	*(*int32)(unsafe.Add(a, _consts[85])) = (ag + 1) & 15
	Fn3711(m, b0, bF)
	a = m.M
	goto o
h:
	goto o
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144]))) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87]))) = f
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[86]))) = G
	goto h
T:
	if y == 0 {
		goto d
	}
	if uint32(aj) <= uint32(y) {
		goto af
	}
	if aO&127 == 67 {
		goto d
	}
af:
	I = base.F64_convert_i32_u(y)
	bN = *(*int32)(unsafe.Add(a, _consts[143]))
	if bN != 0 {
		goto ag
	}
	Fn3711(m, I, g)
	a = m.M
p:
	goto d
U:
	am = base.I32_trunc_sat_f64_s(H)
	if am == 0 {
	}
	bI = *(*int32)(unsafe.Add(a, _consts[70]))
	if am < 1 {
		goto ah
	}
	if !(uint32(am) < uint32(bI)) {
	}
ah:
	bJ = 0
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	ao = *(*int32)(unsafe.Add(a, _consts[84]))
	if ao == 16 {
		p = an << 4
		bK = 0
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144]))) = bK
		bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))) = al
		b1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[86]))) = H
		*(*int32)(unsafe.Add(a, _consts[85])) = (an + 1) & 15
		Fn3711(m, b1, bL)
		a = m.M
		goto d
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ao + 1
	ap = (an + ao) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144]))) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[87]))) = al
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[86]))) = H
	goto d
ag:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto ai
	}
	if g != 4 {
		goto i
	}
ai:
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	if g&-129 != 67 {
		goto aj
	}
	if uint32(z) < uint32(aP) {
		goto i
	}
aj:
	if z < 1 {
		goto ak
	}
	if !(uint32(z) < uint32(aP)) {
	}
ak:
	bO = 0
	aq = *(*int32)(unsafe.Add(a, _consts[85]))
	ar = *(*int32)(unsafe.Add(a, _consts[84]))
	if ar != 16 {
		goto al
	}
	q = aq << 4
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))) = g
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = I
	*(*int32)(unsafe.Add(a, _consts[85])) = (aq + 1) & 15
	Fn3711(m, b2, bQ)
	a = m.M
	goto p
i:
	goto p
al:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ar + 1
	as = (aq + ar) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144]))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87]))) = g
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[86]))) = I
	goto i
}
func Fn3749(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, b, bv, ad, ae, af, u, bw, bx, ag, by, bz, D, bA, bB, bC int32
	var E, bD, bE, ah, bF, bG, bH, bI, bJ, ai, k, bK, bL, aj, l, F int32
	var bM, G, n, H, ak, v, w, al, bN, bO, I, am, o, x, J, bP int32
	var an, K, ao, p, y, ap, bQ, L, q, N, f, bR, aq, ar, as, at int32
	var au, av, aw, ax, bS, O, ay, bT, bU, c, P, Q, g, bV, az, aA int32
	var aB, aC, aD, aE, aF, aG, bW, R, aH, bX, bY, h, S, aI, aJ, bZ int32
	var T, b0, z, b1, aK, b2, b3, b4, A, b5, b6, b7, b8, b9, aL, aM int32
	var i, ca, aN, aO, aP, aQ, aR, aS, aT, aU, cb, U, aV, cc, cd, j int32
	var V, aW, r, B, aX, aY, ce, aZ, cf, a0, cg, ch, a1, ci, a2, a3 int32
	var cj, W int32
	var ck, s, cl, cm, a4, cn, d, co, a5, a6, X, a7, a8, a9, ba, bb int64
	var cp, bc, cq, cr, Y, bd, be, bf, bg, bh, cs, bi, ct, cu, bj, cv int64
	var cw, cx, Z, bk, bl, bm, bn, bo, cy, bp, cz, cA int64
	var bq, cB, br, e, C, aa, t, bs, ab, ac, bt, cC, cD float64
	_, _ = ce, ci
	bu = m.G0
	b = bu - 64
	m.G0 = b
	if l0 < 1 {
		goto i
	}
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	ae = int32(uint32(l0) >> 5)
	ck = *(*int64)(unsafe.Add(a, uint32(ad+ae&67108608+ae&224)))
	af = int32(uint32(l0) >> 4)
	s = int64(1) << (uint(base.I64_extend_i32_u(af)) % 64)
	if ck&s == 0 {
		W = bv
		goto e
	}
	u = ad + int32(uint32(l0)>>8)&8388604<<3
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	if cl&s == 0 {
		goto f
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[76]))
	if bx == bw {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if cm&s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a4&s != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a4 | s
f:
	ag = 0
	by = *(*int32)(unsafe.Add(a, _consts[70]))
	if by == ag {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[127]))
	D = int32(uint32(l0) >> 13)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+D))))
	switch bA + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	bK = *(*int32)(unsafe.Add(a, _consts[76]))
	if bK == bJ {
		w = ag
		goto B
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	if uint32(k) < uint32(aj) {
		goto C
	}
	l = aj
D:
	if uint32(k) < uint32(l) {
		goto E
	}
	F = k
F:
	bM = *(*int32)(unsafe.Add(a, _consts[75]))
	G = l0 + l<<4 + ai + 16
	n = l
G:
	if F != n {
		goto H
	}
	v = F
j:
	*(*int32)(unsafe.Add(a, _consts[145])) = v
	w = v
B:
	if uint32(k) <= uint32(w) {
		goto i
	}
	al = 0
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[3]))
	I = l0 + w<<4 + 16
	am = k - w
	o = bN
	x = bO
J:
	J = x + I
	d = *(*int64)(unsafe.Add(a, uint32(J+-8)))
	if 18444492273895866367 < uint64(d) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bq = base.F64_reinterpret_i64(d)
	p = bP
	y = 1
	C = bq
	aa = bq
k:
	ap = base.I32_trunc_sat_f64_s(aa)
	if ap < 1 {
		L = p
		q = y
		t = C
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ap) < uint32(bQ) {
		Q = p
		goto L
	}
	L = p
	q = y
	t = C
l:
	N = 1
	if uint32(q) < 3 {
		c = N
		goto a
	}
	if q != 4 {
		bs = t
		goto M
	}
	if base.F64_lt(t, float64(2.251799813685248e+15)) != 0 {
		c = N
		goto a
	}
	bs = base.F64_add(t, float64(-2.251799813685248e+15))
M:
	f = base.I32_trunc_sat_f64_s(bs)
	if f == 0 {
		c = N
		goto a
	}
	if f < 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(bR) <= uint32(f) {
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[146]))
	if ar == aq {
		c = aq
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[147]))
	au = ar + -1
	X = base.I64_extend_i32_u(f)<<8 | base.I64_extend_i32_u(q&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(X)>>(uint(a7)%64)) ^ X) * -49064778989728563
	av = au & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(at+av<<3)))
	if a9 == 0 {
		c = as
		goto a
	}
	aw = av
	ba = a9
N:
	if ba != X {
		goto O
	}
	P = 1
n:
	if P == 0 {
		r = o
		B = x
		goto g
	}
	Q = L
L:
	if Q == 0 {
		r = o
		B = x
		goto g
	}
	ab = base.F64_convert_i32_u(Q)
	g = base.I32_trunc_sat_f64_s(ab)
	if g == 0 {
		h = 1
		goto b
	}
	if g < 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(bV) <= uint32(g) {
		goto o
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[146]))
	if aA == az {
		h = az
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[147]))
	aD = aA + -1
	Y = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(Y)>>(uint(bd)%64)) ^ Y) * -49064778989728563
	aE = aD & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aC+aE<<3)))
	if bf == 0 {
		h = aB
		goto b
	}
	aF = aE
	bg = bf
P:
	if bg != Y {
		goto Q
	}
	S = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ab
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	aI = b + 16
	aJ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[81]))
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	if T == aJ {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(aI)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 != 4 {
		bt = ac
		goto R
	}
	if base.F64_lt(ac, float64(2.251799813685248e+15)) != 0 {
		z = 0
		goto S
	}
	bt = base.F64_add(ac, float64(-2.251799813685248e+15))
R:
	z = base.I32_trunc_sat_f64_s(bt)
S:
	b1 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(z) < uint32(aK) {
		A = b1
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(b3) <= uint32(z) {
		A = b2
		goto q
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(z)>>3)&536870910))))
	A = b4
q:
	*(*int32)(unsafe.Add(a, _consts[81])) = A
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	if A != 0 {
		goto h
	}
	b5 = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(T+b5))))
	*(*int32)(unsafe.Add(a, _consts[81])) = b6
h:
	cC = *(*float64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3711(m, cC, b7)
	a = m.M
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if b9 == b8 {
		goto T
	}
	Fn3747(m)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, _consts[81])) = bZ
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	if S != 0 {
		r = o
		B = aL
		goto g
	}
	aM = 1
	i = base.I32_trunc_sat_f64_s(ab)
	if i == 0 {
		j = aM
		goto c
	}
	if i < 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ca) <= uint32(i) {
		goto r
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[146]))
	if aO == aN {
		j = aN
		goto c
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[147]))
	aR = aO + -1
	Z = base.I64_extend_i32_u(i)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bk = 33
	bl = (int64(uint64(Z)>>(uint(bk)%64)) ^ Z) * -49064778989728563
	aS = aR & base.I32_wrap_i64(int64(uint64(bl)>>(uint(bk)%64))^bl)
	bm = *(*int64)(unsafe.Add(a, uint32(aQ+aS<<3)))
	if bm == 0 {
		j = aP
		goto c
	}
	aT = aS
	bn = bm
U:
	if bn != Z {
		goto V
	}
	V = 1
s:
	if V != 0 {
		goto W
	}
	aW = o
X:
	r = aW
	B = aL
g:
	aX = am + -1
	if aX != 0 {
		I = I + 16
		am = aX
		o = r
		x = B
		goto J
	}
	if r == 0 {
		W = al
		goto e
	}
t:
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	if aY < 1 {
		goto Y
	}
	ce = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[82])) = aZ
	cf = *(*int32)(unsafe.Add(a, _consts[83]))
	a0 = cf + aZ<<3
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Fn3710(m, cg, ch)
	a = m.M
	goto t
e:
	m.G0 = b + 64
	return W
i:
	W = 0
	goto e
u:
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	bI = 252
	*(*uint8)(unsafe.Add(a, uint32(bH+af))) = uint8(bI)
	goto d
A:
	if l0&8191 != 0 {
		goto d
	}
	goto u
z:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[128]))
	E = bC + D*12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bD&8 == bB {
		ah = D
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ah = bE
Z:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bG = base.I32_rem_u_s(l0-ah<<13, bF)
	if bG == 0 {
		goto u
	}
	goto d
C:
	l = bL
	goto D
E:
	F = l
	goto F
aa:
	v = n
	goto j
H:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 1 {
		v = n
		goto j
	}
	ak = int32(uint32(H) >> 5)
	cn = *(*int64)(unsafe.Add(a, uint32(bM+ak&67108608+ak&224)+16))
	if int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&1 == 0 {
		G = G + 16
		n = n + 1
		goto G
	}
	goto aa
K:
	if d&4398046511104 == 0 {
		goto ab
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a6 = co
	e = cB
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = base.I32_wrap_i64(a6)
	if ao == 4 {
		goto ad
	}
	p = K
	y = ao
	C = e
	aa = e
	goto k
ab:
	a5 = int64(uint64(d)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	br = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = br
	a6 = a5
	e = br
	goto ac
ad:
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		L = K
		q = 4
		t = e
		goto l
	}
	p = K
	y = 4
	C = e
	aa = base.F64_add(e, float64(-2.251799813685248e+15))
	goto k
a:
	P = c
	goto n
m:
	bS = *(*int32)(unsafe.Add(a, _consts[75]))
	O = bS + int32(uint32(f)>>5)&134217696
	cp = *(*int64)(unsafe.Add(a, uint32(O)))
	ay = int32(uint32(f) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(ay)) % 64)
	if cp&bc == 0 {
		c = 0
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[76]))
	if bU == bT {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(cq&bc == 0) == 0 {
		goto v
	}
	P = 1
	goto n
O:
	ax = (aw + 1) & au
	bb = *(*int64)(unsafe.Add(a, uint32(at+ax<<3)))
	if base.B2i32(bb == 0) == 0 {
		aw = ax
		ba = bb
		goto N
	}
	c = as
	goto a
v:
	cr = *(*int64)(unsafe.Add(a, uint32(O)+8))
	c = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ay&63))%64))) & 1
	goto a
b:
	S = h
	goto p
o:
	bW = *(*int32)(unsafe.Add(a, _consts[75]))
	R = bW + int32(uint32(g)>>5)&134217696
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	aH = int32(uint32(g) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aH)) % 64)
	if cs&bi == 0 {
		h = 0
		goto b
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[76]))
	if bY == bX {
		goto w
	}
	ct = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(ct&bi == 0) == 0 {
		goto w
	}
	S = 1
	goto p
Q:
	aG = (aF + 1) & aD
	bh = *(*int64)(unsafe.Add(a, uint32(aC+aG<<3)))
	if base.B2i32(bh == 0) == 0 {
		aF = aG
		bg = bh
		goto P
	}
	h = aB
	goto b
w:
	cu = *(*int64)(unsafe.Add(a, uint32(R)+8))
	h = base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(aH&63))%64))) & 1
	goto b
c:
	V = j
	goto s
r:
	cb = *(*int32)(unsafe.Add(a, _consts[75]))
	U = cb + int32(uint32(i)>>5)&134217696
	cy = *(*int64)(unsafe.Add(a, uint32(U)))
	aV = int32(uint32(i) >> 4)
	bp = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	if cy&bp == 0 {
		j = 0
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[76]))
	if cd == cc {
		goto x
	}
	cz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(cz&bp == 0) == 0 {
		goto x
	}
	V = 1
	goto s
V:
	aU = (aT + 1) & aR
	bo = *(*int64)(unsafe.Add(a, uint32(aQ+aU<<3)))
	if base.B2i32(bo == 0) == 0 {
		aT = aU
		bn = bo
		goto U
	}
	j = aP
	goto c
x:
	cA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	j = base.I32_wrap_i64(int64(uint64(cA)>>(uint(base.I64_extend_i32_u(aV&63))%64))) & 1
	goto c
W:
	aW = aM
	goto X
Y:
	a1 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a1 == 0 {
		al = 1
		goto I
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (a2 + 1) & 15
	a3 = a2 << 4
	cD = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	cj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	Fn3711(m, cD, cj)
	a = m.M
	goto t
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, ar, o, v, g, p, as, e, J, q, K, r, a9, ba, at int32
	var L, au, av, bb, h, s, bc, bd, be, N, bf, w, O, i, bg, bh int32
	var bi, bj, bk, P, bl, bm, bn, bo, aw, x, Q, j, bp, bq, br, bs int32
	var bt, bu, bv, k, t, bw, bx, by, R, bz, y, S, l, bA, bB, bC int32
	var bD, bE, T, bF, bG, bH, bI, f, b, z, A, ax, ay, bJ, az, U int32
	var aA, V, B, aB, C, bK, aC, bL, bM, bN, aD, W, X, aE, aF, Y int32
	var Z, aG, bO, aH, u, c, n, aa, D, bP, aI, bQ, aJ, ab, aK, ac int32
	var E, F, ad, bR, bS, bT, bU, ae, af, aL, ag, ah, aM, bV, aN, ai int32
	var bW, bX, aO, aP, G, bY, bZ, b0, aj, b1, b2, ak, b3 int32
	var b4, b5 float64
	var b6, b7, b8, b9, ca, aQ, al, cb, cc, aR, aS, am, aT, an, aU, aV int64
	var H, aW, aX, aY, cd, ce, cf, aZ, ao, cg, ch, a0, a1, ap, a2, aq int64
	var a3, a4, I, a5, a6, a7, ci int64
	_, _, _, _, _, _, _ = bd, bl, bo, bx, bF, bI, bX
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = base.I32_trunc_sat_f64_u(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(v+o)))
	if g != 0 {
		goto i
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
j:
	m.G0 = d + 16
	return
i:
	p = base.B2i32(b6 == 67)
	as = v + ar
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	J = g + e
	q = *(*int32)(unsafe.Add(a, uint32(as)+4))
	K = v + q
	r = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e != a9 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(ba) < uint32(J) {
		goto b
	}
	if uint32(r) < uint32(p) {
		goto b
	}
	c = v
	n = q
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	aa = c + n
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bP != p {
		goto l
	}
	aI = g << (uint(p) % 32)
	if aI == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(aa+12)+int64(D<<(uint(p)%32))), c+o+4, aI)
m:
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = bQ
f:
	*(*int32)(unsafe.Add(a, uint32(ai+n))) = D + g
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW
	bX = 0
	aO = 58
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	bY = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bY) <= uint32(G) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = G + aP
	bZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(G)>>4)))) = uint8(aO)
	aj = G
o:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = aj + b2
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 58
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b1
	goto j
b:
	at = J << 1
	L = r | p
	au = at << (uint(L) % 32)
	av = int32(int64(au) + int64(int32(12)))
	if uint32(av) < 8193 {
		goto p
	}
	bb = m.G0
	h = bb - 32
	m.G0 = h
	s = av
g:
	bc = *(*int32)(unsafe.Add(a, _consts[70]))
	if bc != 0 {
		goto q
	}
	Fn3700(m)
	a = m.M
	goto g
a:
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	z = b + f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = at
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if L != r {
		goto r
	}
	ax = e << (uint(r) % 32)
	if ax == 0 {
		goto s
	}
	ay = 12
	base.MemoryCopy(m, int32(int64(z+ay)+int64(A<<(uint(r)%32))), b+q+ay, ax)
s:
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bJ
c:
	*(*int32)(unsafe.Add(a, uint32(u+f))) = A + e
	c = u
	n = f
	goto k
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(au)+int64(int32(19))))>>3))+uint32(_consts[95]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[11]))))
	Q = aw * 12
	j = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	if uint32(bp) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12]))) = j + x
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[14]))
	bs = 254
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(bs)
	if x == bq {
		f = j
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bu+j, bt, x)
	f = j
	goto a
u:
	f = P
	goto a
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cd = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cd) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[98]))
	bo = Fn3670(m, bn, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12]))) = i + w
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	bi = -2
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(i)>>4)))) = uint8(bi)
	if w == 0 {
		P = i
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bk+i, bj, w)
	P = i
	goto d
q:
	bd = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[99]))
	ca = *(*int64)(unsafe.Add(a, _consts[100]))
	aQ = b9 + ca
	al = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cb = *(*int64)(unsafe.Add(a, _consts[102]))
	if cb < 51 {
		an = al
		goto x
	}
	cc = *(*int64)(unsafe.Add(a, _consts[103]))
	aR = cc << 1
	aS = 134217728
	if aR < aS {
		goto y
	}
	am = aS
z:
	if al < am {
		goto A
	}
	aT = al
B:
	an = aT
x:
	aU = 134217728
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(aV) < uint64(aU) {
		goto C
	}
	H = 0
D:
	aW = 1048576
	if uint64(aW) < uint64(H) {
		goto E
	}
	aX = aW
F:
	if uint64(H) < uint64(an) {
		goto G
	}
	aY = an
H:
	if aQ < aY {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, aQ)
	a = m.M
I:
	if uint32(s) < 8193 {
		goto J
	}
	be = Fn3720(m, s, 0)
	a = m.M
	P = be
	goto d
y:
	am = aR
	goto z
A:
	aT = am
	goto B
C:
	H = int64(uint64(aU-aV) >> 2)
	goto D
E:
	aX = H
	goto F
G:
	aY = aX
	goto H
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[95]))))
	bf = Fn3718(m, N)
	a = m.M
	if bf == 0 {
		goto v
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[11]))))
	O = N * 12
	i = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	if uint32(bg) <= uint32(i) {
		s = w
		goto g
	}
	goto w
t:
	bv = m.G0
	k = bv - 32
	m.G0 = k
	t = x
h:
	bw = *(*int32)(unsafe.Add(a, _consts[70]))
	if bw != 0 {
		goto K
	}
	Fn3700(m)
	a = m.M
	goto h
L:
	f = T
	goto a
M:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bG
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	ci = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(ci) >> 20)
	bH = *(*int32)(unsafe.Add(a, _consts[98]))
	bI = Fn3670(m, bH, 33562026, k)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = k + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = l + y
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	bC = -2
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>4)))) = uint8(bC)
	if y == 0 {
		T = l
		goto e
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bE+l, bD, y)
	T = l
	goto e
K:
	bx = 0
	ce = *(*int64)(unsafe.Add(a, _consts[99]))
	cf = *(*int64)(unsafe.Add(a, _consts[100]))
	aZ = ce + cf
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cg = *(*int64)(unsafe.Add(a, _consts[102]))
	if cg < 51 {
		aq = ao
		goto O
	}
	ch = *(*int64)(unsafe.Add(a, _consts[103]))
	a0 = ch << 1
	a1 = 134217728
	if a0 < a1 {
		goto P
	}
	ap = a1
Q:
	if ao < ap {
		goto R
	}
	a2 = ao
S:
	aq = a2
O:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(a4) < uint64(a3) {
		goto T
	}
	I = 0
U:
	a5 = 1048576
	if uint64(a5) < uint64(I) {
		goto V
	}
	a6 = a5
W:
	if uint64(I) < uint64(aq) {
		goto X
	}
	a7 = aq
Y:
	if aZ < a7 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3719(m, aZ)
	a = m.M
Z:
	if uint32(t) < 8193 {
		goto aa
	}
	by = Fn3720(m, t, 0)
	a = m.M
	T = by
	goto e
P:
	ap = a0
	goto Q
R:
	a2 = ap
	goto S
T:
	I = int64(uint64(a3-a4) >> 2)
	goto U
V:
	a6 = I
	goto W
X:
	a7 = a6
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[95]))))
	bz = Fn3718(m, R)
	a = m.M
	if bz == 0 {
		goto M
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[11]))))
	S = R * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13])))
	if uint32(bA) <= uint32(l) {
		t = y
		goto h
	}
	goto N
r:
	if e == 0 {
		u = b
		goto c
	}
	az = e & 3
	if uint32(e) < 4 {
		X = 0
		goto ab
	}
	U = f + A<<1
	aA = 0
	V = q
ac:
	B = b + U
	aB = 12
	C = b + V
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C+aB))))
	*(*uint16)(unsafe.Add(a, uint32(B+aB))) = uint16(bK)
	aC = 14
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+13))))
	*(*uint16)(unsafe.Add(a, uint32(B+aC))) = uint16(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C+aC))))
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C+15))))
	*(*uint16)(unsafe.Add(a, uint32(B+18))) = uint16(bN)
	aD = 4
	W = aA + aD
	if e&-4 != W {
		U = U + 8
		aA = W
		V = V + aD
		goto ac
	}
	if az == 0 {
		u = b
		goto c
	}
	X = W
ab:
	aE = 1
	aF = 12
	Y = X + q + b + aF
	Z = f + X<<(uint(aE)%32) + A<<(uint(aE)%32) + b + aF
	aG = az
ad:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bO)
	aH = aG + -1
	if aH != 0 {
		Y = Y + 1
		Z = Z + 2
		aG = aH
		goto ad
	}
	u = b
	goto c
l:
	aJ = g & 3
	if uint32(g) < 4 {
		af = 0
		goto ae
	}
	ab = n + D<<1
	aK = 0
	ac = o
af:
	E = c + ab
	F = c + ac
	ad = 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F+ad))))
	*(*uint16)(unsafe.Add(a, uint32(E+12))) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+14))) = uint16(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+16))) = uint16(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+18))) = uint16(bU)
	ae = aK + ad
	if g&-4 != ae {
		ab = ab + 8
		aK = ae
		ac = ac + ad
		goto af
	}
	if aJ == 0 {
		ai = c
		goto f
	}
	af = ae
ae:
	aL = 1
	ag = af + o + c + 4
	ah = n + af<<(uint(aL)%32) + D<<(uint(aL)%32) + c + 12
	aM = aJ
ag:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bV)
	aN = aM + -1
	if aN != 0 {
		ag = ag + 1
		ah = ah + 2
		aM = aN
		goto ag
	}
	ai = c
	goto f
n:
	b0 = Fn3698(m, aP, aO)
	a = m.M
	aj = b0
	goto o
}
func Fn3792(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, b, bh, w, bi, c, ae, af, ag, h, x, y, bj, bk, bl, p int32
	var bm, z, A, ah, B, bn, ai, aj, bo, ak, k, bp, al, l, am, d int32
	var C, D, q, an, bq, ao, E, br, ap, aq, bs, e, ar, as, r, s int32
	var at, au, av, F, aw, ax, ay, bt, az, G, bu, bv, aA, H, aB, I int32
	var bw, J, aC, bx, aD, K, aE, L, aF, by, N, bz, aG, bA, f, aH int32
	var aI, t, aJ, bB, aK, O, bC, n, aL, aM, P, aN, Q, bD, R, aO int32
	var bE, aP, S, g, T, bF, aQ, aR, aS, U, aT, V, aU, W, bG, aV int32
	var aW, bH, aX, aY, aZ, a0, a1, X, a2, Y, a3, Z, bI, a4, i, aa int32
	var bJ, a5, o, bK, j int32
	var bL, u, a6, a7, bM, bN, bO, ab, a8, v, bP, bQ, bR, bS, ac, a9 int64
	var ba, bT, bb, ad, bc, bU, bV, bW, bX, bY, bZ, bd, be int64
	var bf, b0 float64
	_, _, _ = br, bz, bC
	bg = m.G0
	b = bg - 176
	m.G0 = b
	bh = Fn3791(m, l0, b+168, b+164)
	a = m.M
	if bh == 0 {
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = 0
	u = bL
k:
	a6 = 10
	a7 = base.I64_div_u_s(u, a6)
	bi = base.I32_wrap_i64(u-a7*a6) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+128+w))) = uint8(bi)
	c = w + 1
	if 9 < uint64(u) {
		w = c
		u = a7
		goto k
	}
	ae = c & 3
	if uint32(c) < 4 {
		z = 0
		goto l
	}
	af = 0
	ag = b + 128 + c
	h = l1
	x = af
m:
	y = ag + x
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+-2))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y+-3))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bl)
	p = x + -4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bm)
	if af-c&-4 != p {
		h = h + 4
		x = p
		goto m
	}
	if ae == 0 {
		goto n
	}
	z = 0 - p
l:
	A = l1 + z
	ah = ae
	B = b + 128 - z + c + -1
o:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bn)
	ai = -1
	aj = ah + ai
	if aj != 0 {
		A = A + 1
		ah = aj
		B = B + ai
		goto o
	}
n:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo + c + -1
	ak = 1
	if c == ak {
		j = ak
		goto b
	}
	k = c
p:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+k))))
	if bp == 48 {
		goto q
	}
	j = k
b:
	m.G0 = b + 176
	return j
j:
	if uint64(base.I64_reinterpret_f64(l0)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto r
	}
	l = 1
s:
	am = l + -1
	d = l
	C = am
	D = l + 3
	q = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -1
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = l0
	an = b + 48
	bq = m.G0
	ao = 16
	E = bq - ao
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	br = Fn3659(m, b+128, 32, 33561763, an)
	a = m.M
	m.G0 = E + ao
	ap = 128
	aq = b + ap
	bs = m.G0
	e = bs - ap
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	ar = e + 16
	Fn2441(m, ar, 0)
	a = m.M
	as = 1
	Fn2444(m, e, ar, as, as)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = Fn3861(m, bN, bM)
	a = m.M
	m.G0 = e + 128
	if base.F64_eq(bf, l0) != 0 {
		n = d
		goto c
	}
	bO = int64(*(*int8)(unsafe.Add(a, uint32(b)+128)))
	ab = bO + -48
	if uint32(d) < 2 {
		ad = ab
		goto d
	}
	if uint32(l+-2+q) < 3 {
		av = 2
		a9 = ab
		goto u
	}
	a8 = ab
	r = 0
v:
	v = 10
	s = b + 128 + r
	bP = int64(*(*int8)(unsafe.Add(a, uint32(s+2))))
	bQ = int64(*(*int8)(unsafe.Add(a, uint32(s+3))))
	at = 4
	bR = int64(*(*int8)(unsafe.Add(a, uint32(s+at))))
	bS = int64(*(*int8)(unsafe.Add(a, uint32(s+5))))
	ac = (((a8*v+bP)*v+bQ)*v+bR)*v + bS + -53328
	au = r + at
	if C&-4 != au {
		a8 = ac
		r = au
		goto v
	}
	if (am+q)&3 == 0 {
		ad = ac
		goto d
	}
	av = r + 6
	a9 = ac
u:
	F = b + 128 + av
	ba = a9
	aw = D & 3
w:
	bT = int64(*(*int8)(unsafe.Add(a, uint32(F))))
	bb = ba*10 + bT + -48
	ax = aw + -1
	if ax != 0 {
		F = F + 1
		ba = bb
		aw = ax
		goto w
	}
	ad = bb
d:
	if base.F64_lt(bf, l0) != 0 {
		goto x
	}
	bc = -1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad + bc
	ay = b + 32
	bt = m.G0
	az = 16
	G = bt - az
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	bu = Fn3659(m, b+96, 24, 33561536, ay)
	a = m.M
	m.G0 = G + az
	if bu != d {
		goto z
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+96)))
	aA = b + 128
	H = -1
A:
	aB = 1
	I = H + aB
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aA+H+aB))))
	if bw != 0 {
		H = I
		goto A
	}
	if I != 0 {
		goto B
	}
	K = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 96 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	if 1 < uint32(d) {
		goto C
	}
	aE = 33562199
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = 16
	aF = b + L
	by = m.G0
	N = by - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	bz = Fn3659(m, b+64, 32, 33561564, aF)
	a = m.M
	m.G0 = N + L
	aG = b + 64
	bA = m.G0
	f = bA - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	aH = f + 16
	Fn2441(m, aH, 0)
	a = m.M
	aI = 1
	Fn2444(m, f, aH, aI, aI)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	b0 = Fn3861(m, bV, bU)
	a = m.M
	m.G0 = f + 128
	if base.F64_eq(b0, l0) != 0 {
		goto E
	}
z:
	t = 1
	aJ = d + t
	if aJ != 17 {
		d = aJ
		C = C + t
		D = D + t
		q = q + t
		goto t
	}
F:
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	bB = m.G0
	aK = 16
	O = bB - aK
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	bC = Fn3659(m, b+128, 32, 33561757, b)
	a = m.M
	m.G0 = O + aK
	n = 17
c:
	aL = 1
	aM = b + 128
	P = -1
G:
	aN = 1
	Q = P + aN
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+P+aN))))
	if bD != 0 {
		P = Q
		goto G
	}
	if Q != 0 {
		goto H
	}
	S = 0
f:
	g = S + 1
I:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(T+-9) < 5 {
		goto g
	}
	switch T + -32 {
	case 0:
		goto g
	default:
		aX = g
		aY = T
	case 11:
		goto J
	case 13:
		goto K
	}
L:
	aZ = aY + -48
	if uint32(aZ&255) <= 9 {
		goto M
	}
	aa = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bJ)
	a5 = n + -1
	if a5 == 0 {
		goto N
	}
	base.MemoryCopy(m, l1+1, b+128|2, a5)
N:
	if n < 2 {
		j = aL
		goto b
	}
	o = n
O:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+o))))
	if bK == 48 {
		goto P
	}
	j = o
	goto b
q:
	al = k + -1
	if 2 < k {
		k = al
		goto p
	}
	j = al
	goto b
r:
	l = 15
	goto s
E:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if d != 17 {
		n = d
		goto c
	}
	goto F
x:
	bc = 1
	goto y
Q:
	K = aC
	goto e
B:
	J = 0
R:
	aC = aA + J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bx == 101 {
		goto Q
	}
	aD = J + 1
	if I != aD {
		J = aD
		goto R
	}
	K = 0
	goto e
C:
	aE = 33561831
	goto D
S:
	S = aO
	goto f
H:
	R = 0
T:
	aO = aM + R
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bE == 101 {
		goto S
	}
	aP = R + 1
	if Q != aP {
		R = aP
		goto T
	}
	S = 0
	goto f
a:
	aa = i
	goto h
J:
	aW = g + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = bH
	goto L
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aQ = bF + -48
	if uint32(aQ&255) <= 9 {
		goto U
	}
	aa = 0
	goto h
g:
	g = g + 1
	goto I
U:
	aR = 0
	aS = aQ
	U = g + 2
V:
	aT = -2147483648
	bd = base.I64_extend_i32_s(aR) * 10
	V = base.I32_wrap_i64(bd)
	if base.I32_wrap_i64(int64(uint64(bd)>>32)) != V>>31 {
		i = aT
		goto a
	}
	aU = aS & 255
	W = V - aU
	if base.B2i32(0 < aU)^base.B2i32(W < V) != 0 {
		i = aT
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aV = bG + -48
	if uint32(aV&255) < 10 {
		aR = W
		aS = aV
		U = U + 1
		goto V
	}
	i = W
	goto a
M:
	a0 = 0
	a1 = aZ
	X = aX + 1
W:
	a2 = 2147483647
	be = base.I64_extend_i32_s(a0) * 10
	Y = base.I32_wrap_i64(be)
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != Y>>31 {
		i = a2
		goto a
	}
	a3 = a1 & 255
	Z = Y + a3
	if base.B2i32(a3 < 0)^base.B2i32(Z < Y) != 0 {
		i = a2
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a4 = bI + -48
	if uint32(a4&255) < 10 {
		a0 = Z
		a1 = a4
		X = X + 1
		goto W
	}
	i = Z
	goto a
i:
	j = aL
	goto b
P:
	if 2 < o {
		o = o + -1
		goto O
	}
	goto i
	goto i
}
