package p33

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p32"
	"math"
	"unsafe"
)

func Fn28(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, h, e, u, v, w, c, x, y, z, A, B int32
	var C int32
	var d, i, D, E, j, F, G, f, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, k int64
	var ak, l, n, o, p, g float64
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
	Fn475(m, b+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	ak = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ak
	if i != 6 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn582(m, b+256, b+144)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(j+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1076(m, b+240, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
j:
	m.G0 = b + 2368
	return
a:
	return
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn2112(m, b+272, b+224, 7544, 1251432)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn1308(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn2112(m, b+288, b+112, 7544, 1070208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn1308(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	if j == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	e = b + 128
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(e)))
	p = float64(0)
	c = base.F64_gt(o, p) | base.F64_lt(o, p)
b:
	if c == 0 {
		goto e
	}
	goto d
k:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(g))))
		c = base.B2i32(w != u)
		goto b
	}
	if f == 4 {
		c = base.F64_ne(g, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto b
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto j
}
func Fn66(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, v, ae, g, n, af, c, w, ag, x, o int32
	var ah, ai, aj, ak, al, am, p, an, ao, ap, h, y, aq, z, A, q int32
	var i, ar, as, at, au, j, av, aw, k, B, C, D, ax, ay, az, E int32
	var aA, r, F, G, aB, aC, aD, aE int32
	var f, aF, aG, aH, aI, aJ, H, e, I, J, K, L, aK, aL, s, aM int64
	var aN, aO, aP, aQ, aR, N, O, P, Q, R, t, S, T, aS, aT, l int64
	var aU, aV, aW, aX, aY, aZ, U int64
	var a0, a1, a2, V, W, X, Y, u, d float64
	_ = ac
	Z = m.G0
	b = Z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+336)) < 131073 {
		goto e
	}
	Fn475(m, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ad + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	a0 = *(*float64)(unsafe.Add(a, uint32(v)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a0
	aG = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	Fn2112(m, b+304, b+184, 100376, 1239768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	g = b + 240
	n = b + 168
	af = m.G0
	c = af - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if w == 6 {
		goto k
	}
	if w != 33 {
		goto l
	}
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(n)))
	o = x + base.I32_trunc_sat_f64_u(a1)
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah == ag {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ai != 0 {
		goto n
	}
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
b:
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	Fn1041(m, g, c)
	a = m.M
f:
	m.G0 = c + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(L+-1) {
		goto o
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+240))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto g
	}
h:
	Fn2003(m, 42, 73352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(a2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(am)>>4) & 1)
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
n:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+aj)))
	if e == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
g:
	y = b + 288
	aq = 4
	z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[6]))))
	q = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(ar) <= uint32(i) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = i + A
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	j = i
q:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(j)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aw + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	B = j + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto r
	}
	D = C
s:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn2112(m, b+272, b+136, 328, 1239840)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn682(m, b+224, b+120, b+104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	P = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(P) {
		goto u
	}
	Q = P
v:
	t = Q
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn1337(m, b+256, b+88, b+72, b+56, 1, b+216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	Fn1301(m, b+224, b+40, b+24, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto w
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
x:
	m.G0 = b + 2384
	return
o:
	if L == 0 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	p = b + 152
	s = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if s != 1 {
		goto y
	}
	X = *(*float64)(unsafe.Add(a, uint32(p)))
	Y = float64(0)
	h = base.F64_gt(X, Y) | base.F64_lt(X, Y)
d:
	if h == 0 {
		goto h
	}
	goto g
y:
	u = *(*float64)(unsafe.Add(a, uint32(p)))
	if s&-129 == 67 {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(u))))
		h = base.B2i32(ap != an)
		goto d
	}
	if s == 4 {
		h = base.F64_ne(u, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
p:
	au = Fn2005(m, A, 7)
	a = m.M
	j = au
	goto q
r:
	D = B
	goto s
c:
	t = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
A:
	t = base.I64_extend_i32_u(G) | -2212217395085312
	goto i
u:
	Q = 9221120237041090560
	goto v
j:
	az = 0
	E = Fn1983(m, az, 4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	r = E + aA
	R = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(R) < 4294967296 {
		goto B
	}
	F = 2
C:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	G = E
	goto A
B:
	F = 1
	goto C
w:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto x
}
func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, f, z, A, o, g, ak, al, am, an, c, ao, B int32
	var ap, C, aq, p, ar, D, as, E, F, at, au, av, aw, G, ax, H int32
	var I, ay, J, K, q, h, az, aA, aB, aC, i, aD, aE, j, L, N int32
	var O, k, aF, P, aG, aH, d, aI, e, r, Q, s, aJ, aK, aL, t int32
	var u, v, aM, aN, R, S, aO, aP, w, aQ, aR, aS, l, aT, T, aU int32
	var aV int32
	var n, U, aW, aX, V, aY, aZ, W, X, a0, Y, a1, a2, a3, Z, aa int64
	var a4, a5, a6, a7, ab, a8, a9, x, ac, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi int64
	var bj, bk, bl, ad, ae, af, ag, y, bm float64
	ah = m.G0
	b = ah - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+256)) < 131073 {
		goto d
	}
	Fn475(m, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[6]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if uint32(ak) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))) = g + A
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = 37
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(g)>>4)))) = uint8(am)
	c = g
h:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = l1
	B = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ap + c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(B)
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq+c)+4)) = 1
	p = f + c
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = bj
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto b
	}
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == ar {
		goto b
	}
	if uint32(c) < uint32(D) {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	E = int32(uint32(c) >> 5)
	F = as + E&134217472 + E&224
	aW = *(*int64)(unsafe.Add(a, uint32(F)))
	aX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
i:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(c)>>9)))) = uint8(au)
b:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn1983(m, av, 6)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	H = G + ax
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 389
	V = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(G)
	aY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = b + 224
	ay = 2
	J = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[6]))))
	q = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(az) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = h + K
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(h)>>4)))) = uint8(aB)
	i = h
k:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(i)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aE + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	L = i + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto l
	}
	O = N
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	bl = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = f + base.I32_trunc_sat_f64_u(bl)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bk
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if P != 0 {
		goto n
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	r = Fn2073(m, e, e)
	a = m.M
	Q = e << 3
	if Q == aG {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+aJ, s+108288, Q)
o:
	if e < 1 {
		goto p
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	t = 108288
	u = aK
	v = aL
q:
	W = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if W&-8796093022208 != -1618481116086272 {
		R = v
		goto r
	}
	aM = Fn2082(m, base.I32_wrap_i64(W))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
	Fn2079(m, r, u, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aN
r:
	S = u + 1
	if e != S {
		t = t + 8
		u = S
		v = R
		goto q
	}
p:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(r)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn1004(m, b+176, b+144, 1064880, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
s:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn673(m, b+176, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ab+-1) {
		goto t
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
f:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
u:
	m.G0 = b + 2304
	return
a:
	return
g:
	an = Fn2005(m, A, 37)
	a = m.M
	c = an
	goto h
j:
	aC = Fn2005(m, K, 7)
	a = m.M
	i = aC
	goto k
l:
	O = L
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(P)
	goto s
e:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	T = f + aT
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(T)+256)))
	bm = *(*float64)(unsafe.Add(a, uint32(T)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn2112(m, b+208, b+48, 75272, 1247616)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1301(m, l0, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto u
t:
	if ab == 0 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	w = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if x != 1 {
		goto v
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)))
	ag = float64(0)
	l = base.F64_gt(af, ag) | base.F64_lt(af, ag)
c:
	if l == 0 {
		goto f
	}
	goto e
v:
	y = *(*float64)(unsafe.Add(a, uint32(w)))
	if x&-129 == 67 {
		aQ = 0
		aR = *(*int32)(unsafe.Add(a, _consts[0]))
		aS = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(y))))
		l = base.B2i32(aS != aQ)
		goto c
	}
	if x == 4 {
		l = base.F64_ne(y, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto c
}
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, r, H, d, I, J, K, s, t, L, e, f, g int32
	var N, h, i, j, O, k, l, n, P, o, p, q, Q, R int32
	var S, T, U, V, W float64
	var u, v, X, Y, Z, aa, w, x, ab, ac, ad, ae, y, z, af, ag int64
	var ah, ai, A, B, aj, ak, al, am, c, C, D, an, ao int64
	E = m.G0
	b = E - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+352)) < 131073 {
		goto d
	}
	Fn475(m, b+352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r|128 != 195 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = H + base.I32_trunc_sat_f64_u(S)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 1 {
		goto c
	}
	if r != 195 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = J
j:
	t = s & 65535
	switch t + -10 {
	case 0:
		goto k
	case 1, 2:
		goto c
	case 3:
		goto l
	default:
	}
	switch t + -60 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	C = 4680644638942429184
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn752(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn2001(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2400
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680642439919173632
	goto a
i:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = K
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto p
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = 4680644089186615296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	o = b + 192
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto e
	}
	if p&2147483519 == 67 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		q = o
		goto q
	}
e:
	q = b + 176
q:
	al = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto r
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = 4680643539430801408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	k = b + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto f
	}
	if l&2147483519 == 67 {
		goto f
	}
	V = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		n = k
		goto s
	}
f:
	n = b + 144
s:
	ah = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto t
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4680642989674987520
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	h = b + 128
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto g
	}
	if i&2147483519 == 67 {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		j = h
		goto u
	}
g:
	j = b + 112
u:
	ad = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto o
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4680642439919173632
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto h
	}
	if f&2147483519 == 67 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		g = e
		goto v
	}
h:
	g = b + 80
v:
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680642989674987520
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680643539430801408
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680644089186615296
	goto a
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, k, c, ac, w, ad, x, y, ae, af, ag, l int32
	var ah, z, ai, A, B, aj, ak, al, C, am, D, an, E, F, n, g int32
	var ao, ap, aq, ar, h, as, at, i, G, H, I, j, au, J, av, aw int32
	var d, ax, f, o, K, p, ay, az, aA, q, r, s, aB, aC, L, N int32
	var aD, aE, aF, t, u, v, aG int32
	var e, O, aH, aI, aJ, aK, P, aL, Q, aM, aN, aO, aP, aQ, R, S int64
	var aR, T, aS, aT, aU, U, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8 int64
	var a9, V, ba, W, X, bb, bc, bd, be float64
	Y = m.G0
	b = Y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+224)) < 131073 {
		goto c
	}
	Fn475(m, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	Fn97(m, b+192, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+2360)) = a9
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+2368)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto b
	}
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == ac {
		goto b
	}
	if uint32(l1) < uint32(w) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(uint32(l1) >> 5)
	y = ad + x&134217472 + x&224
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	aI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aI^-1) == 0 {
		goto b
	}
g:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(l1)>>9)))) = uint8(af)
b:
	Fn260(m, b+192, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = V
	l = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(l)
	if uint32(l) < 3 {
		W = V
		C = l
		goto h
	}
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == ah {
		goto d
	}
	if uint32(l1) < uint32(z) {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	A = int32(uint32(l1) >> 5)
	B = ai + A&134217472 + A&224
	aJ = *(*int64)(unsafe.Add(a, uint32(B)))
	aK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto d
	}
i:
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	W = ba
	C = al
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	P = base.I64_extend_i32_u(C) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn2112(m, b+176, b+96, 99784, 1138536)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(Q) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	D = b + 128
	an = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[6]))))
	n = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	if uint32(ao) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = g + F
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(g)>>4)))) = uint8(aq)
	h = g
k:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(h)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	i = at + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	G = h + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto l
	}
	I = H
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	bb = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = k + base.I32_trunc_sat_f64_u(bb)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bc
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aQ)
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(au)
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if J != 0 {
		goto n
	}
	av = 0
	aw = m.G0
	d = aw - 32
	m.G0 = d
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	o = Fn2073(m, f, f)
	a = m.M
	K = f << 3
	if K == av {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+ay, p+99952, K)
o:
	if f < 1 {
		goto p
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 99952
	r = az
	s = aA
q:
	R = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if R&-8796093022208 != -1618481116086272 {
		L = s
		goto r
	}
	aB = Fn2082(m, base.I32_wrap_i64(R))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aB)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	Fn2079(m, o, r, d)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aC
r:
	N = r + 1
	if f != N {
		q = q + 8
		r = N
		s = L
		goto q
	}
p:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn1004(m, b+128, b+80, 1057032, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	bd = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bd
	if U == 0 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn728(m, b+144, b+48, 99784, b+32, 1138608, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto f
	}
	if u&2147483519 == 67 {
		goto f
	}
	be = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		v = t
		goto w
	}
f:
	v = b
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
x:
	m.G0 = b + 2272
	return
a:
	return
t:
	Fn2003(m, 42, 72808)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = X
	goto u
j:
	ar = Fn2005(m, F, 7)
	a = m.M
	h = ar
	goto k
l:
	I = G
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto s
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto x
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, k, e, C, D, E, d, F, G, H, I, J int32
	var K, f, g, h int32
	var c, l, L, N, n, O, P, i, Q, R, o, p, S, T, U, V int64
	var W, X, Y, Z, q, r, aa, ab, ac, ad, ae, af, s, t, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, u, v, w, x, j, av float64
	y = m.G0
	b = y - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+416)) < 131073 {
		goto c
	}
	Fn475(m, b+416)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	k = B + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	au = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	if l != 6 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn582(m, b+320, b+176)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(n+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
e:
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn1076(m, b+368, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(av) != 0) != 0 {
		h = f
		goto l
	}
f:
	h = b
l:
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
m:
	m.G0 = b + 2464
	return
a:
	return
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn2112(m, b+336, b+256, 7544, 1251720)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn1308(m, b+384, b+240, b+224, b+208, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn2112(m, b+352, b+144, 7544, 1072080)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1308(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
h:
	if n == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	e = b + 160
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if i != 1 {
		goto n
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	x = float64(0)
	d = base.F64_gt(w, x) | base.F64_lt(w, x)
b:
	if d == 0 {
		goto e
	}
	goto d
n:
	j = *(*float64)(unsafe.Add(a, uint32(e)))
	if i&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[0]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(E != C)
		goto b
	}
	if i == 4 {
		d = base.F64_ne(j, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto b
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto m
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, v, ae, g, n, af, c, w, ag, x, o int32
	var ah, ai, aj, ak, al, am, p, an, ao, ap, h, y, aq, z, A, q int32
	var i, ar, as, at, au, j, av, aw, k, B, C, D, ax, ay, az, E int32
	var aA, r, F, G, aB, aC, aD, aE int32
	var f, aF, aG, aH, aI, aJ, H, e, I, J, K, L, aK, aL, s, aM int64
	var aN, aO, aP, aQ, aR, N, O, P, Q, R, t, S, T, aS, aT, l int64
	var aU, aV, aW, aX, aY, aZ, U int64
	var a0, a1, a2, V, W, X, Y, u, d float64
	_ = ac
	Z = m.G0
	b = Z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+336)) < 131073 {
		goto e
	}
	Fn475(m, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ad + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	a0 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a0
	aG = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	Fn2112(m, b+304, b+184, 100376, 1139904)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	g = b + 240
	n = b + 168
	af = m.G0
	c = af - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if w == 6 {
		goto k
	}
	if w != 33 {
		goto l
	}
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(n)))
	o = x + base.I32_trunc_sat_f64_u(a1)
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah == ag {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ai != 0 {
		goto n
	}
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
b:
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	Fn1041(m, g, c)
	a = m.M
f:
	m.G0 = c + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(L+-1) {
		goto o
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+240))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto g
	}
h:
	Fn2003(m, 42, 73352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(a2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(am)>>4) & 1)
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
n:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+aj)))
	if e == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
g:
	y = b + 288
	aq = 4
	z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[6]))))
	q = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(ar) <= uint32(i) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = i + A
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	j = i
q:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(j)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aw + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	B = j + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto r
	}
	D = C
s:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn2112(m, b+272, b+136, 328, 1139976)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn682(m, b+224, b+120, b+104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	P = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(P) {
		goto u
	}
	Q = P
v:
	t = Q
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn1337(m, b+256, b+88, b+72, b+56, 1, b+216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	Fn1301(m, b+224, b+40, b+24, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto w
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
x:
	m.G0 = b + 2384
	return
o:
	if L == 0 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	p = b + 152
	s = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if s != 1 {
		goto y
	}
	X = *(*float64)(unsafe.Add(a, uint32(p)))
	Y = float64(0)
	h = base.F64_gt(X, Y) | base.F64_lt(X, Y)
d:
	if h == 0 {
		goto h
	}
	goto g
y:
	u = *(*float64)(unsafe.Add(a, uint32(p)))
	if s&-129 == 67 {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(u))))
		h = base.B2i32(ap != an)
		goto d
	}
	if s == 4 {
		h = base.F64_ne(u, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
p:
	au = Fn2005(m, A, 7)
	a = m.M
	j = au
	goto q
r:
	D = B
	goto s
c:
	t = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
A:
	t = base.I64_extend_i32_u(G) | -2212217395085312
	goto i
u:
	Q = 9221120237041090560
	goto v
j:
	az = 0
	E = Fn1983(m, az, 4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	r = E + aA
	R = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(R) < 4294967296 {
		goto B
	}
	F = 2
C:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	G = E
	goto A
B:
	F = 1
	goto C
w:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto x
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, ao, g, j, ap, H, I, aq, J, K, r, k, ar, as int32
	var at, au, l, av, aw, n, L, N, O, c, ax, ay, az, P, aA, aB int32
	var d, aC, h, s, Q, t, aD, aE, aF, u, v, w, aG, aH, R, S int32
	var aI, aJ, aK, T, aL, U, V, x, o, aM, aN, aO, aP, p, aQ, aR int32
	var q, W, X, Y, f, aS, Z, aT, aU, e, aV, i, y, aa, z, aW int32
	var aX, aY, A, B, C, aZ, a0, ab, ac, a1, a2, a3, D, E, F int32
	var a4, ad, a5, a6, a7, a8, a9 float64
	var G, ae, af, ba, ag, bb, bc, bd, be, bf, ah, ai, bg, bh, bi, bj int64
	var bk, aj, ak, bl, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA int64
	am = m.G0
	b = am - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+240)) < 131073 {
		goto b
	}
	Fn475(m, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(j)+296))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+304)))
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	I = b + 208
	aq = 6
	J = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[6]))))
	r = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(ar) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = k + K
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(k)>>4)))) = uint8(at)
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(l)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aw + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	L = l + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto f
	}
	O = N
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(H)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	ay = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ad
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	az = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	if P != 0 {
		goto h
	}
	aA = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	s = Fn2073(m, h, h)
	a = m.M
	Q = h << 3
	if Q == aA {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+aD, t+74880, Q)
i:
	if h < 1 {
		goto j
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 74880
	v = aE
	w = aF
k:
	ae = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ae&-8796093022208 != -1618481116086272 {
		R = w
		goto l
	}
	aG = Fn2082(m, base.I32_wrap_i64(ae))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aG)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	Fn2079(m, s, v, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aH
l:
	S = v + 1
	if h != S {
		u = u + 8
		v = S
		w = R
		goto k
	}
j:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(s)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	bb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	Fn1004(m, b+176, b+144, 1053144, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bf
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn728(m, b+176, b+112, 74832, b+96, 1053216, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	a6 = *(*float64)(unsafe.Add(a, uint32(j)+312))
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+320)))
	T = b + 176
	aL = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[6]))))
	x = U * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if uint32(aM) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = o + V
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(o)>>4)))) = uint8(aO)
	p = o
o:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(p)
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aR + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	W = p + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto p
	}
	Y = X
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = g + base.I32_trunc_sat_f64_u(a8)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bi)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a7
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a6
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if Z != 0 {
		goto r
	}
	aT = 0
	aU = m.G0
	e = aU - 32
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	y = Fn2073(m, i, i)
	a = m.M
	aa = i << 3
	if aa == aT {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aW, z+74960, aa)
s:
	if i < 1 {
		goto t
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 74960
	B = aX
	C = aY
u:
	aj = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if aj&-8796093022208 != -1618481116086272 {
		ab = C
		goto v
	}
	aZ = Fn2082(m, base.I32_wrap_i64(aj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aZ)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	Fn2079(m, y, B, e)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = a0
v:
	ac = B + 1
	if i != ac {
		A = A + 8
		B = ac
		C = ab
		goto u
	}
t:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(y)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	bm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	Fn1004(m, b+176, b+80, 1053288, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
w:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	Fn728(m, b+176, b+48, 74848, b+32, 1053360, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto x
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto c
	}
	if E&2147483519 == 67 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a9) != 0) != 0 {
		F = D
		goto y
	}
c:
	F = b
y:
	bx = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
z:
	m.G0 = b + 2288
	return
a:
	return
d:
	au = Fn2005(m, K, 7)
	a = m.M
	l = au
	goto e
f:
	O = L
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	goto m
n:
	aP = Fn2005(m, V, 7)
	a = m.M
	p = aP
	goto o
p:
	Y = W
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto w
x:
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto z
}
func Fn260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, c, d, z, A, B, e, C, j, D, k, l int32
	var E, F, G, H, I, J, K, L, N, O, P, n, Q, o, p, R int32
	var S, T int32
	var f, g, U, V, W, q, X, Y, Z, aa, r, s, ab, t, ac, ad int64
	var ae int64
	var u, h, i, af, ag, ah, ai, aj, ak float64
	v = m.G0
	b = v - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+128)) < 131073 {
		goto d
	}
	Fn475(m, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	if g != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(c)+2408))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2416)))
	if d != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto i
	}
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = h
c:
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n == P {
		goto b
	}
	if uint32(l1) < uint32(n) {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	o = int32(uint32(l1) >> 5)
	p = Q + o&134217472 + o&224
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	ad = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ad^-1) == 0 {
		goto b
	}
j:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
b:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2176
	return
a:
	return
k:
	Fn2003(m, 42, 72808)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn2112(m, b+64, b+48, 4208, 1137168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 7 {
		goto f
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto f
	}
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = 0
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	ag = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn259(m, b+80, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn728(m, b+64, b+16, 4208, b, 1137240, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+64))
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = ah
	if 3 <= uint32(base.I32_wrap_i64(r)) {
		goto c
	}
	goto b
h:
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = h
	if 3 <= uint32(d) {
		goto c
	}
	goto b
i:
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = 0
	Fn259(m, b+112, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = i
	if !(2 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2416)) = uint8(e)
		*(*float64)(unsafe.Add(a, uint32(c)+2408)) = i
		goto b
	}
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j == C {
		goto g
	}
	if uint32(l1) < uint32(j) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	k = int32(uint32(l1) >> 5)
	l = D + k&134217472 + k&224
	U = *(*int64)(unsafe.Add(a, uint32(l)))
	V = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto g
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(l1)>>9)))) = uint8(F)
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+2416)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+2408)) = i
	goto c
f:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = 4607182418800017408
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ai
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn2112(m, b+80, b+32, 4208, 1137312)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = aj
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto b
	}
	goto c
	goto c
}
func Fn277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, ay, az, w, x, aA, y, z, A, p, aB, q, r, aC, aD int32
	var aE, aF, aG, aH, i, B, C, D, s, j, aI, aJ, aK, h, k, E int32
	var aL, F, aM, t, G, H, aN, aO, I, J, aP, K, aQ, u, L, N int32
	var aR, O, P, aS, Q, aT, v, R, S, aU, T, aV, aW, aX int32
	var aY, aZ, d, e, f float64
	var U, a0, a1, a2, V, W, X, Y, Z, aa, ab, ac, ad, l, ae, a3 int64
	var a4, af, ag, ah, ai, aj, n, ak, al, am, an, ao, ap, aq, ar, o int64
	var as, g, at, au, av, a5, c, a6, a7, a8, a9, aw int64
	ax = m.G0
	b = ax - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+432)) < 131073 {
		goto f
	}
	Fn475(m, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + l1
	aY = *(*float64)(unsafe.Add(a, uint32(x)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aY
	U = int64(*(*uint8)(unsafe.Add(a, uint32(x)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	Fn2112(m, b+384, b+208, 75792, 1139760)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	y = b + 192
	z = 75808
	A = 6
	V = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if V&-129 == 67 {
		goto m
	}
	i = 0
b:
	if i != 0 {
		goto n
	}
	B = 72
	C = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[6]))))
	s = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if uint32(aI) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))) = j + D
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(j)>>4)))) = uint8(B)
	h = j
p:
	k = w + h
	W = 3
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	X = 4647846756841684992
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	E = b + 176
	d = *(*float64)(unsafe.Add(a, uint32(E)))
	Z = *(*int64)(unsafe.Add(a, uint32(E)+8))
	aa = Z + -1
	if uint64(W) < uint64(aa) {
		goto c
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	ab = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ab) {
		goto r
	}
	ac = ab
s:
	l = ac
g:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aO + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if l == 0 {
		goto t
	}
	ae = l
u:
	*(*int64)(unsafe.Add(a, uint32(I+aN)+16)) = ae
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	J = b + 160
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	af = *(*int64)(unsafe.Add(a, uint32(J)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto d
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	ah = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ah) {
		goto w
	}
	ai = ah
x:
	n = ai
h:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aR + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	if n == 0 {
		goto y
	}
	ak = n
z:
	*(*int64)(unsafe.Add(a, uint32(O+8)+16)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	am = 4679945899302977536
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	P = b + 144
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	an = *(*int64)(unsafe.Add(a, uint32(P)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto e
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	ap = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ap) {
		goto B
	}
	aq = ap
C:
	o = aq
i:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aU + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 3
	if o == 0 {
		goto D
	}
	as = o
E:
	*(*int64)(unsafe.Add(a, uint32(T+16)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	at = 4647846756841684992
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	Fn241(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn752(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn2001(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 2480
	return
m:
	aZ = *(*float64)(unsafe.Add(a, uint32(y)))
	p = base.I32_trunc_sat_f64_u(aZ)
	if z == p {
		i = 1
		goto b
	}
	aB = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if aC != A {
		goto F
	}
	if V == 195 {
		goto G
	}
	aD = Fn2093(m, z, p, A)
	a = m.M
	i = aD
	goto b
F:
	i = aB
	goto b
G:
	aE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	aG = *(*int32)(unsafe.Add(a, uint32(r+6)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	i = base.B2i32(aE == aF) & base.B2i32(aG == aH)
	goto b
o:
	aK = Fn2005(m, D, B)
	a = m.M
	h = aK
	goto p
c:
	l = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
I:
	l = base.I64_extend_i32_u(H) | -2212217395085312
	goto g
r:
	ac = 9221120237041090560
	goto s
j:
	aL = 0
	F = Fn1983(m, aL, 4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	t = F + aM
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(d, float64(0))
	if uint64(ad) < 4294967296 {
		goto J
	}
	G = 2
K:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	H = F
	goto I
J:
	G = 1
	goto K
t:
	ae = -2243003720663040
	goto u
d:
	n = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
v:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
L:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
M:
	n = base.I64_extend_i32_u(N) | -2212217395085312
	goto h
w:
	ai = 9221120237041090560
	goto x
k:
	aP = 0
	K = Fn1983(m, aP, 4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + aQ
	aj = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(e, float64(0))
	if uint64(aj) < 4294967296 {
		goto N
	}
	L = 2
O:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	N = K
	goto M
N:
	L = 1
	goto O
y:
	ak = -2243003720663040
	goto z
e:
	o = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
Q:
	o = base.I64_extend_i32_u(S) | -2212217395085312
	goto i
B:
	aq = 9221120237041090560
	goto C
l:
	aS = 0
	Q = Fn1983(m, aS, 4)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Q + aT
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(f, float64(0))
	if uint64(ar) < 4294967296 {
		goto R
	}
	R = 2
S:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	S = Q
	goto Q
R:
	R = 1
	goto S
D:
	as = -2243003720663040
	goto E
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, p, q, I, J, K, L, g, N, O, P, d int32
	var Q, h, R, S, T, e, U, V int32
	var f, W, X, r, Y, Z, aa, ab, ac, ad, ae, s, t, af, ag, ah int64
	var c, ai, aj, i, ak, al, am, an, j, ao, ap, aq, k, ar, as int64
	var at, u, v, au, l, w, x, y, z, n, A, B, C, D, o, av float64
	E = m.G0
	b = E - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+208)) < 131073 {
		goto f
	}
	Fn475(m, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn2112(m, b+192, b+144, 88096, 1097568)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4647503709213818880
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if Y != r {
		goto k
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = base.F64_gt(at, float64(500))
	if p == 0 {
		goto g
	}
	if p != 0 {
		goto l
	}
	u = float64(0)
m:
	l = u
	c = 2
h:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	if 1 < uint64(c+-1) {
		goto n
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+176))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	if 1 < uint64(j+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+176))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto j
	}
c:
	m.G0 = b + 2272
	return
a:
	return
g:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn2112(m, b+176, b+96, 88800, 1097928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn336(m, b+2256, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	l = au
	c = ah
	goto h
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	q = Fn2107(m, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = base.B2i32(q == -1)
	if J == 0 {
		goto g
	}
	if q == -1 {
		goto p
	}
	v = float64(0)
q:
	l = v
	c = 2
	goto h
l:
	u = float64(1)
	goto m
p:
	v = float64(1)
	goto q
b:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn2112(m, l0, b+32, 86872, 1098000)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	goto i
n:
	if c == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	g = b + 48
	i = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if i != 1 {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(g)))
	z = float64(0)
	d = base.F64_gt(y, z) | base.F64_lt(y, z)
d:
	if d != 0 {
		goto i
	}
	goto b
r:
	n = *(*float64)(unsafe.Add(a, uint32(g)))
	if i&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(n))))
		d = base.B2i32(P != N)
		goto d
	}
	if i == 4 {
		d = base.F64_ne(n, float64(0))
		goto d
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn2112(m, b+2256, b, 88112, 1098072)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	V = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(V == 7) & base.B2i32(base.I32_trunc_sat_f64_u(av) == 0))
	goto c
o:
	if j == 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	h = b + 16
	k = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if k != 1 {
		goto s
	}
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	D = float64(0)
	e = base.F64_gt(C, D) | base.F64_lt(C, D)
e:
	if e == 0 {
		goto c
	}
	goto j
s:
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if k&-129 == 67 {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[0]))
		T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(o))))
		e = base.B2i32(T != R)
		goto e
	}
	if k == 4 {
		e = base.F64_ne(o, float64(0))
		goto e
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(o) != 0)
	goto e
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, i, B, C, D, d, E, F, G, H, o, e int32
	var j, I, J, K, L, c int32
	var p, N, O, q, P, Q, k, R, S, f, T, U, V, W, X, Y int64
	var Z, aa, g, ab, ac, ad, ae, af, ag, h, ah, r, l, ai, s, aj int64
	var ak, al, am int64
	var t, u, v, w, n, an, ao float64
	x = m.G0
	b = x - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+256)) < 131073 {
		goto e
	}
	Fn475(m, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn278(m, b+2304, l1, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(q+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto f
	}
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn2112(m, b+240, b+80, 89328, 1101672)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1308(m, b+2304, b+64, b+48, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah
	if h == 0 {
		goto c
	}
	if h&4294967167 == 67 {
		goto c
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(an) != o) == o {
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
h:
	m.G0 = b + 2320
	return
a:
	return
f:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn2112(m, b+240, b+160, 89304, 1101600)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn1308(m, b+2304, b+144, b+128, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
i:
	if q == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	i = b + 176
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(i)))
	w = float64(0)
	d = base.F64_gt(v, w) | base.F64_lt(v, w)
d:
	if d == 0 {
		goto g
	}
	goto f
j:
	n = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(n))))
		d = base.B2i32(D != B)
		goto d
	}
	if k == 4 {
		d = base.F64_ne(n, float64(0))
		goto d
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
c:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	e = 0
	if l&-129 == 67 {
		goto k
	}
	c = 0
b:
	if c == 0 {
		goto l
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto h
l:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	goto m
k:
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	j = base.I32_trunc_sat_f64_u(ao)
	if e == j {
		c = 1
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(J+j)))
	if K != e {
		goto n
	}
	if l == 195 {
		goto o
	}
	L = Fn2093(m, e, j, e)
	a = m.M
	c = L
	goto b
n:
	c = I
	goto b
o:
	c = 1
	goto b
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, k, l, n, g, e, J, K, L, N, c, O, o int32
	var P, p, Q, h, R, q, S, r, s, T, U, V, W, t, X, Y int32
	var Z, aa, u, ab, ac, ad, ae, af, v, ag, w, ah, ai, aj int32
	var f, i, ak, al, am, an, ao, ap, aq, ar, as, at, au, x, y, av int64
	var aw, z, ax, A int64
	var ay, az, B, aA, aB, C, d, D, aC, E, j, F float64
	G = m.G0
	b = G - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+176)) < 131073 {
		goto c
	}
	Fn475(m, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[6]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if uint32(J) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = e + n
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = 37
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(e)>>4)))) = uint8(L)
	c = e
f:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O+c))) = l1
	o = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	p = P + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c)+4)) = 1
	h = k + c
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ay
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == R {
		goto b
	}
	if uint32(c) < uint32(q) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	r = int32(uint32(c) >> 5)
	s = S + r&134217472 + r&224
	ak = *(*int64)(unsafe.Add(a, uint32(s)))
	al = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(al^-1) == 0 {
		goto b
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>9)))) = uint8(U)
b:
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn2112(m, b+128, b+96, 87928, 1090224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 2 {
		d = float64(0)
		goto d
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = base.I32_trunc_sat_f64_u(az)
	if t == 0 {
		goto h
	}
	if t != 0 {
		goto i
	}
	B = float64(1)
j:
	d = B
d:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	D = float64(0)
	if base.F64_gt(d, D)|base.F64_lt(d, D) != 1 {
		j = d
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn2112(m, b+128, b+48, 87968, 1090368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = base.F64_convert_i32_u(base.B2i32(ac != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	j = E
k:
	F = float64(0)
	if base.F64_gt(j, F)|base.F64_lt(j, F) != 1 {
		goto l
	}
	if i&4294967295 == 0 {
		goto m
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn728(m, b+128, b+32, 87928, b+16, 1090440, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	v = Fn1983(m, ae, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	w = v + ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 325
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(v)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn293(m, b+128, ah, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
l:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2224
	return
a:
	return
e:
	N = Fn2005(m, n, 37)
	a = m.M
	c = N
	goto f
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn2112(m, b+160, b+80, 87952, 1090296)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 72 {
		goto n
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Z = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(aA))))
	u = 1
	C = base.F64_convert_i32_u(Z)
o:
	d = base.F64_convert_i32_u(u & base.F64_eq(C, float64(0)))
	goto d
i:
	B = float64(0)
	goto j
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1309(m, b+128, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+128))
	u = base.B2i32(as == 1)
	C = aB
	goto o
m:
	Fn2003(m, 42, 72808)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, n, v, w, o, h, W, X, Y, Z int32
	var f, aa, x, i, y, z, ab, A, B, p, j, ac, ad, ae, af, k int32
	var ag, ah, l, C, D, E, d, ai, aj, F, ak, al, c, am, g, q int32
	var G, r, an, ao, ap, s, t, u, aq, ar, H, I, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, J, e, K, L, aP, aQ, N, O, aR, P, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2 float64
	Q = m.G0
	b = Q - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+352)) < 131073 {
		goto b
	}
	Fn475(m, b+352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn53(m, b+336, l1, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aO
	J = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn754(m, b+336, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	V = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[6]))))
	o = v * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if uint32(W) <= uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))) = h + w
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(Y)
	f = h
d:
	aa = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	i = x + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	y = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	base.MemoryFill(m, x+y, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(n+f))) = 0
	z = b + 336
	ab = 3
	A = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[6]))))
	p = A * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	if uint32(ac) <= uint32(j) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7]))) = j + B
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(j)>>4)))) = uint8(ae)
	k = j
f:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(k)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ah + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	C = k + 16
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto g
	}
	E = D
h:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = n + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aQ)
	ai = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	aj = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aj)
	F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if F != 0 {
		goto i
	}
	ak = 0
	al = m.G0
	c = al - 32
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	q = Fn2073(m, g, g)
	a = m.M
	G = g << 3
	if G == ak {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+an, r+106888, G)
j:
	if g < 1 {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 106888
	t = ao
	u = ap
l:
	N = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if N&-8796093022208 != -1618481116086272 {
		H = u
		goto m
	}
	aq = Fn2082(m, base.I32_wrap_i64(N))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aq)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	Fn2079(m, q, t, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ar
m:
	I = t + 1
	if g != I {
		s = s + 8
		t = I
		u = H
		goto l
	}
k:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(q)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn1004(m, b+256, b+48, 1063512, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
n:
	if aP != 0 {
		goto o
	}
	Fn2003(m, 42, 72808)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Z = Fn2005(m, w, 72)
	a = m.M
	f = Z
	goto d
e:
	af = Fn2005(m, B, 7)
	a = m.M
	k = af
	goto f
g:
	E = C
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto n
o:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn728(m, b+256, b+16, 88856, b, 1243440, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 2400
	return
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, v, i, aA, aB, c, O, w, aC, aD, aE, P, Q int32
	var R, S, x, aF, y, z, aG, aH, aI, aJ, aK, aL, k, aM, r, A int32
	var B, aN, aO, aP, s, aQ, C, aR, aS, aT, t, aU, T, j, aV, aW int32
	var d, U, D, aX, aY, aZ, V, W, X, E, a0, F, G, a1, a2, l int32
	var Y int32
	var Z, aa, ab, a3, a4, ac, e, ad, ae, a5, a6, a7, a8, a9, af, ag int64
	var H, ba, bb, I, ah, bc, bd, be, bf, f, bg, bh, J, bi, bj, bk int64
	var n, bl, bm, ai, g, aj, ak, bn, bo, bp, K, bq, br, bs, bt, bu int64
	var al, o int64
	var bv, bw, bx, by, am, p, an, ao, ap, L, bz, bA, h, aq, ar, as float64
	var N, bB, u, bC, bD, bE, at, au, av, aw, q float64
	ax = m.G0
	b = ax - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+192)) < 131073 {
		goto j
	}
	Fn475(m, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = 7
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ab != aa {
		goto k
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto k
	}
	o = aa
	q = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2256
	return
g:
	return
k:
	v = base.I32_wrap_i64(ab)
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	i = b + 160
	aA = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+128)))
	w = O + base.I32_trunc_sat_f64_u(bw)
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC == aA {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aD != 0 {
		goto s
	}
r:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
b:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	P = base.I32_wrap_i64(ae)
	if P == 33 {
		goto t
	}
	if P != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
l:
	m.G0 = c + 48
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Q = b + 112
	R = 7664
	S = 6
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if af&-129 == 67 {
		goto v
	}
	k = 0
c:
	if k == 0 {
		o = 7
		q = float64(0)
		goto a
	}
w:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aM + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = p
	H = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	if 1 < uint32((A+-1)&255) {
		goto x
	}
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) == 1 {
		goto m
	}
	f = H
	h = p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto y
	}
	aq = float64(0)
	if base.F64_gt(h, aq)|base.F64_lt(h, aq) != 1 {
		goto d
	}
	n = f
	u = h
o:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	T = base.I32_wrap_i64(n)
	if T != 33 {
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	j = b + 144
	aV = 0
	aW = m.G0
	d = aW - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(b+16)))
	D = U + base.I32_trunc_sat_f64_u(bC)
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == aV {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aY != 0 {
		goto B
	}
A:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
e:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	V = base.I32_wrap_i64(ak)
	if V == 33 {
		goto C
	}
	if V != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
p:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	W = 7648
	X = 8
	if K&-129 == 67 {
		goto E
	}
	l = 0
f:
	au = base.F64_convert_i32_s(l)
F:
	av = float64(0)
	Y = base.F64_ne(au, av)
	if Y != 0 {
		goto G
	}
	aw = av
H:
	if Y != 0 {
		goto I
	}
	al = 7
J:
	o = al
	q = aw
	goto a
q:
	ag = 7
	am = float64(0)
	if uint32(v&-5) < 3 {
		o = ag
		q = am
		goto a
	}
	if v&-129 == 67 {
		o = ag
		q = am
		goto a
	}
	goto w
s:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+aE)))
	if e == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto l
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bx))
	goto l
v:
	by = *(*float64)(unsafe.Add(a, uint32(Q)))
	x = base.I32_trunc_sat_f64_u(by)
	if R == x {
		k = 1
		goto c
	}
	aF = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG != S {
		goto K
	}
	if af == 195 {
		goto L
	}
	aH = Fn2093(m, R, x, S)
	a = m.M
	k = aH
	goto c
K:
	k = aF
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	aK = *(*int32)(unsafe.Add(a, uint32(z+6)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	k = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn2112(m, b+176, b+32, 73760, 1179576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = bk
	u = bB
	goto o
m:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	bz = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bz
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn1302(m, b+2240, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = bf
	h = bA
	goto n
x:
	if A&255 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	B = b + 96
	I = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if I != 1 {
		goto M
	}
	ao = *(*float64)(unsafe.Add(a, uint32(B)))
	ap = float64(0)
	s = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
h:
	if s == 0 {
		f = H
		h = p
		goto n
	}
	goto m
M:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if I&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[0]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(L))))
		s = base.B2i32(aP != aN)
		goto h
	}
	if I == 4 {
		s = base.F64_ne(L, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto h
y:
	if f == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	C = b + 48
	J = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if J != 1 {
		goto N
	}
	ar = *(*float64)(unsafe.Add(a, uint32(C)))
	as = float64(0)
	t = base.F64_gt(ar, as) | base.F64_lt(ar, as)
i:
	if t != 0 {
		n = f
		u = h
		goto o
	}
	goto d
N:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if J&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[0]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(aT != aR)
		goto i
	}
	if J == 4 {
		t = base.F64_ne(N, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto i
z:
	if T == 6 {
		goto O
	}
	at = float64(0)
P:
	au = at
	goto F
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = *(*int64)(unsafe.Add(a, uint32(U+aZ)))
	if g == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1984(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto p
C:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	Fn1046(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bD))
	goto p
E:
	bE = *(*float64)(unsafe.Add(a, uint32(b)))
	E = base.I32_trunc_sat_f64_u(bE)
	if W == E {
		l = 1
		goto f
	}
	a0 = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + E
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 != X {
		goto Q
	}
	if K == 195 {
		goto R
	}
	a2 = Fn2093(m, W, E, X)
	a = m.M
	l = a2
	goto f
Q:
	l = a0
	goto f
R:
	br = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	bt = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	l = base.B2i32(br == bs) & base.B2i32(bt == bu)
	goto f
O:
	at = float64(1)
	goto P
G:
	aw = u
	goto H
I:
	al = n
	goto J
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, c, k, l, H, n, I, o, p, J, K, L int32
	var N, O, P, q, Q, r, s, R, S, T, U, e, f, V, W, X int32
	var d, Y, Z int32
	var g, aa, ab, ac, h, t, u, v, i, ad float64
	var w, ae, af, ag, ah, x, ai, aj, ak, al, am, an, ao, ap, aq, y int64
	var z, A, ar, as, at, j, B, C, au, av, aw int64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+208)) < 131073 {
		goto e
	}
	Fn475(m, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1552)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+1544)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1520)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+1512)) = 4607182418800017408
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	aa = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+1432)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(w)
	l = base.I32_wrap_i64(w)
	if uint32(l) < 3 {
		goto b
	}
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n == H {
		goto b
	}
	if uint32(l1) < uint32(n) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	o = int32(uint32(l1) >> 5)
	p = I + o&134217472 + o&224
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	af = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(af^-1) == 0 {
		goto b
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(l1)>>9)))) = uint8(K)
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn2112(m, b+192, b+144, 88304, 1120248)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1568)))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn1322(m, b+2256, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = 0
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == P {
		goto f
	}
	if uint32(l1) < uint32(q) {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = int32(uint32(l1) >> 5)
	s = Q + r&134217472 + r&224
	an = *(*int64)(unsafe.Add(a, uint32(s)))
	ao = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ao^-1) == 0 {
		goto f
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn2112(m, b+2256, b+80, 88704, 1120752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn1325(m, b+2256, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto j
	}
	t = float64(0)
	if base.F64_gt(h, t)|base.F64_lt(h, t) == 1 {
		goto g
	}
c:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1520)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ad = *(*float64)(unsafe.Add(a, uint32(c)+1512))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn2003(m, 42, 72808)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l == 0 {
		goto k
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn728(m, b+176, b+16, 90384, b, 1120896, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
j:
	if e&255 == 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	f = b + 32
	j = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if j != 1 {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(f)))
	v = float64(0)
	d = base.F64_gt(u, v) | base.F64_lt(u, v)
d:
	if d == 0 {
		goto c
	}
	goto g
l:
	i = *(*float64)(unsafe.Add(a, uint32(f)))
	if j&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[0]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(i))))
		d = base.B2i32(X != V)
		goto d
	}
	if j == 4 {
		d = base.F64_ne(i, float64(0))
		goto d
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) != 0)
	goto d
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, v, i, aA, aB, c, O, w, aC, aD, aE, P, Q int32
	var R, S, x, aF, y, z, aG, aH, aI, aJ, aK, aL, k, aM, r, A int32
	var B, aN, aO, aP, s, aQ, C, aR, aS, aT, t, aU, T, j, aV, aW int32
	var d, U, D, aX, aY, aZ, V, W, X, E, a0, F, G, a1, a2, l int32
	var Y int32
	var Z, aa, ab, a3, a4, ac, e, ad, ae, a5, a6, a7, a8, a9, af, ag int64
	var H, ba, bb, I, ah, bc, bd, be, bf, f, bg, bh, J, bi, bj, bk int64
	var n, bl, bm, ai, g, aj, ak, bn, bo, bp, K, bq, br, bs, bt, bu int64
	var al, o int64
	var bv, bw, bx, by, am, p, an, ao, ap, L, bz, bA, h, aq, ar, as float64
	var N, bB, u, bC, bD, bE, at, au, av, aw, q float64
	ax = m.G0
	b = ax - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+192)) < 131073 {
		goto j
	}
	Fn475(m, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = 7
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ab != aa {
		goto k
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto k
	}
	o = aa
	q = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2256
	return
g:
	return
k:
	v = base.I32_wrap_i64(ab)
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	i = b + 160
	aA = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+128)))
	w = O + base.I32_trunc_sat_f64_u(bw)
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC == aA {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aD != 0 {
		goto s
	}
r:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
b:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	P = base.I32_wrap_i64(ae)
	if P == 33 {
		goto t
	}
	if P != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
l:
	m.G0 = c + 48
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Q = b + 112
	R = 7664
	S = 6
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if af&-129 == 67 {
		goto v
	}
	k = 0
c:
	if k == 0 {
		o = 7
		q = float64(0)
		goto a
	}
w:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aM + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = p
	H = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	if 1 < uint32((A+-1)&255) {
		goto x
	}
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) == 1 {
		goto m
	}
	f = H
	h = p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto y
	}
	aq = float64(0)
	if base.F64_gt(h, aq)|base.F64_lt(h, aq) != 1 {
		goto d
	}
	n = f
	u = h
o:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	T = base.I32_wrap_i64(n)
	if T != 33 {
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	j = b + 144
	aV = 0
	aW = m.G0
	d = aW - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(b+16)))
	D = U + base.I32_trunc_sat_f64_u(bC)
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == aV {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aY != 0 {
		goto B
	}
A:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
e:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	V = base.I32_wrap_i64(ak)
	if V == 33 {
		goto C
	}
	if V != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
p:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	W = 7648
	X = 8
	if K&-129 == 67 {
		goto E
	}
	l = 0
f:
	au = base.F64_convert_i32_s(l)
F:
	av = float64(0)
	Y = base.F64_ne(au, av)
	if Y != 0 {
		goto G
	}
	aw = av
H:
	if Y != 0 {
		goto I
	}
	al = 7
J:
	o = al
	q = aw
	goto a
q:
	ag = 7
	am = float64(0)
	if uint32(v&-5) < 3 {
		o = ag
		q = am
		goto a
	}
	if v&-129 == 67 {
		o = ag
		q = am
		goto a
	}
	goto w
s:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+aE)))
	if e == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto l
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bx))
	goto l
v:
	by = *(*float64)(unsafe.Add(a, uint32(Q)))
	x = base.I32_trunc_sat_f64_u(by)
	if R == x {
		k = 1
		goto c
	}
	aF = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG != S {
		goto K
	}
	if af == 195 {
		goto L
	}
	aH = Fn2093(m, R, x, S)
	a = m.M
	k = aH
	goto c
K:
	k = aF
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	aK = *(*int32)(unsafe.Add(a, uint32(z+6)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	k = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn2112(m, b+176, b+32, 73760, 1068768)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = bk
	u = bB
	goto o
m:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	bz = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bz
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn1302(m, b+2240, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = bf
	h = bA
	goto n
x:
	if A&255 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	B = b + 96
	I = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if I != 1 {
		goto M
	}
	ao = *(*float64)(unsafe.Add(a, uint32(B)))
	ap = float64(0)
	s = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
h:
	if s == 0 {
		f = H
		h = p
		goto n
	}
	goto m
M:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if I&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[0]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(L))))
		s = base.B2i32(aP != aN)
		goto h
	}
	if I == 4 {
		s = base.F64_ne(L, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto h
y:
	if f == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	C = b + 48
	J = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if J != 1 {
		goto N
	}
	ar = *(*float64)(unsafe.Add(a, uint32(C)))
	as = float64(0)
	t = base.F64_gt(ar, as) | base.F64_lt(ar, as)
i:
	if t != 0 {
		n = f
		u = h
		goto o
	}
	goto d
N:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if J&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[0]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(aT != aR)
		goto i
	}
	if J == 4 {
		t = base.F64_ne(N, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto i
z:
	if T == 6 {
		goto O
	}
	at = float64(0)
P:
	au = at
	goto F
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = *(*int64)(unsafe.Add(a, uint32(U+aZ)))
	if g == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1984(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto p
C:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	Fn1046(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bD))
	goto p
E:
	bE = *(*float64)(unsafe.Add(a, uint32(b)))
	E = base.I32_trunc_sat_f64_u(bE)
	if W == E {
		l = 1
		goto f
	}
	a0 = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + E
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 != X {
		goto Q
	}
	if K == 195 {
		goto R
	}
	a2 = Fn2093(m, W, E, X)
	a = m.M
	l = a2
	goto f
Q:
	l = a0
	goto f
R:
	br = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	bt = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	l = base.B2i32(br == bs) & base.B2i32(bt == bu)
	goto f
O:
	at = float64(1)
	goto P
G:
	aw = u
	goto H
I:
	al = n
	goto J
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, h, f, J, K, c, o, i, L, N, O, p, q int32
	var r, s, j, P, k, l, Q, R, S, T, U, V, g, W, X, n int32
	var Y, Z, aa, ab int32
	var d, t, ac, ad, u, e, v, w, ae, af, ag, ah, ai, x, aj, ak int64
	var y, al, am, z, an, ao, A, ap, aq, B, C, ar, as, at, au, av int64
	var aw, D, E, ax, ay, az, aA int64
	var aB, aC, aD, F, aE, aF, aG float64
	G = m.G0
	b = G - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+304)) < 131073 {
		goto f
	}
	Fn475(m, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = base.I32_wrap_i64(t)
	if h != 33 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	f = b + 240
	J = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b+160)))
	i = o + base.I32_trunc_sat_f64_u(aB)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == J {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != 0 {
		goto j
	}
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	p = base.I32_wrap_i64(w)
	if p == 33 {
		goto k
	}
	if p != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
g:
	m.G0 = c + 48
	ah = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	q = b + 144
	r = 7664
	s = 6
	x = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if x&-129 == 67 {
		goto m
	}
	g = 0
c:
	F = base.F64_convert_i32_s(g)
n:
	if base.F64_eq(F, float64(0)) != 0 {
		goto d
	}
	if t&4294967295 != 7 {
		goto o
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto d
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn2112(m, l0, b+128, 73544, 1068048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto d
	}
	if y != 7 {
		goto p
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto d
	}
p:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn2112(m, b+288, b+112, 73544, 1068120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if n < 6 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aG) == 0) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	A = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn661(m, b+272, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn898(m, b+256, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn348(m, b+192, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
r:
	m.G0 = b + 2352
	return
a:
	return
h:
	F = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+O)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto g
k:
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	aC = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aC))
	goto g
m:
	aD = *(*float64)(unsafe.Add(a, uint32(q)))
	j = base.I32_trunc_sat_f64_u(aD)
	if r == j {
		g = 1
		goto c
	}
	P = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + j
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != s {
		goto s
	}
	if x == 195 {
		goto t
	}
	R = Fn2093(m, r, j, s)
	a = m.M
	g = R
	goto c
s:
	g = P
	goto c
t:
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	U = *(*int32)(unsafe.Add(a, uint32(l+6)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	g = base.B2i32(S == T) & base.B2i32(U == V)
	goto c
d:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn1314(m, b+192, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto r
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	goto q
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, v, w, x, l, g, ab, ac, ad, ae, c, af, h int32
	var y, z, ag, A, ah, B, n, ai, aj, C, ak, e, al, D, am, E int32
	var F, an, ao, ap, G, aq, H, I, ar, as, at, o, p, q, J, K int32
	var r, i, au, av, aw, ax, f, ay, L, j, N, O, az, P, Q, aA int32
	var R, aB, aC, aD, S, aE, aF, aG, s, t, u int32
	var T, U, V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, d, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8 int64
	var a9, ba, bb, bc, bd float64
	Y = m.G0
	b = Y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+320)) < 131073 {
		goto d
	}
	Fn475(m, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
d:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[6]))))
	l = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = g + x
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	c = g
j:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = l1
	h = c + 32
	y = 0
k:
	z = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ag + h
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = U
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ah + h
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = U
	n = y + 2
	if 2 != n {
		h = h + 32
		y = n
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aj + c + n<<4
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(ai)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+c)+4)) = 3
	e = v + c
	a9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a9
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto a
	}
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == al {
		goto a
	}
	if uint32(c) < uint32(D) {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	E = int32(uint32(c) >> 5)
	F = am + E&134217472 + E&224
	aH = *(*int64)(unsafe.Add(a, uint32(F)))
	aI = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aI^-1) == 0 {
		goto a
	}
l:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>9)))) = uint8(ao)
a:
	ba = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ba
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto b
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if G == ap {
		goto b
	}
	if uint32(c) < uint32(G) {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	H = int32(uint32(c) >> 5)
	I = aq + H&134217472 + H&224
	aJ = *(*int64)(unsafe.Add(a, uint32(I)))
	aK = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aK^-1) == 0 {
		goto b
	}
m:
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
b:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X == 0 {
		goto n
	}
	if X != 7 {
		goto f
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto f
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		q = o
		goto p
	}
g:
	q = b
p:
	aP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
c:
	m.G0 = b + 2368
	return
e:
	return
i:
	ae = Fn2005(m, x, 37)
	a = m.M
	c = ae
	goto j
f:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[6]))))
	r = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(au) <= uint32(i) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = i + K
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(aw)
	f = i
r:
	ay = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	j = L + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	N = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(v+f))) = O
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = Fn1983(m, O, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q + aA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = P + 31
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	aB = 0
	aC = Fn1983(m, aB, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aC + aD
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = P + 28
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn352(m, b+192, b+176, aE, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG == 0 {
		goto s
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	s = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto h
	}
	if t&2147483519 == 67 {
		goto h
	}
	bd = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		u = s
		goto t
	}
h:
	u = b + 32
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto c
o:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto c
q:
	ax = Fn2005(m, K, 72)
	a = m.M
	f = ax
	goto r
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto c
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, I, J, K, e, L, o, p, q, g, N, h int32
	var i, O, P, c, Q, r, R, S, T, U int32
	var d, V, s, W, X, j, Y, Z, k, aa, ab, t, ac, ad, ae, af int64
	var u, l, ag, v, ah, w, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, x int64
	var y, z, A, B, n, C, at, D, E, au, av float64
	F = m.G0
	b = F - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+208)) < 131073 {
		goto d
	}
	Fn475(m, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if V&4294967167 != 67 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
i:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Q + l1
	au = *(*float64)(unsafe.Add(a, uint32(r)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(r)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn2112(m, b+144, b+80, 76336, 1081080)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = av
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn2112(m, b+160, b+64, 76208, 1081152)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1308(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
k:
	m.G0 = b + 2256
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn2112(m, b+144, b+112, 76752, 1081008)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = C
	if k&4294967167 == 67 {
		goto l
	}
	l = 0
	E = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	goto i
h:
	if s == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	f = b + 128
	j = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if j != 1 {
		goto n
	}
	A = *(*float64)(unsafe.Add(a, uint32(f)))
	B = float64(0)
	e = base.F64_gt(A, B) | base.F64_lt(A, B)
c:
	if e == 0 {
		goto f
	}
	goto e
n:
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if j&-129 == 67 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(n))))
		e = base.B2i32(K != I)
		goto c
	}
	if j == 4 {
		e = base.F64_ne(n, float64(0))
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto c
l:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	o = b + 96
	p = 76768
	q = 15
	t = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if t&-129 == 67 {
		goto o
	}
	c = 0
b:
	if c != 0 {
		goto p
	}
	D = float64(0)
q:
	if c != 0 {
		goto r
	}
	u = 195
s:
	l = u
	E = D
	goto m
o:
	at = *(*float64)(unsafe.Add(a, uint32(o)))
	g = base.I32_trunc_sat_f64_u(at)
	if p == g {
		c = 1
		goto b
	}
	N = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + g
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != q {
		goto t
	}
	if t == 195 {
		goto u
	}
	P = Fn2093(m, p, g, q)
	a = m.M
	c = P
	goto b
t:
	c = N
	goto b
u:
	ac = *(*int64)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	ae = *(*int64)(unsafe.Add(a, uint32(i+11)))
	af = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	c = base.B2i32(ac == ad) & base.B2i32(ae == af)
	goto b
p:
	D = C
	goto q
r:
	u = k
	goto s
j:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto k
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, f, D, E, t, j, aw, ax, ay, az, c, aA, F int32
	var aB, G, aC, u, aD, H, aE, I, J, aF, aG, aH, aI, K, k, aJ int32
	var aK, L, aL, N, O, aM, P, Q, v, l, aN, aO, aP, aQ, n, aR int32
	var aS, o, R, S, T, g, aT, aU, U, aV, aW, e, aX, h, w, V int32
	var x, aY, aZ, a0, y, z, A, a1, a2, W, X, a3, Y, Z, aa, B int32
	var p, a4, a5, a6, i, q, ab, a7, ac, a8, C, ad, ae, a9, ba, af int32
	var bb, bc, bd, be int32
	var r, ag, bf, bg, ah, ai, bh, aj, bi, bj, bk, bl, bm, ak, al, am int64
	var an, ao, s, ap, aq, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var ar int64
	var by, as, bz, d float64
	at = m.G0
	b = at - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+240)) < 131073 {
		goto d
	}
	Fn475(m, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	t = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if uint32(aw) <= uint32(j) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))) = j + E
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(j)>>4)))) = uint8(ay)
	c = j
i:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA+c))) = l1
	F = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aB + c + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+c)+4)) = 1
	u = f + c
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = by
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto b
	}
	aD = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if H == aD {
		goto b
	}
	if uint32(c) < uint32(H) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	I = int32(uint32(c) >> 5)
	J = aE + I&134217472 + I&224
	bf = *(*int64)(unsafe.Add(a, uint32(J)))
	bg = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bg^-1) == 0 {
		goto b
	}
j:
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(c)>>9)))) = uint8(aG)
b:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+aH)))
	K = f + aI
	as = *(*float64)(unsafe.Add(a, uint32(K)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	k = int32(*(*uint8)(unsafe.Add(a, uint32(K)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(k)
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto e
	}
k:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	L = Fn1983(m, aJ, 6)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + aL
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 375
	O = b + 208
	aM = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[6]))))
	v = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if uint32(aN) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = l + Q
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(l)>>4)))) = uint8(aP)
	n = l
m:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(n)
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aS + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aM)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aR)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	R = n + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto n
	}
	T = S
o:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	bz = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = f + base.I32_trunc_sat_f64_u(bz)
	aT = 1537
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aT)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(L)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aU)
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if U != 0 {
		goto p
	}
	aV = 0
	aW = m.G0
	e = aW - 32
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[36])))
	w = Fn2073(m, h, h)
	a = m.M
	V = h << 3
	if V == aV {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aY, x+107488, V)
q:
	if h < 1 {
		goto r
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 107488
	z = aZ
	A = a0
s:
	ah = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ah&-8796093022208 != -1618481116086272 {
		W = A
		goto t
	}
	a1 = Fn2082(m, base.I32_wrap_i64(ah))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(a1)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	bh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bh
	Fn2079(m, w, z, e)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = a2
t:
	X = z + 1
	if h != X {
		y = y + 8
		z = X
		A = W
		goto s
	}
r:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(w)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn1004(m, b+160, b+128, 1064376, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	if k != 72 {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	Z = 72
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[6]))))
	B = Y * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(a4) <= uint32(p) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = p + aa
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(p)>>4)))) = uint8(Z)
	i = p
x:
	q = f + i
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	bl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	ab = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(ab)))
	ak = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto c
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	am = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(am) {
		goto z
	}
	an = am
A:
	s = an
f:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ba + i
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	if s == 0 {
		goto B
	}
	ap = s
C:
	*(*int64)(unsafe.Add(a, uint32(af+a9)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(i)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	bn = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn670(m, b+160, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
D:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2288
	return
a:
	return
h:
	az = Fn2005(m, E, 37)
	a = m.M
	c = az
	goto i
e:
	Fn2003(m, 42, 73624)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = Fn2005(m, Q, 7)
	a = m.M
	n = aQ
	goto m
n:
	T = R
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(U)
	goto u
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn2112(m, b+192, b+96, 108552, 1270224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	Fn1301(m, b+160, b+80, b+64, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
w:
	a6 = Fn2005(m, aa, Z)
	a = m.M
	i = a6
	goto x
c:
	s = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	ae = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	s = base.I64_extend_i32_u(ae) | -2212217395085312
	goto f
z:
	an = 9221120237041090560
	goto A
g:
	a7 = 0
	ac = Fn1983(m, a7, 4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ac + a8
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(d, float64(0))
	if uint64(ao) < 4294967296 {
		goto G
	}
	ad = 2
H:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	ae = ac
	goto F
G:
	ad = 1
	goto H
B:
	ap = -2243003720663040
	goto C
}
func Fn458(m *base.Module, l0 float64) float64 {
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
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, h, e, S, T, c, q, i, U, V, W, r, s int32
	var t, u, j, X, k, l, Y, Z, aa, ab, ac, ad, f, v, w, ae int32
	var af, n, ag, ah, ai, g, aj, ak, al, x, am int32
	var y, an, ao, z, d, A, B, ap, aq, ar, as, at, C, D, E, au int64
	var av, aw, ax, ay, az, aA, aB, F, aC, aD, o, aE, aF, aG, aH, aI int64
	var aJ, G int64
	var aK, aL, aM, aN, H, I, J, K, L, N, O, p, aO, aP float64
	P = m.G0
	b = P - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+192)) < 131073 {
		goto g
	}
	Fn475(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if y != 7 {
		goto k
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto a
	}
k:
	h = base.I32_wrap_i64(y)
	if h != 33 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	e = b + 176
	S = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = q + base.I32_trunc_sat_f64_u(aL)
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == S {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if V != 0 {
		goto n
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
c:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	r = base.I32_wrap_i64(B)
	if r == 33 {
		goto o
	}
	if r != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	s = b + 128
	t = 7664
	u = 6
	C = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if C&-129 == 67 {
		goto q
	}
	f = 0
d:
	H = base.F64_convert_i32_s(f)
r:
	if base.F64_eq(H, float64(0)) != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, _consts[38]))
	J = *(*float64)(unsafe.Add(a, _consts[39]))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto s
	}
	if D != 1 {
		goto e
	}
	if base.F64_eq(I, J) != 0 {
		goto a
	}
e:
	ay = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn1305(m, b+160, b+80, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(F+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+160))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto a
	}
i:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn2112(m, b+2240, b+32, 69504, 1050904)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if 33030144 <= uint32(b+2240) {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+2240)) < 131073 {
		goto j
	}
	Fn475(m, b+2240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
j:
	x = base.I32_trunc_sat_f64_u(aO) << 4
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[42]))) = 6
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[43]))) = aP
u:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 4288
	return
b:
	return
a:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn477(m, b+2240, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto u
l:
	H = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto r
n:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if d == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1984(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
o:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aM = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto h
q:
	aN = *(*float64)(unsafe.Add(a, uint32(s)))
	j = base.I32_trunc_sat_f64_u(aN)
	if t == j {
		f = 1
		goto d
	}
	X = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + j
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y != u {
		goto v
	}
	if C == 195 {
		goto w
	}
	Z = Fn2093(m, t, j, u)
	a = m.M
	f = Z
	goto d
v:
	f = X
	goto d
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	ac = *(*int32)(unsafe.Add(a, uint32(l+6)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	f = base.B2i32(aa == ab) & base.B2i32(ac == ad)
	goto d
s:
	v = base.I32_wrap_i64(D)
	w = base.I32_wrap_i64(E)
	if w&-129 != 67 {
		goto x
	}
	if v&-129 == 67 {
		goto y
	}
x:
	if w != v {
		goto e
	}
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(J) {
		goto e
	}
	goto a
y:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ae = Fn2095(m, b+112, b+96)
	a = m.M
	if ae != 0 {
		goto a
	}
	goto e
t:
	if F == 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	n = b + 48
	o = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if o != 1 {
		goto z
	}
	N = *(*float64)(unsafe.Add(a, uint32(n)))
	O = float64(0)
	g = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	if g != 0 {
		goto a
	}
	goto i
z:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if o&-129 == 67 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[0]))
		ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(ai != ag)
		goto f
	}
	if o == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, am, an, ao, y, z, A, n, ap, B, C, aq, ar, o, p int32
	var q, D, E, F, G, r, g, as, at, H, e, I, au, av, c, J int32
	var s, aw, ax, ay, K, L, N, O, t, az, u, v, aA, aB, f, aC int32
	var aD, aE, aF, h, w int32
	var P, aG, Q, R, S, aH, aI, aJ, aK, T, aL, aM, aN, aO, aP, aQ int64
	var U, d, V, W, aR, aS, aT, aU, aV, X, aW, aX, aY, aZ, a0, a1 int64
	var Y, i, a2 int64
	var Z, a3, j, aa, a4, ab, ac, k, ad, a5, a6, a7, ae, l, af, ag float64
	var ah, ai, aj, x, ak float64
	al = m.G0
	b = al - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+192)) < 131073 {
		goto g
	}
	Fn475(m, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = aG & 4294967167
	if Q == 67 {
		goto j
	}
	if Q == 67 {
		goto k
	}
	Z = float64(0)
l:
	j = Z
m:
	aa = float64(0)
	if base.F64_gt(j, aa)|base.F64_lt(j, aa) != 1 {
		k = j
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	Fn657(m, l0, b+80, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a4) != 1 {
		goto o
	}
	ab = float64(0)
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == 2 {
		goto q
	}
	ac = float64(1)
r:
	k = ac
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	ad = float64(0)
	if base.F64_gt(k, ad)|base.F64_lt(k, ad) != 1 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 33 {
		goto t
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	e = b + 144
	I = 48
	au = 0
	av = m.G0
	c = av - I
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+I)))
	s = J + base.I32_trunc_sat_f64_u(a5)
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if aw == au {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ax != 0 {
		goto v
	}
u:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
b:
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aR
	K = base.I32_wrap_i64(W)
	if K == 33 {
		goto w
	}
	if K != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	aU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	L = b + 32
	N = 69528
	O = 8
	X = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if X&-129 == 67 {
		goto y
	}
	f = 0
c:
	l = base.F64_convert_i32_s(f)
z:
	af = float64(0)
	if base.F64_gt(l, af)|base.F64_lt(l, af) != 0 {
		ak = l
		goto A
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	Fn486(m, b+2240, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(Y+-1) {
		goto B
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ah = float64(0)
	w = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
i:
	ak = base.F64_convert_i32_u(w)
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
s:
	m.G0 = b + 2256
	return
a:
	return
j:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1302(m, b+176, b+128, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	y = b + 96
	z = 69336
	A = 1
	T = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if T&-129 == 67 {
		goto C
	}
	g = 0
d:
	j = base.F64_convert_i32_s(g)
	goto m
k:
	Z = float64(1)
	goto l
C:
	a3 = *(*float64)(unsafe.Add(a, uint32(y)))
	n = base.I32_trunc_sat_f64_u(a3)
	if z == n {
		g = 1
		goto d
	}
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + n
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if aq != A {
		r = ap
		goto e
	}
	if T == 195 {
		goto D
	}
	ar = Fn2093(m, z, n, A)
	a = m.M
	g = ar
	goto d
e:
	g = r
	goto d
D:
	o = C + 4
	p = B + 69340
	q = 0
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = base.B2i32(D == E)
	if D != E {
		r = F
		goto e
	}
	G = 1
	if q != 0 {
		o = o + G
		p = p + G
		q = q + -1
		goto E
	}
	r = F
	goto e
o:
	ab = float64(1)
	goto p
q:
	ac = ab
	goto r
t:
	if H == 6 {
		goto F
	}
	ae = float64(0)
G:
	l = ae
	goto z
v:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(J+ay)))
	if d == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1984(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
w:
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a6))
	goto h
y:
	a7 = *(*float64)(unsafe.Add(a, uint32(L)))
	t = base.I32_trunc_sat_f64_u(a7)
	if N == t {
		f = 1
		goto c
	}
	az = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + t
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if aA != O {
		goto H
	}
	if X == 195 {
		goto I
	}
	aB = Fn2093(m, N, t, O)
	a = m.M
	f = aB
	goto c
H:
	f = az
	goto c
I:
	aW = *(*int64)(unsafe.Add(a, uint32(v+4)))
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	aY = *(*int64)(unsafe.Add(a, uint32(v+4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	f = base.B2i32(aW == aX) & base.B2i32(aY == aZ)
	goto c
F:
	ae = float64(1)
	goto G
B:
	if base.B2i32(Y == 0) != 0 {
		w = 1
		goto i
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	if i != 1 {
		goto J
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)))
	aj = float64(0)
	h = base.F64_gt(ai, aj) | base.F64_lt(ai, aj)
f:
	w = base.B2i32(h == 0)
	goto i
J:
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	if i&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(x))))
		h = base.B2i32(aF != aD)
		goto f
	}
	if i == 4 {
		h = base.F64_ne(x, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto f
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, v, w, x, d, y, z, A int32
	var B, C int32
	var c, h, D, E, F, i, G, H, f, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak int64
	var j, k, l, n, g float64
	o = m.G0
	b = o - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+352)) < 131073 {
		goto c
	}
	Fn475(m, b+352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	r = Fn976(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(r)
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	Fn2112(m, b+320, b+240, 69576, 1049968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if u != 6 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn582(m, b+256, b+144)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(i+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1301(m, b+304, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
i:
	m.G0 = b + 2400
	return
a:
	return
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	Fn2112(m, b+272, b+224, 69408, 1051912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn1308(m, l0, b+208, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn2112(m, b+288, b+112, 69408, 1050976)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1308(m, b+304, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	e = b + 128
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	n = float64(0)
	d = base.F64_gt(l, n) | base.F64_lt(l, n)
b:
	if d == 0 {
		goto e
	}
	goto d
j:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(g))))
		d = base.B2i32(x != v)
		goto b
	}
	if f == 4 {
		d = base.F64_ne(g, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto b
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, d, x, y, z, c, A, B, C, D, E int32
	var F, G, H, g, I, h, J, K, L int32
	var i, j, N, O, P, Q, R, S, T, U, k, V, W, e, X, Y int64
	var Z, aa, ab, ac, ad, ae, l, n int64
	var o, p, q, r, f, af, ag, ah float64
	_ = C
	s = m.G0
	b = s - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+192)) < 131073 {
		goto c
	}
	Fn475(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if j != 5 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn614(m, l0, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = b + 4288
	return
a:
	return
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn489(m, b+2240, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(k+-1) {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn657(m, b+176, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+176))
	C = base.B2i32(33030144 <= uint32(b+2240))
	if 33030144 <= uint32(b+2240) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+2240)) < 131073 {
		goto g
	}
	Fn475(m, b+2240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[43])) = af
	*(*int64)(unsafe.Add(a, _consts[42])) = 6
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2240) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+2240)) < 131073 {
		goto h
	}
	Fn475(m, b+2240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	g = H + base.I32_trunc_sat_f64_u(ag)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[49])) = I
	if j == 195 {
		goto l
	}
	h = 5
m:
	*(*int32)(unsafe.Add(a, _consts[50])) = h
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(g + 4)
	ah = *(*float64)(unsafe.Add(a, _consts[52]))
	if 33030144 <= uint32(b+2240) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+2240)) < 131073 {
		goto i
	}
	Fn475(m, b+2240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ah), int32(2))
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn483(m, l0, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn490(m, l0, b+96, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
k:
	if k == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	d = b + 112
	e = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if e != 1 {
		goto n
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	r = float64(0)
	c = base.F64_gt(q, r) | base.F64_lt(q, r)
b:
	if c == 0 {
		goto f
	}
	goto e
n:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	if e&-129 == 67 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(f))))
		c = base.B2i32(z != x)
		goto b
	}
	if e == 4 {
		c = base.F64_ne(f, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(f) != 0)
	goto b
l:
	h = 4
	goto m
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, k, V, W, X, f, Y, Z, w, aa, x, y int32
	var l, g, ab, ac, ad, ae, h, af, ag, i, z, A, B, C, c, ah int32
	var ai, aj, D, ak, al, d, am, e, n, E, o, an, ao, ap, p, q int32
	var r, aq, ar, F, G, as, at, au int32
	var j, av, aw, ax, ay, H, az, aA, s, aB, aC, aD, aE, aF, t, aG int64
	var aH, aI, u, I, J, aJ, K, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, L int64
	var N, O, P, Q, v, aV, aW, aX float64
	R = m.G0
	b = R - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+256)) < 131073 {
		goto d
	}
	Fn475(m, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn674(m, b+240, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(H+-1) {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+240))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	if t == 0 {
		goto h
	}
	if t != 7 {
		goto f
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aV) != 0 {
		goto f
	}
h:
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = b + 192
	aa = 4
	x = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[6]))))
	l = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = g + y
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	h = g
j:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(h)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ag + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	z = h + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto k
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = C + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aI)
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ah)
	ai = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ai)
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	aj = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aj)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	if D != 0 {
		goto m
	}
	ak = 0
	al = m.G0
	d = al - 32
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[54])))
	n = Fn2073(m, e, e)
	a = m.M
	E = e << 3
	if E == ak {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+an, o+70176, E)
n:
	if e < 1 {
		goto o
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 70176
	q = ao
	r = ap
p:
	I = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if I&-8796093022208 != -1618481116086272 {
		F = r
		goto q
	}
	aq = Fn2082(m, base.I32_wrap_i64(I))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aq)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	Fn2079(m, n, q, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ar
q:
	G = q + 1
	if e != G {
		p = p + 8
		q = G
		r = F
		goto p
	}
o:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(n)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	Fn1004(m, b+160, b+64, 1050616, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn673(m, b+160, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		m.G0 = b + 2304
		return
	}
a:
	return
s:
	Fn2003(m, 42, 69368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Y == 0 {
		goto s
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn728(m, b+224, b+96, 4392, b+80, 1051192, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	if H == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	k = b + 112
	s = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if s != 1 {
		goto t
	}
	P = *(*float64)(unsafe.Add(a, uint32(k)))
	Q = float64(0)
	f = base.F64_gt(P, Q) | base.F64_lt(P, Q)
c:
	if f == 0 {
		goto b
	}
	goto e
t:
	v = *(*float64)(unsafe.Add(a, uint32(k)))
	if s&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[0]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(v))))
		f = base.B2i32(X != V)
		goto c
	}
	if s == 4 {
		f = base.F64_ne(v, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto c
i:
	ae = Fn2005(m, y, 7)
	a = m.M
	h = ae
	goto j
k:
	B = z
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto r
}
func Fn569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, p, V, h, be, e, W, bf, y, X, Y, z, Z, aa, bg int32
	var bh, bi, f, ab, c, ac, ad, ae, A, q, bj, bk, bl, i, g, af int32
	var B, C, ag, D, ah, ai, aj, r, E, bm, ak, al, am, an, ao, F int32
	var ap, bn, aq, G, H, ar, I, as, at, au, s, J, bo, av, aw, ax int32
	var ay, az, aA, aB, d, bp, k, K, aC, bq, aD, aE, aF, aG, aH, t int32
	var aI, u, br, aJ, aK, bs, bt, bu, bv, L, aL, l, aM, N, aN, j int32
	var bw, O, aO, bx, aP, aQ, P, v, by, bz, bA, bB, w, bC, bD, aR int32
	var aS, Q, R, aT, S, aU, aV, aW, x, T, bE, aX, aY, aZ, a0, a1 int32
	var a2, a3 int32
	var bF, bG, a4, n, bH, bI, bJ, a5, a6, bK, a7, bL int64
	var a8, a9, o, ba, bM, U, bN, bb, bO, bP, bQ, bR, bc float64
	_ = bf
	bd = m.G0
	b = bd - 128
	m.G0 = b
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	p = b + 80
	V = 32
	h = b + V
	be = m.G0
	e = be - V
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if a4 == 1 {
		goto f
	}
	a8 = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(p))) = a8
	if a4 != 1 {
		goto h
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(h)))
	n = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	W = Fn2108(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto a
	}
	bf = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto i
	}
	o = a9
j:
	if base.I32_wrap_i64(n) == 2 {
		goto k
	}
	a5 = n
l:
	y = base.I32_wrap_i64(a5)
	X = y & -129
	if X != 67 {
		goto b
	}
	if y != 1 {
		goto b
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto m
	}
	f = 0
a:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	if f != 0 {
		goto n
	}
	ba = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(p))) = ba
h:
	m.G0 = e + 32
	bM = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(bM, float64(0)) != 0 {
		bc = float64(30432)
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = 1
	bN = Fn1998(m, U, ab)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ad = 195
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(ab)%32))+uint32(_consts[6]))))
	A = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(bj) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = q + ae
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(q)>>4)))) = uint8(ad)
	i = q
r:
	g = c + i
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bb = base.F64_add(U, bN)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn891(m, b+80, b+16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+80))
	B = base.I32_trunc_sat_f64_u(bO)
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	if C < 1 {
		goto s
	}
	ag = 2147483647
	if uint32(B) < uint32(ag) {
		goto t
	}
	D = ag
u:
	ah = af + i
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto v
	}
	aj = ai
w:
	r = aj
	E = D
x:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bm)
	ak = r + 1
	if ak < r {
		goto y
	}
	al = ak
z:
	am = E + 1
	if am < C+D {
		r = al
		E = am
		goto x
	}
s:
	an = C + af
	ao = 0
	if ao < an {
		goto A
	}
	F = ao
B:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F + ap
	bn = 32
	*(*uint8)(unsafe.Add(a, uint32(g+F)+4)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn575(m, b+80, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+80))
	G = base.I32_trunc_sat_f64_u(bP)
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	if H < ap {
		goto C
	}
	ar = 2147483647
	if uint32(G) < uint32(ar) {
		goto D
	}
	I = ar
E:
	as = aq + i
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto F
	}
	au = at
G:
	s = au
	J = I
H:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+J))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bo)
	av = s + 1
	if av < s {
		goto I
	}
	aw = av
J:
	ax = J + 1
	if ax < H+I {
		s = aw
		J = ax
		goto H
	}
C:
	ay = H + aq
	az = 0
	if az < ay {
		goto K
	}
	aA = az
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = b + 64
	d = b + 80
	bp = m.G0
	k = bp - 32
	m.G0 = k
	bQ = Fn1997(m, U, k)
	a = m.M
	K = base.I32_trunc_sat_f64_s(base.F64_div(bQ, float64(60000)))
	if K < 0 {
		goto M
	}
	aC = 43
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aC)
	bq = 10272
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(bq)
	aD = K >> 31
	aE = K ^ aD - aD
	aF = 60
	aG = base.I32_div_u_s(aE, aF)
	aH = base.I32_rem_u_s(aG, int32(100))
	t = 10
	aI = base.I32_div_u_s(aH, t)
	u = 48
	br = aI | u
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(br)
	aJ = aE - aG*aF
	aK = base.I32_div_u_s(aJ&255, t)
	bs = aK | u
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bs)
	bt = aH - aI*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bt)
	bu = aJ - aK*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bv != 0 {
		goto O
	}
	L = 33561747
P:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aL != 0 {
		goto Q
	}
	j = 7
c:
	bw = 41
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(bw)
	m.G0 = k + 32
	O = j + 1
	aO = j + 5
	if uint32(aO) < 8193 {
		goto R
	}
	bx = Fn2005(m, aO, 195)
	a = m.M
	w = bx
d:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = bD + w
	*(*int32)(unsafe.Add(a, uint32(aR))) = O
	if O == bC {
		goto S
	}
	base.MemoryCopy(m, aR+4, d, O)
S:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(w)
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+64))
	Q = base.I32_trunc_sat_f64_u(bR)
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	if R < 1 {
		goto T
	}
	aT = 2147483647
	if uint32(Q) < uint32(aT) {
		goto U
	}
	S = aT
V:
	aU = aS + i
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto W
	}
	aW = aV
X:
	x = aW
	T = S
Y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+x)+4)) = uint8(bE)
	aX = x + 1
	if aX < x {
		goto Z
	}
	aY = aX
aa:
	aZ = T + 1
	if aZ < R+S {
		x = aY
		T = aZ
		goto Y
	}
T:
	a0 = R + aS
	a1 = 0
	if a1 < a0 {
		goto ab
	}
	a2 = a1
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	bc = base.F64_convert_i32_u(i)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 128
	return
f:
	a8 = float64(1)
	goto g
i:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a9))
	goto j
e:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+aa)))
	f = base.B2i32(bi == bg)
	goto a
b:
	z = 0
	if y != 1 {
		f = z
		goto a
	}
	if X != 67 {
		f = z
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = z
		goto a
	}
	Z = base.I32_trunc_sat_f64_u(o)
	if Z != 0 {
		aa = Z
		goto e
	}
	f = 1
	goto a
k:
	a5 = 1
	goto l
m:
	Y = base.I32_trunc_sat_f64_u(o)
	if Y != 0 {
		aa = Y
		goto e
	}
	f = 1
	goto a
n:
	ba = float64(0)
	goto o
q:
	bl = Fn2005(m, ae, ad)
	a = m.M
	i = bl
	goto r
t:
	D = B
	goto u
v:
	aj = ah
	goto w
y:
	al = 2147483647
	goto z
A:
	F = an
	goto B
D:
	I = G
	goto E
F:
	au = as
	goto G
I:
	aw = 2147483647
	goto J
K:
	aA = ay
	goto L
M:
	aC = 45
	goto N
Q:
	l = 7
	aM = aL
ad:
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(aM)
	N = l + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(L+l+-6))))
	if aN == 0 {
		j = N
		goto c
	}
	if uint32(l) < 45 {
		l = N
		aM = aN
		goto ad
	}
	j = N
	goto c
O:
	L = k
	goto P
R:
	a3 = 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+a3)>>3))+uint32(_consts[56]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[6]))))
	P = aP * a3
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	if !(uint32(by) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7]))) = v + aQ
		bz = *(*int32)(unsafe.Add(a, _consts[9]))
		bA = 195
		*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(v)>>4)))) = uint8(bA)
		w = v
		goto d
	}
	bB = Fn2005(m, aQ, 195)
	a = m.M
	w = bB
	goto d
U:
	S = Q
	goto V
W:
	aW = aU
	goto X
Z:
	aY = 2147483647
	goto aa
ab:
	a2 = a0
	goto ac
}
func Fn570(m *base.Module, l0 int32, l1 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	if aR != 0 {
		goto q
	}
	Fn2007(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn576(m, b+144, b+80)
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
	Fn578(m, b+96, b+32)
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
	aj = Fn2108(m, c+16, c)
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
	Fn577(m, b+128, b+64, b+48)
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[56]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[6]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
	a0 = Fn1977(m, aZ, 33561946, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[60]))
	bu = *(*int64)(unsafe.Add(a, _consts[61]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bv = *(*int64)(unsafe.Add(a, _consts[63]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[64]))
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
	au = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn2027(m, k, R)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	aU = Fn2025(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[6]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a5 != 0 {
		goto ab
	}
	Fn2007(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[59]))
	be = Fn1977(m, bd, 33561946, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[60]))
	bz = *(*int64)(unsafe.Add(a, _consts[61]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bA = *(*int64)(unsafe.Add(a, _consts[63]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[64]))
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
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn2027(m, l, W)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[56]))))
	a8 = Fn2025(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[6]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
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
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn852(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn592(m *base.Module, l0 int32, l1 int32) {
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
	Fn1134(m, b+240, b+176, b+160, b+144)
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
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(X))+12))
	if J != 0 {
		goto c
	}
	Fn1040(m, b+224, 72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn976(m)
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
	O = Fn2108(m, b+128, b+112)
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
	Fn771(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
d:
	Fn2003(m, 42, 5024)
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
	k = 4674804582931496960
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn657(m, b+256, b+96, b+80)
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
	Fn1312(m, b+304, b+48, b+32)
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
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4674575884512919552
		goto b
	}
j:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn899(m, l0, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, am, an, ao, s, h, t, ap, aq, ar, as, at, E, au, av, aw int64
	var ax, ay, az, F, j, aA, aB, aC, G, aD, aE, H, k, aF, aG, aH int64
	var I int64
	var aI, b, p, u, aJ, aK, aL, aM, aN, J, K, L, l, aO, N, v int32
	var O, P, Q, aP, w, aQ, q, i, aR, c, R, aS, x, S, T, y int32
	var U, V, aT, aU, aV, d, r, aW, e, W, aX, z, X, Y, A, Z int32
	var aa, aY, aZ, a0, f, ab int32
	var a1, a2, a3, g, ac, B, ad, C, ae, af, ag, ah, n, ai, a4, aj float64
	var ak, o, al, a5 float64
	_, _, _ = aO, aS, aX
	D = 0
	aI = m.G0
	b = aI - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = p + base.I32_trunc_sat_f64_u(a1)
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(p+aL)+4))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am != 1 {
		goto m
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = a2
n:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
p:
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(C)
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(s)
	aO = base.B2i32(l&-129 == 67)
	N = K
q:
	v = N & (aJ + -1)
	O = *(*int32)(unsafe.Add(a, uint32(p+aK+v<<2)))
	switch O + 1 {
	case 0:
		goto e
	case 1:
		ab = -1
		goto r
	default:
	}
	h = *(*int64)(unsafe.Add(a, uint32(p+aM+O<<3+-8)))
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	ae = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if t != 1 {
		goto t
	}
	if s != 1 {
		goto d
	}
	if base.F64_ne(ae, C) != 0 {
		goto d
	}
c:
	ab = v
r:
	m.G0 = b + 144
	return ab
m:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn783(m, b+128, b+96)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		a3 = *(*float64)(unsafe.Add(a, uint32(b)+128))
		g = a3
		goto n
	}
	return 0
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto u
	}
	ac = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ac)), g)
	if base.F64_lt(B, float64(0)) != 0 {
		goto v
	}
	ad = B
w:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
u:
	K = J
	goto p
v:
	ad = base.F64_add(B, ac)
	goto w
e:
	N = v + 1
	goto q
s:
	if h&4398046511104 != 0 {
		P = b + 128
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
d:
	af = *(*float64)(unsafe.Add(a, uint32(b)+112))
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if E != 1 {
		goto x
	}
	if s != 1 {
		goto f
	}
	if base.F64_ne(af, C) != 0 {
		goto f
	}
	goto c
t:
	Q = base.I32_wrap_i64(t)
	if Q&-129 != 67 {
		goto y
	}
	if l&-129 == 67 {
		goto z
	}
y:
	if Q != l {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ae) != L {
		goto d
	}
	goto c
z:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	aP = Fn2095(m, b+80, b+64)
	a = m.M
	if aP != 0 {
		goto c
	}
	goto d
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	q = b + 128
	i = b + 16
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	F = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if F == 1 {
		goto A
	}
	ag = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(q))) = ag
	if F != 1 {
		goto C
	}
	ah = *(*float64)(unsafe.Add(a, uint32(i)))
	j = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	R = Fn2108(m, c+16, c)
	a = m.M
	if R != 2 {
		d = R
		goto a
	}
	aS = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto D
	}
	n = ah
E:
	if base.I32_wrap_i64(j) == 2 {
		goto F
	}
	G = j
G:
	x = base.I32_wrap_i64(G)
	S = x & -129
	if S != 67 {
		goto h
	}
	if x != 1 {
		goto h
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto H
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	if d != 0 {
		goto I
	}
	ai = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(q))) = ai
C:
	m.G0 = c + 32
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(a4, float64(0)) != 0 {
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	r = b + 128
	aW = m.G0
	e = aW - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	H = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if H == 1 {
		goto K
	}
	aj = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(r))) = aj
	if H != 1 {
		goto M
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aH
	W = Fn2108(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto b
	}
	aX = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto N
	}
	o = ak
O:
	if base.I32_wrap_i64(k) == 2 {
		goto P
	}
	I = k
Q:
	z = base.I32_wrap_i64(I)
	X = z & -129
	if X != 67 {
		goto i
	}
	if z != 1 {
		goto i
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto R
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	if f != 0 {
		goto S
	}
	al = float64(1)
T:
	*(*float64)(unsafe.Add(a, uint32(r))) = al
M:
	m.G0 = e + 32
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto e
	}
	goto c
x:
	w = base.I32_wrap_i64(E)
	if w&-129 != 67 {
		goto U
	}
	if l&-129 == 67 {
		goto V
	}
U:
	if w != l {
		goto j
	}
	if base.I32_trunc_sat_f64_u(af) == L {
		goto c
	}
j:
	if w != 1 {
		goto e
	}
	goto f
V:
	au = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	aQ = Fn2095(m, b+48, b+32)
	a = m.M
	if aQ != 0 {
		goto c
	}
	goto j
A:
	ag = float64(1)
	goto B
D:
	n = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ah))
	goto E
k:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+V)))
	d = base.B2i32(aV == aT)
	goto a
h:
	y = 0
	if x != 1 {
		d = y
		goto a
	}
	if S != 67 {
		d = y
		goto a
	}
	if base.F64_ne(n, float64(0)) != 0 {
		d = y
		goto a
	}
	U = base.I32_trunc_sat_f64_u(n)
	if U != 0 {
		V = U
		goto k
	}
	d = 1
	goto a
F:
	G = 1
	goto G
H:
	T = base.I32_trunc_sat_f64_u(n)
	if T != 0 {
		V = T
		goto k
	}
	d = 1
	goto a
I:
	ai = float64(0)
	goto J
K:
	aj = float64(1)
	goto L
N:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ak))
	goto O
l:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+aa)))
	f = base.B2i32(a0 == aY)
	goto b
i:
	A = 0
	if z != 1 {
		f = A
		goto b
	}
	if X != 67 {
		f = A
		goto b
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = A
		goto b
	}
	Z = base.I32_trunc_sat_f64_u(o)
	if Z != 0 {
		aa = Z
		goto l
	}
	f = 1
	goto b
P:
	I = 1
	goto Q
R:
	Y = base.I32_trunc_sat_f64_u(o)
	if Y != 0 {
		aa = Y
		goto l
	}
	f = 1
	goto b
S:
	al = float64(0)
	goto T
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	J = Fn600(m, b+112)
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
	L = Fn601(m, b+96, b+80, b+64)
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
	Fn783(m, b+144, b+48)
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
	Fn783(m, b+144, b+32)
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
	x = Fn2108(m, b+16, b)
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
func Fn624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, b, o, e, an, a7, A, B, p, ao, ap, q, S, aq, ar, T int32
	var as, at, au, d, U, C, V, av, a8, W, aw, ax, ay, a9, az, D int32
	var X, h, ba, bb, bc, bd, be, r, aA, E, F, aB, aC, i, Y, G int32
	var bf, f, s, bg, bh, bi, aD, aE, H, bj, g, aF, t, aG, aH, aI int32
	var bk, aJ, I, Z, j, bl, bm, bn, bo, bp, u, aK, v, aa, aL, aM int32
	var ab, ac, aN, J, aO, K, bq, aP, br, bs, bt, aQ, ad, ae, aR, af int32
	var ag, aS, bu, aT, L, ah, N, ai, aU, bv, aj, aV, aW, aX, bw, aY int32
	var O, ak, k, bx, by, bz, bA, bB, w, aZ, P, Q, a0, a1, x, y int32
	var al, bC, a2, a3, bD, a4, am int32
	var bE, R, l, c, bF, n, z float64
	var a5, bG, bH, bI int64
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = o + base.I32_trunc_sat_f64_u(bE)
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an != -1 {
		d = an
		goto g
	}
	R = float64(0)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(o+(a7-A)+-4)))
	if B < 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= p {
		goto o
	}
	q = 1
b:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < S {
		goto p
	}
	if B < A {
		c = R
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(q)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	T = base.I32_trunc_sat_f64_s(l)
q:
	if T < 0 {
		c = R
		goto a
	}
	as = T
r:
	c = base.F64_convert_i32_u(as)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	d = base.I32_trunc_sat_f64_s(c)
g:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	C = U + l0
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	av = V + d
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if av <= a8 {
		i = l0
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aw = av << 1
	ax = aw << (uint(W) % 32)
	ay = int32(int64(ax) + int64(int32(12)))
	if uint32(ay) < 8193 {
		goto s
	}
	a9 = Fn2005(m, ay, 0)
	a = m.M
	r = a9
c:
	aA = 2147483647
	if uint32(r) < uint32(aA) {
		goto t
	}
	E = aA
u:
	F = U + E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	aB = V << (uint(W&31) % 32)
	if aB == 0 {
		i = E
		goto j
	}
	aC = 12
	base.MemoryCopy(m, F+aC, C+aC, aB)
	i = E
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != 195 {
		goto v
	}
	G = o + i
	bf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bf == 0 {
		goto w
	}
v:
	if d < 1 {
		am = i
		goto k
	}
	f = i
	s = 0
x:
	if Y != 195 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= s {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e+4+s))))
	n = base.F64_convert_i32_u(bh)
z:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		z = n
		goto d
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		z = n
		goto d
	}
	H = base.I32_trunc_sat_f64_s(n)
A:
	if H < 256 {
		L = f
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o+f)+8))
	if bj != 0 {
		L = f
		goto l
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = g + f
	t = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = aG << 1
	aI = aH + 12
	if uint32(aI) < 8193 {
		goto B
	}
	bk = Fn2005(m, aI, 0)
	a = m.M
	u = bk
e:
	aK = 2147483647
	if uint32(u) < uint32(aK) {
		goto C
	}
	v = aK
D:
	aa = g + v
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	if t < aL {
		goto m
	}
	aM = t & 3
	if uint32(t) < 4 {
		ae = 0
		goto E
	}
	ab = v
	ac = f
	aN = 0
F:
	J = g + ab
	aO = 12
	K = g + ac
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K+aO))))
	*(*uint16)(unsafe.Add(a, uint32(J+aO))) = uint16(bq)
	aP = 14
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K+13))))
	*(*uint16)(unsafe.Add(a, uint32(J+aP))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K+aP))))
	*(*uint16)(unsafe.Add(a, uint32(J+16))) = uint16(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(K+15))))
	*(*uint16)(unsafe.Add(a, uint32(J+18))) = uint16(bt)
	aQ = 4
	ad = aN + aQ
	if t&2147483644 != ad {
		ab = ab + 8
		ac = ac + aQ
		aN = ad
		goto F
	}
	if aM == 0 {
		goto m
	}
	ae = ad
E:
	aR = 12
	af = v + ae<<1 + g + aR
	ag = ae + f + g + aR
	aS = aM
G:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bu)
	aT = aS + -1
	if aT != 0 {
		af = af + 2
		ag = ag + 1
		aS = aT
		goto G
	}
m:
	L = v
l:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ah + L
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	aU = ai + 1
	bv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aU <= bv {
		x = L
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aV = aU << 1
	aW = aV << (uint(aj) % 32)
	aX = int32(int64(aW) + int64(int32(12)))
	if uint32(aX) < 8193 {
		goto H
	}
	bw = Fn2005(m, aX, 0)
	a = m.M
	w = bw
f:
	aZ = 2147483647
	if uint32(w) < uint32(aZ) {
		goto I
	}
	P = aZ
J:
	Q = ah + P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	a0 = ai << (uint(aj&31) % 32)
	if a0 == 0 {
		x = P
		goto n
	}
	a1 = 12
	base.MemoryCopy(m, Q+a1, N+a1, a0)
	x = P
n:
	y = o + x
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bC == 0 {
		goto K
	}
	*(*uint16)(unsafe.Add(a, uint32(y+al<<1)+12)) = uint16(H)
L:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = al + a2
	a3 = s + a2
	if d != a3 {
		f = x
		s = a3
		goto x
	}
	am = x
k:
	m.G0 = b + 64
	return am
o:
	if !(85 <= uint32(p)) {
		q = 2
		goto b
	}
	if !(87 <= uint32(p)) {
		q = 4
		goto b
	}
	if p == 90 {
		goto M
	}
	ao = 8
N:
	if p == 89 {
		goto O
	}
	ap = ao
P:
	q = ap
	goto b
M:
	ao = 4
	goto N
O:
	ap = 2
	goto P
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto Q
	}
	aq = 2147483647
R:
	if base.F64_ne(l, l) != 0 {
		goto S
	}
	ar = aq
T:
	T = ar
	goto q
p:
	if S*q+A <= B {
		as = S
		goto r
	}
	c = R
	goto a
Q:
	aq = -2147483648
	goto R
S:
	ar = 0
	goto T
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto U
	}
	at = 2147483647
V:
	if base.F64_ne(c, c) != 0 {
		goto W
	}
	au = at
X:
	d = au
	goto g
U:
	at = -2147483648
	goto V
W:
	au = 0
	goto X
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(ax)+int64(int32(19))))>>3))+uint32(_consts[56]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[6]))))
	X = az * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	ba = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	if uint32(ba) <= uint32(h) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))) = h + D
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = 254
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(h)>>4)))) = uint8(bd)
	if D == bb {
		r = h
		goto c
	}
	base.MemoryFill(m, U+h, int32(0), D)
	r = h
	goto c
Y:
	be = Fn2005(m, D, 0)
	a = m.M
	r = be
	goto c
t:
	E = r
	goto u
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d == 0 {
		goto Z
	}
	base.MemoryCopy(m, G+a4+12, e+4, d)
Z:
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + d
	am = i
	goto k
aa:
	Fn2003(m, 42, 39368)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ac
	}
	aD = 2147483647
ad:
	if base.F64_ne(z, z) != 0 {
		goto ae
	}
	aE = aD
af:
	H = aE
	goto A
y:
	if Y != 67 {
		goto aa
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(s)
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	Fn577(m, b+48, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		bF = *(*float64)(unsafe.Add(a, uint32(b)+48))
		n = bF
		goto z
	}
ab:
	return 0
ac:
	aD = -2147483648
	goto ad
ae:
	aE = 0
	goto af
B:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+19)>>3))+uint32(_consts[56]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[6]))))
	Z = aJ * 12
	j = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	if uint32(bl) <= uint32(j) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = j + I
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = 254
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(j)>>4)))) = uint8(bo)
	if I == bm {
		u = j
		goto e
	}
	base.MemoryFill(m, g+j, int32(0), I)
	u = j
	goto e
ag:
	bp = Fn2005(m, I, 0)
	a = m.M
	u = bp
	goto e
C:
	v = u
	goto D
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aW)+int64(int32(19))))>>3))+uint32(_consts[56]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[6]))))
	ak = aY * 12
	k = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	if uint32(bx) <= uint32(k) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7]))) = k + O
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	bA = 254
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(k)>>4)))) = uint8(bA)
	if O == by {
		w = k
		goto f
	}
	base.MemoryFill(m, ah+k, int32(0), O)
	w = k
	goto f
ah:
	bB = Fn2005(m, O, 0)
	a = m.M
	w = bB
	goto f
I:
	P = w
	goto J
K:
	*(*uint8)(unsafe.Add(a, uint32(y+al)+12)) = uint8(H)
	goto L
}
func Fn689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, k, s, W, l, X, Y, Z, f, aa, t, ab, ac, c int32
	var d, ad, ae, af, n, u, g, o, v, ag, w, ah, ai, x, y, z int32
	var h, A, aj, ak, al, p, B, am, C, an, D, ao, E, F int32
	var ap, aq, i, ar, as, G, at, au, q, av, aw, H, ax, ay, az, I int64
	var aA, aB, J int64
	var K, L, N, O, P, r, aC, j, Q, R, S, T, e float64
	U = m.G0
	b = U - 160
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if V != 0 {
		e = float64(0)
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn582(m, b+144, b+96)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if i == 0 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = base.I32_trunc_sat_f64_u(K)
	if i != 7 {
		goto h
	}
	if k == 0 {
		goto c
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	s = base.I32_wrap_i64(i)
	if s == 7 {
		t = k
		goto g
	}
	if s != 33 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn792(m, b+144, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(G+-1) {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	N = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(L, N) | base.F64_lt(L, N) ^ 1)
e:
	Q = float64(0)
	if base.F64_ne(j, Q) != 0 {
		e = Q
		goto a
	}
k:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + k
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ad != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
m:
	if n < 1 {
		goto c
	}
	u = d + 12
	g = 0
	o = c + 8
n:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if v != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	w = c + ag + g*20
	y = w + 18
	z = w
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(h)
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
	if h == 5 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	S = float64(0)
	aj = Fn803(m, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != -1 {
		e = S
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if p != 0 {
		goto q
	}
	B = u
r:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if p != 0 {
		goto s
	}
	C = 20
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+am+g*C+16))))
	if an&8 != 0 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	J = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	D = Fn2108(m, b+16, b)
	a = m.M
	if D != 2 {
		E = D
		goto u
	}
	if 1 < uint32((h+-1)&255) {
		goto b
	}
	if h == 2 {
		goto v
	}
	T = R
w:
	if base.F64_ne(T, float64(0)) != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+304))
	E = base.B2i32(ao == 0)
u:
	if E != 0 {
		e = S
		goto a
	}
b:
	F = g + 1
	if n != F {
		g = F
		o = o + 12
		goto n
	}
c:
	e = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 160
	return
g:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+t)+4)))
	j = base.F64_convert_i32_u(ac & 1)
	goto e
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn663(m, b+128, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	if base.I32_wrap_i64(H) != 7 {
		goto k
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+112))
	t = base.I32_trunc_sat_f64_u(aC)
	goto g
d:
	return
j:
	if base.B2i32(G == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	l = b + 64
	q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if q != 1 {
		goto x
	}
	O = *(*float64)(unsafe.Add(a, uint32(l)))
	P = float64(0)
	f = base.F64_gt(O, P) | base.F64_lt(O, P)
f:
	j = base.F64_convert_i32_u(base.B2i32(f == 0))
	goto e
x:
	r = *(*float64)(unsafe.Add(a, uint32(l)))
	if q&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(r))))
		f = base.B2i32(Z != X)
		goto f
	}
	if q == 4 {
		f = base.F64_ne(r, float64(0))
		goto f
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto f
l:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	n = af
	goto m
o:
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	ai = *(*int32)(unsafe.Add(a, uint32(c+ah+v*24)+8))
	x = o + ai
	y = x + 9
	z = x
	goto p
q:
	B = c + al + p*24 + 8
	goto r
s:
	C = 12
	goto t
v:
	T = base.F64_convert_i32_u(A)
	goto w
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn582(m, b+112, b+64)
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	O = Fn803(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[66]))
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
	aH = Fn803(m, b+32)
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
	Fn669(m, b+80, b+16, b)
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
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
	at = *(*int32)(unsafe.Add(a, _consts[66]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn675(m, l0, b+112, b+96, b+80, l4)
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	am = *(*int32)(unsafe.Add(a, _consts[66]))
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
	af = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn815(m, l0, b+64, b+48, b+32, l4)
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
	av = *(*int32)(unsafe.Add(a, _consts[66]))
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
	B = *(*int32)(unsafe.Add(a, _consts[66]))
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
	au = Fn2095(m, b+16, b)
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
	G = Fn1189(m, D, g, l4)
	a = m.M
	if G == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ad, w, ae, af, ag, ah, ai, aj, ak, al, x, n, y, z, am int64
	var an, A, ao, ap, aq, ar, as, B, at, au, av, aw, C, o, D, ax int64
	var ay, az, j, E, aA, aB, aC, aD, aE, aF, F, p, G, aG int64
	var aH, b, k, H, aI, aJ, aK, e, aL, I, J, q, K, L, aM, c int32
	var h, aN, aO, N, aP, O, r, P, l, s, aQ, d, i, aR, aS, aT int32
	var aU int32
	var aV, t, Q, R, S, T, U, V, f, W, aW, aX, u, X, Y, Z float64
	var aa, ab, ac, g, aY float64
	_ = aS
	v = 0
	aH = m.G0
	b = aH - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	k = base.I32_wrap_i64(w)
	if 4294967283 < uint32(k+-92) {
		goto a
	}
	H = k + -11
	if 27 < uint32(H) {
		goto i
	}
	if int32(1)<<(uint(H)%32)&134217731 != 0 {
		goto a
	}
i:
	switch k + -67 {
	case 0, 5:
		goto a
	case 1, 2, 3, 4:
		goto j
	default:
	}
	if k == 195 {
		goto a
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn657(m, b+224, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ != 6 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn1312(m, b+208, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	e = base.I32_wrap_i64(n)
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aV) == 0) != 0 {
		goto c
	}
	y = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn672(m, b+208, b+96, b+80, 1083501751)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	if base.B2i32(uint32(e+-92) < 4294967284)&(base.B2i32(e != 72)&base.B2i32(e != 38)&base.B2i32(uint32(e+-13) < 4294967294)) != 0 {
		goto l
	}
	if A&4294967295 != 6 {
		goto a
	}
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	I = b + 208
	J = 16
	q = b + J
	K = 1
	L = 0
	B = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	h = Fn2073(m, L, 6)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	Fn2079(m, h, L, c+48)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	Fn2079(m, h, K, c+32)
	a = m.M
	C = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	Fn2079(m, h, 2, c+J)
	a = m.M
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch aN + -53 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	N = base.I32_trunc_sat_f64_s(f)
p:
	if N&1 != 0 {
		goto q
	}
	W = base.F64_convert_i32_s(K)
r:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = W
	D = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	Fn2079(m, h, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(h)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aW = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
g:
	m.G0 = b + 256
	return
c:
	Fn2003(m, 42, 4176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2003(m, 42, 4072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(aP+-11) {
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1149(m, b+208, b+32, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aX))
	goto g
b:
	return
m:
	if base.I32_trunc_sat_f64_u(t) == 63800 {
		goto t
	}
	U = float64(0)
u:
	if o == 6 {
		goto v
	}
	V = float64(0)
w:
	f = V
	goto d
o:
	if base.I32_trunc_sat_f64_u(t) == 63848 {
		goto x
	}
	S = float64(0)
y:
	if o == 6 {
		goto z
	}
	T = float64(0)
A:
	f = T
	goto d
n:
	if base.I32_trunc_sat_f64_u(t) == 63832 {
		goto B
	}
	Q = float64(0)
C:
	if o == 6 {
		goto D
	}
	R = float64(0)
E:
	f = R
	goto d
B:
	Q = float64(1)
	goto C
D:
	R = Q
	goto E
x:
	S = float64(1)
	goto y
z:
	T = S
	goto A
t:
	U = float64(1)
	goto u
v:
	V = U
	goto w
f:
	aO = Fn1992(m, f)
	a = m.M
	N = aO
	goto p
q:
	W = float64(4)
	goto r
s:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	O = b + 208
	r = b + 64
	P = 48
	l = b + P
	s = 0
	aQ = m.G0
	d = aQ - 96
	m.G0 = d
	i = Fn2073(m, s, 6)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aD
	Fn2079(m, i, s, d+P)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	Fn2079(m, i, 1, d+32)
	a = m.M
	F = 2
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	Fn2079(m, i, 2, d+16)
	a = m.M
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch aR + -53 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		g = float64(0)
	}
e:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto h
	}
I:
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = base.F64_convert_i32_s(s)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn2079(m, i, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(i)
	m.G0 = d + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto g
F:
	if base.I32_trunc_sat_f64_u(u) == 63800 {
		goto J
	}
	ab = float64(0)
K:
	if p == 6 {
		goto L
	}
	ac = float64(0)
M:
	g = ac
	goto e
H:
	if base.I32_trunc_sat_f64_u(u) == 63848 {
		goto N
	}
	Z = float64(0)
O:
	if p == 6 {
		goto P
	}
	aa = float64(0)
Q:
	g = aa
	goto e
G:
	if base.I32_trunc_sat_f64_u(u) == 63832 {
		goto R
	}
	X = float64(0)
S:
	if p == 6 {
		goto T
	}
	Y = float64(0)
U:
	g = Y
	goto e
R:
	X = float64(1)
	goto S
T:
	Y = X
	goto U
N:
	Z = float64(1)
	goto O
P:
	aa = Z
	goto Q
J:
	ab = float64(1)
	goto K
L:
	ac = ab
	goto M
h:
	aS = Fn1992(m, g)
	a = m.M
	goto I
}
func Fn716(m *base.Module, l0 int32) int32 {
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
	Fn665(m, b+96, b+48)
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
	Fn1040(m, b+64, f)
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn665(m, b+96, b+16)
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
	Fn1040(m, b+112, 7)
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
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = av
	d = au
b:
	m.G0 = b + 128
	return d
h:
	R = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(I))+5)))
	if S != 0 {
		g = R
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	if U == V {
		d = T
		goto b
	}
	W = Fn976(m)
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
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = aa + x
	g = x
	goto c
a:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn663(m, b+112, b+32)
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
	Fn663(m, b+112, b)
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
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, V, W, b, i, d, c, r, X, Y, Z, s, t, u, v, w int32
	var l, aa, ab, ac, x, y, ad, g, z, ae, A, af, ag, B, C, ah int32
	var e, D, j, E, F, G, ai, aj, ak, H, n, I, J, k, K, L int32
	var al, N, am, an, ao, O, P, ap, Q, R, aq, ar, as, S, at, au int32
	var o, av, aw, ax, p, ay, az, T, aA, aB, aC, f int32
	var aD, aE, h float64
	var aF, aG, aH, aI, aJ, aK, aL, aM, U, aN, aO int64
	_ = X
	q = l3
	V = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(aD)
	c = i + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&16 == V {
		s = r
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = Z
h:
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t|128 != 195 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(aE)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto i
	}
	w = v
j:
	l = i + w
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa < 1 {
		goto b
	}
	if t == 67 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	x = ab
l:
	if 9 < uint32(x+-48) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = 1
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if y != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ad
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	C = 1
	ah = Fn721(m, b, B+C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e + C
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	j = i + ah + e*20
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto d
	}
	G = base.I32_trunc_sat_f64_s(h)
o:
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&40 != 8 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = i + ak
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	I = int32(int64(H) + int64(int32(20)<<(uint(n)%32)))
	J = l2
p:
	k = J & int32(int64(int32(2)<<(uint(n)%32))+int64(int32(-1)))
	if int32(1)<<(uint(n)%32) < 32769 {
		goto q
	}
	K = 2
	L = I + int32(uint32(k)>>(uint(K)%32))*20 + k<<(uint(K)%32)&12
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = D
e:
	if uint32(base.I32_wrap_i64(U)) < 3 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	ao = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	if O == ao {
		f = e
		goto a
	}
	P = int32(uint32(d) >> 4)
	if uint32(d) < uint32(O) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = int32(uint32(d) >> 5)
	R = ap + Q&134217472 + Q&224
	aN = *(*int64)(unsafe.Add(a, uint32(R)))
	aO = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aO^-1) == 0 {
		goto s
	}
r:
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
s:
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(as+P))))
	if S == 7 {
		f = e
		goto a
	}
	if S == 246 {
		f = e
		goto a
	}
	at = 7
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	o = int32(uint32(d) >> 13)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+o))))
	switch av + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	f = e
a:
	m.G0 = b + 80
	return f
i:
	w = u
	goto j
k:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	x = ac
	goto l
m:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(g) {
		goto v
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	z = Fn685(m, y, b+48, l2, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto w
	}
	if z != 0 {
		aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
		A = g + 1
		af = Fn721(m, b+32, A)
		a = m.M
		ag = 0
		*(*uint8)(unsafe.Add(a, uint32(i+af+g+g<<3&448))) = uint8(ag)
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
		f = g
		goto a
	}
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn722(m, b+64, b+16)
	a = m.M
	B = g
	goto n
w:
	return 0
d:
	if base.F64_lt(h, float64(0)) != 0 {
		goto x
	}
	E = 2147483647
y:
	if base.F64_ne(h, h) != 0 {
		goto z
	}
	F = E
A:
	G = F
	goto o
x:
	E = -2147483648
	goto y
z:
	F = 0
	goto A
B:
	an = e + 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(an)
	goto e
f:
	J = k + 1
	goto p
q:
	N = I + k>>3*20 + k<<1&14
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if am == 0 {
		goto B
	}
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>4)))) = uint8(at)
	goto c
u:
	if d&8191 != 0 {
		goto c
	}
	goto g
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[72]))
	p = ax + o*12
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ay&8 == aw {
		T = o
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = az
C:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aB = base.I32_rem_u_s(d-T<<13, aA)
	if aB == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn695(m, l0, b+32, b+16, b, aN, l4, l5)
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if P == aU {
		goto b
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	R = int32(uint32(c) >> 5)
	S = aV + R&134217472 + R&224
	bC = *(*int64)(unsafe.Add(a, uint32(S)))
	bD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(bD^-1) == 0 {
		goto s
	}
r:
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
s:
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aY+Q))))
	if T == 7 {
		goto b
	}
	if T == 246 {
		goto b
	}
	aZ = 7
	a0 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>4)))) = uint8(aZ)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto g
t:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[72]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab == bi {
		goto a
	}
	if uint32(c) < uint32(ab) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = int32(uint32(c) >> 5)
	ad = bj + ac&134217472 + ac&224
	bG = *(*int64)(unsafe.Add(a, uint32(ad)))
	bH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
A:
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = bm + int32(uint32(c)>>4)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 7 {
		goto a
	}
	if af == 246 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[71]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, g, H, I, J, e, K, h int32
	var l, L, N, O int32
	var n, P, Q, R, S, f, o, p, T, U, q, V, W, i, r, s int64
	var X, Y, Z, aa, ab, ac int64
	var ad, ae, c, j, t, u, d, af, v, w, x, y, k, ag, ah float64
	z = m.G0
	b = z - 256
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if A != 0 {
		goto g
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l4))) = n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C != 1 {
		goto i
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = ad
j:
	j = float64(0)
	if base.F64_gt(c, j)|base.F64_lt(c, j) != 1 {
		d = j
		goto c
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	d = c
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_gt(d, float64(9.007199254740991e+15)) != 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn751(m, b+240, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	F = Fn1145(m, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
a:
	m.G0 = b + 256
	return
e:
	Fn2003(m, 45, 36456)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2003(m, 42, 41064)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn750(m, b+240, b+144)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		ae = *(*float64)(unsafe.Add(a, uint32(b)+240))
		c = ae
		goto j
	}
b:
	return
k:
	t = float64(0)
	u = base.F64_trunc(c)
	if base.F64_eq(u, t) != 0 {
		d = t
		goto c
	}
	d = u
	goto c
f:
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ag) == 62304 {
		goto a
	}
	r = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn672(m, b+240, b+48, b+32, 132808088)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if h&-129 == 67 {
		goto a
	}
	if h < 6 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	l = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != l) == l {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn682(m, b+208, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
l:
	if q == 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	g = b + 64
	i = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if i != 1 {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(g)))
	y = float64(0)
	e = base.F64_gt(x, y) | base.F64_lt(x, y)
d:
	if e == 0 {
		goto a
	}
	goto f
m:
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	if i&-129 == 67 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(k))))
		e = base.B2i32(J != H)
		goto d
	}
	if i == 4 {
		e = base.F64_ne(k, float64(0))
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(k) != 0)
	goto d
}
func Fn751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, g, h, n, H, I, o, p, J, q, r, s, i, t, K int32
	var u, L, v, w, x, j, N, O, P, Q, R, S int32
	var y, k, z, A, T, U, B, C, V, W int64
	var X, d, e, D, Y, c, l, E, F, f float64
	G = m.G0
	b = G - 96
	m.G0 = b
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(y)
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	k = y & 4294967295
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(X)
	n = 0
	if base.B2i32(k == 7)&base.B2i32(h == n) == n {
		goto i
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
e:
	m.G0 = b + 96
	return
f:
	Fn2003(m, 45, 36456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2003(m, 42, 44848)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2003(m, 42, 44768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	switch g + -13 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	z = 4675883203838345216
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn672(m, b+80, b+32, b+16, -1789537174)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	C = B & 4294967295
	if C != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto e
a:
	l = float64(0)
	if base.F64_gt(c, l)|base.F64_lt(c, l) != 1 {
		f = l
		goto c
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	f = c
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto f
	}
	if base.F64_gt(f, float64(9.007199254740991e+15)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto e
m:
	if k != 14 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + h
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = L & 2147483647
	if 2147483645 < uint32(v) {
		goto p
	}
	e = base.F64_convert_i32_u(v)
q:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	j = base.I32_trunc_sat_f64_s(e)
r:
	if j < 0 {
		goto s
	}
	c = base.F64_convert_i32_u(j)
	goto a
l:
	if k != 13 {
		goto k
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	o = I + h
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(H <= p) {
		c = float64(0)
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = J & 2147483647
	if 2147483645 < uint32(q) {
		goto t
	}
	d = base.F64_convert_i32_u(q)
u:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(d)
v:
	if i < 0 {
		goto w
	}
	t = i
x:
	c = base.F64_convert_i32_u(t)
	goto a
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto y
	}
	r = 2147483647
z:
	if base.F64_ne(d, d) != 0 {
		goto A
	}
	s = r
B:
	i = s
	goto v
t:
	d = float64(-1)
	goto u
y:
	r = -2147483648
	goto z
A:
	s = 0
	goto B
w:
	t = p
	goto x
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto C
	}
	w = 2147483647
D:
	if base.F64_ne(e, e) != 0 {
		goto E
	}
	x = w
F:
	j = x
	goto r
p:
	e = float64(-1)
	goto q
C:
	w = -2147483648
	goto D
E:
	x = 0
	goto F
s:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	c = base.F64_convert_i32_s(N)
	goto a
b:
	return
n:
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = D
	if C == 1 {
		c = D
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn750(m, b+80, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = Y
	goto a
o:
	E = float64(0)
	F = base.F64_trunc(c)
	if base.F64_eq(F, E) != 0 {
		f = E
		goto c
	}
	f = F
	goto c
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, D, e, ab, E, ba, bb, ac, ad, f, ae, g, af int32
	var ag, bc, h, k, bd, be, bf, F, bg, ah, G, r, bh, bi, ai, bj int32
	var bk, bl, bm, aj, ak, H, s, bn, bo, bp, al, bq, i, l, br, bs int32
	var bt, I, bu, am, J, t, bv, bw, an, bx, by, bz, bA, n, ao, K int32
	var L, ap, aq, ar, as, at, u, au, bB, av, v, bC, w, x, aw, o int32
	var ax, ay, p, N, bD, O, P, bE, az, y, aA, aB, aC, aD, aE, Q int32
	var R, aF, bF, bG, aG, aH int32
	var aI, bH, bI, bJ, bK, bL, bM, aJ, bN, bO, aK, S, bP, bQ, aL, aM int64
	var T, aN, U, aO, aP, z, aQ, aR, aS, bR, bS, bT, aT, V, bU, bV int64
	var aU, aV, W, aW, X, aX, aY, A, aZ, a0, a1, bW, Y, a2, bX, bY int64
	var bZ int64
	var b0, b1, b2, j, a3, a4, c, a5, Z, a6, aa, B, b3, C, d, q float64
	_, _, _, _, _, _ = be, bj, bm, bs, bx, bA
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto q
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l3))) = aI
q:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn776(m, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bK
	D = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = base.I32_trunc_sat_f64_u(b0)
	E = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 1 {
		goto r
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b1
s:
	a3 = float64(0)
	if base.F64_gt(j, a3)|base.F64_lt(j, a3) != 1 {
		f = D
		goto a
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = j
		goto t
	}
	a4 = base.F64_trunc(j)
	if base.F64_eq(a4, float64(0)) != 0 {
		f = D
		goto a
	}
	c = a4
t:
	if base.F64_le(c, float64(0)) != 0 {
		f = D
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(E)) != 0 {
		f = E
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_s(c)
a:
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 195 {
		a6 = a5
		a2 = aJ
		goto h
	}
	ae = e + base.I32_trunc_sat_f64_u(a5)
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = g + 6
	if uint32(af) < 8193 {
		goto u
	}
	ag = 195
	bc = m.G0
	h = bc - 32
	m.G0 = h
	k = af
i:
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	if bd != 0 {
		goto v
	}
	Fn2007(m)
	a = m.M
	goto i
f:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn750(m, b+48, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	j = b2
	goto s
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	ac = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	ad = ac
z:
	f = ad
	goto a
w:
	ac = -2147483648
	goto x
y:
	ad = 0
	goto z
h:
	u = base.I32_trunc_sat_f64_u(a6)
	aa = float64(0)
	if base.I32_wrap_i64(a2) != 0 {
		goto A
	}
	if u == 0 {
		q = aa
		goto b
	}
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if au != -1 {
		y = au
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	B = float64(0)
	bB = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)))
	v = av + base.I32_trunc_sat_f64_u(b3)
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(av+(bC-w)+-4)))
	if x < bB {
		d = B
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < aw {
		P = aw
		goto j
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(bZ)
	if 83 <= o {
		goto C
	}
	p = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < N {
		goto D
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
E:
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
	az = base.I32_trunc_sat_f64_s(d)
F:
	y = az
B:
	if E-f < y {
		q = aa
		goto b
	}
	if 1 <= y {
		goto G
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
	ao = 4
	K = n + e + ao
	L = ae + ao
	ap = g
H:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(aq) <= 255 {
		goto I
	}
	Z = float64(0)
	Y = 0
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	a6 = Z
	a2 = Y
	goto h
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[56]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[6]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	if uint32(bn) <= uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))) = s + ak
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(s)>>4)))) = uint8(bp)
	n = s
	goto e
L:
	n = ai
	goto e
M:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bR) >> 20)
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
	bm = Fn1977(m, bl, 33561946, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))) = r + ah
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(r)>>4)))) = uint8(ag)
	ai = r
	goto n
v:
	be = 0
	bN = *(*int64)(unsafe.Add(a, _consts[60]))
	bO = *(*int64)(unsafe.Add(a, _consts[61]))
	aK = bN + bO
	S = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bP = *(*int64)(unsafe.Add(a, _consts[63]))
	if bP < 51 {
		U = S
		goto O
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[64]))
	aL = bQ << 1
	aM = 134217728
	if aL < aM {
		goto P
	}
	T = aM
Q:
	if S < T {
		goto R
	}
	aN = S
S:
	U = aN
O:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aP) < uint64(aO) {
		goto T
	}
	z = 0
U:
	aQ = 1048576
	if uint64(aQ) < uint64(z) {
		goto V
	}
	aR = aQ
W:
	if uint64(z) < uint64(U) {
		goto X
	}
	aS = U
Y:
	if aK < aS {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aK)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	bf = Fn2027(m, k, ag)
	a = m.M
	ai = bf
	goto n
P:
	T = aL
	goto Q
R:
	aN = T
	goto S
T:
	z = int64(uint64(aO-aP) >> 2)
	goto U
V:
	aR = z
	goto W
X:
	aS = aR
	goto Y
aa:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	bg = Fn2025(m, F)
	a = m.M
	if bg == 0 {
		goto M
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[6]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	if uint32(bh) <= uint32(r) {
		k = ah
		goto i
	}
	goto N
K:
	al = 195
	bq = m.G0
	i = bq - 32
	m.G0 = i
	l = ak
o:
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	if br != 0 {
		goto ab
	}
	Fn2007(m)
	a = m.M
	goto o
ac:
	n = an
	goto e
ad:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = by
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bW) >> 20)
	bz = *(*int32)(unsafe.Add(a, _consts[59]))
	bA = Fn1977(m, bz, 33561946, i)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7]))) = t + am
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(t)>>4)))) = uint8(al)
	an = t
	goto p
ab:
	bs = 0
	bS = *(*int64)(unsafe.Add(a, _consts[60]))
	bT = *(*int64)(unsafe.Add(a, _consts[61]))
	aT = bS + bT
	V = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bU = *(*int64)(unsafe.Add(a, _consts[63]))
	if bU < 51 {
		X = V
		goto af
	}
	bV = *(*int64)(unsafe.Add(a, _consts[64]))
	aU = bV << 1
	aV = 134217728
	if aU < aV {
		goto ag
	}
	W = aV
ah:
	if V < W {
		goto ai
	}
	aW = V
aj:
	X = aW
af:
	aX = 134217728
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aY) < uint64(aX) {
		goto ak
	}
	A = 0
al:
	aZ = 1048576
	if uint64(aZ) < uint64(A) {
		goto am
	}
	a0 = aZ
an:
	if uint64(A) < uint64(X) {
		goto ao
	}
	a1 = X
ap:
	if aT < a1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aT)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	bt = Fn2027(m, l, al)
	a = m.M
	an = bt
	goto p
ag:
	W = aU
	goto ah
ai:
	aW = W
	goto aj
ak:
	A = int64(uint64(aX-aY) >> 2)
	goto al
am:
	a0 = A
	goto an
ao:
	a1 = a0
	goto ap
ar:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[56]))))
	bu = Fn2025(m, I)
	a = m.M
	if bu == 0 {
		goto ad
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[6]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	if uint32(bv) <= uint32(t) {
		l = am
		goto o
	}
	goto ae
m:
	as = 0
	if as < g {
		goto as
	}
	at = as
at:
	*(*int32)(unsafe.Add(a, uint32(e+n))) = at
	Z = base.F64_convert_i32_u(n)
	Y = 195
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aq)
	ar = ap + -1
	if ar != 0 {
		K = K + 1
		L = L + 2
		ap = ar
		goto H
	}
	goto m
as:
	at = g
	goto at
C:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto au
	}
	ax = 8
av:
	if o == 89 {
		goto aw
	}
	ay = ax
ax:
	p = ay
	goto d
au:
	ax = 4
	goto av
aw:
	ay = 2
	goto ax
k:
	bD = Fn1992(m, C)
	a = m.M
	O = bD
	goto E
D:
	if N*p+w <= x {
		P = N
		goto j
	}
	d = B
	goto c
l:
	bE = Fn1992(m, d)
	a = m.M
	az = bE
	goto F
G:
	aA = f + ab
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto ay
	}
	aC = aB
az:
	aD = 2147483647
	if uint32(u) < uint32(aD) {
		goto aA
	}
	aE = aD
aB:
	Q = aE + e + 4
	R = aC + e + 4
	aF = y
aC:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF != bG {
		q = aa
		goto b
	}
	aG = 1
	aH = aF + -1
	if aH != 0 {
		Q = Q + aG
		R = R + aG
		aF = aH
		goto aC
	}
	q = float64(1)
	goto b
ay:
	aC = aA
	goto az
aA:
	aE = u
	goto aB
}
func Fn782(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, s, t, u, v, i, j, k, l, f, w, x, y, z int64
	var n, A, B, o, C, D, E, F, G, H int64
	var I, a, g, J, K, L, N, O, P, Q, R, S int32
	var T, h, U, V, p, q, r float64
	d = 0
	I = m.G0
	a = I - 288
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == d {
		goto b
	}
	if e != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
e:
	g = base.I32_wrap_i64(e)
	if uint32(g+-1) < 2 {
		goto c
	}
	if g == 195 {
		goto c
	}
	if g != 67 {
		goto f
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	Fn1134(m, a+240, a+160, a+144, a+128)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	i = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	k = 4658340495817179136
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	Fn661(m, a+256, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if base.I32_wrap_i64(f) != 1 {
		goto d
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	if f != 1 {
		goto h
	}
	p = h
	q = h
i:
	r = base.F64_sub(q, p)
	if base.F64_eq(r, r) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
j:
	m.G0 = a + 288
	return
k:
	Fn2003(m, 42, 44696)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2003(m, 42, 5024)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	goto g
a:
	return
d:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	o = 4676373586024333312
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn657(m, a+208, a+48, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if P != 6 {
		goto k
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1312(m, a+192, a+16, a)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	goto j
h:
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	Fn783(m, a+272, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	U = *(*float64)(unsafe.Add(b, uint32(a)+272))
	Fn783(m, a+256, a+64)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	p = V
	q = U
	goto i
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, o, p, e, q, L, g, r, N, O, s, P, Q, R, t int32
	var u, S, T, v, h, i, c, w, U, V, x, W, y, X, z, A int32
	var B, Y, Z, C, D, j, E, F, aa, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, f float64
	var n, G, H, aj, ak, al, d, am, an, ao, ap, I, J, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _ = R, T, U, ac, ae
	K = m.G0
	b = K - 256
	m.G0 = b
	o = -1
	p = 0
j:
	if o == 1 {
		B = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = 0
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == q) == q {
		goto k
	}
d:
	Fn2003(m, 42, 40096)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 256
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ad + -1
	goto b
a:
	Z = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if B != 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn673(m, b+160, b+40, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == r) == r {
		goto q
	}
e:
	Fn2003(m, 42, 40128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
q:
	if e != 33 {
		goto r
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) != 7 {
		f = l
		d = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		f = l
		d = n
		goto f
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn661(m, b+208, b+136, b+120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	f = ai
	d = al
f:
	s = base.I32_wrap_i64(d)
	if s != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn791(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[73])) = u
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	if v <= h {
		w = h
		goto t
	}
	i = h
u:
	if i != 0 {
		goto v
	}
	c = 8
w:
	if c < v {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[75]))
	x = Fn471(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[75])) = x
	if x != 0 {
		goto x
	}
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = f
	if s&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn576(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[75]))
	z = X + y*164 + -164
	A = b + 156
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
x:
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	y = W
	goto h
v:
	c = i << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = int32(aA)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 156
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == E {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn23(m, j, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = k
	p = D
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = F
	goto A
}
func Fn808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, r, f, K, h, s, c, t, u, v, L, N, w, x, y int64
	var O, P, z, Q, R, i, A, S int64
	var T, b, j, B, k, e, U, V, W, C, X, Y, Z, D, aa, l int32
	var ab, n, ac, ad, ae, g, o, af, ag int32
	var ah, ai, E, F, G, H, I, J, p float64
	d = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	j = base.I32_trunc_sat_f64_u(ah)
	B = 2
	Fn2079(m, j, B, b+96)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + j
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) < uint32(B) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) < 2 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+W)+8))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	if f&4398046511104 == 0 {
		goto g
	}
	C = b + 128
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = ai
	h = K
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	if base.I32_wrap_i64(h) != 6 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn1312(m, b+128, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+128))
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
	l = base.I32_wrap_i64(w)
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F) == 0) != 0 {
		goto d
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn672(m, b+176, b+48, b+32, 931225541)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(z+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+176))
	H = float64(0)
	o = base.F64_gt(G, H) | base.F64_lt(G, H)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(o)
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn2079(m, j, 2, b)
	a = m.M
	m.G0 = b + 208
	return
d:
	Fn2003(m, 42, 4344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2003(m, 42, 4272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto h
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(k+Z)))
	if c == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		D = b + 128
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
k:
	if base.B2i32(z == 0) != 0 {
		o = 0
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	n = b + 16
	i = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if i != 1 {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(n)))
	J = float64(0)
	g = base.F64_gt(I, J) | base.F64_lt(I, J)
e:
	o = g
	goto f
l:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if i&-129 == 67 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[0]))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(ae != ac)
		goto e
	}
	if i == 4 {
		g = base.F64_ne(p, float64(0))
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto e
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn580(m, b+320, b+240, b+224)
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
	if l != 67928 {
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
	Fn887(m, l0, b+64, b+48)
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
	Fn696(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn580(m, b+288, b+144, b+128)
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
	Fn1301(m, l0, b+112, b+96, b+80)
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
	Fn1301(m, l0, b+32, b+16, b)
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
	Fn576(m, b+320, b+208)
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
	Fn576(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn2005(m, af, 67)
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
	Fn776(m, b+64, b+32)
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn2005(m, at, 67)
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
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2003(m, 42, 5344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2003(m, 42, 5344)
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
	Fn576(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[56]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[9]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn2005(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn750(m, b+64, b+16)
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[56]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[6]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[9]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn2005(m, av, 67)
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
	br = Fn1992(m, D)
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
	bs = Fn1992(m, d)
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
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, l, n, c, o, e, p, q, r, s, t, u, v, w, g, x int64
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, h, i int64
	var N, O, P, Q, j int64
	var R, a, S, T, k, U, V, W, X int32
	var Y, Z, f float64
	d = 0
	R = m.G0
	a = R - 304
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	S = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if S != 5 {
		goto c
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	Y = *(*float64)(unsafe.Add(b, uint32(l2)))
	c = *(*int64)(unsafe.Add(b, uint32(T+base.I32_trunc_sat_f64_u(Y))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
e:
	p = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	Fn576(m, a+288, a+176)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn897(m, a+208, a+160, a+144)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4664515353118769152
	if g&4294967167 == 67 {
		goto g
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	Fn576(m, a+272, a+128)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	A = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	Fn897(m, a+224, a+112, a+96)
	b = m.M
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
c:
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn663(m, a+224, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn2105(m, a+208, a+64, a+48)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn725(m, a+288, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 304
	return
d:
	if c&4398046511104 == 0 {
		goto i
	}
	k = a + 288
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	o = *(*int64)(unsafe.Add(b, uint32(a)+296))
	Z = *(*float64)(unsafe.Add(b, uint32(a)+288))
	e = o
	f = Z
j:
	if base.I32_wrap_i64(e) != 0 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 0
	goto h
i:
	e = int64(uint64(c)>>43) & 255
	f = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto j
b:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	if e&4294967167 == 67 {
		goto f
	}
	goto e
a:
	return
}
func Fn936(m *base.Module, l0 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	A = b + 1
	*(*int32)(unsafe.Add(a, _consts[78])) = A
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	if c <= A {
		goto d
	}
	B = 0
	q = *(*float64)(unsafe.Add(a, _consts[80]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, _consts[81]))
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
	*(*int32)(unsafe.Add(a, _consts[78])) = b + l + G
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
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	z = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = e + 32
	return
m:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = R
	S = 4673749051768832000
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	Fn903(m, y, e)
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
	*(*int32)(unsafe.Add(a, _consts[78])) = u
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
	*(*int32)(unsafe.Add(a, _consts[78])) = i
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
	*(*int32)(unsafe.Add(a, _consts[78])) = b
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
	*(*int32)(unsafe.Add(a, _consts[78])) = g + 1
	if j == -1 {
		goto D
	}
	if j < h {
		goto m
	}
D:
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = j
	*(*int32)(unsafe.Add(a, _consts[83])) = h
	z = float64(1)
	goto a
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+4)))
	y = ac
	goto B
n:
	return
}
func Fn940(m *base.Module, l0 int32, l1 int32) {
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
	h = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn580(m, a+304, a+176, a+160)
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
	i = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn580(m, a+240, a+128, a+112)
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
	d = 4674755104908247040
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn897(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn897(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn897(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn2003(m, 42, 32816)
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
	Fn576(m, a+240, a+144)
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
	Fn576(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, A, B, l, n, C, D, E, F, G, H, o, c, p int64
	var q, r, g, I, J, s, d, t, K, L, N, O int64
	var P, b, Q, R, u, v, S, T, h, e, U, V, W, w, X, Y int32
	var Z, aa, x, f int32
	var y, z, ab float64
	i = 0
	P = m.G0
	b = P - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 32 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn672(m, b+176, b+112, b+96, -1793307432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if n != 1 {
		goto f
	}
	if l != 1 {
		goto a
	}
	if base.F64_ne(z, y) != 0 {
		goto a
	}
	f = l2
e:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 192
	return
a:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn950(m, b+144, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = h + base.I32_trunc_sat_f64_u(ab)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) < 2 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(V) {
		goto h
	}
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1301(m, b+144, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	f = b + 176
	goto e
d:
	return
f:
	u = base.I32_wrap_i64(l)
	v = base.I32_wrap_i64(n)
	if v&-129 != 67 {
		goto k
	}
	if u&-129 == 67 {
		goto l
	}
k:
	if v != u {
		goto a
	}
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(y) {
		goto a
	}
	f = l2
	goto e
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	S = Fn2095(m, b+80, b+64)
	a = m.M
	if S != 0 {
		f = l2
		goto e
	}
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+W)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		w = b + 144
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		x = b + 144
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
}
func Fn965(m *base.Module) int32 {
	a := m.M
	var D, b, g, E, h, i, j, e, d, F, G, H, c, f, k, l int32
	var n, I, J, K, L, N, O, P, Q, R, o int32
	var p, q, r, s, t, S, u, v, w, x, T, U, y, z, A, V int64
	var W, X, Y, Z, B, C, aa, ab, ac, ad int64
	D = m.G0
	b = D - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	if g != 0 {
		o = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[6]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if uint32(F) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = d + j
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = E + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	q = 4678860681326362624
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	Fn956(m, b+384, b+192, b+176, b+160, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4678861780837990400
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn956(m, b+384, b+144, b+128, b+112, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(a, _consts[85]))
	if K != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	y = 4678796909651951616
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn663(m, b+384, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4644477853214179328
	N = Fn965(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(N)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn725(m, b+320, b+80, b+64, b+48, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 4678796909651951616
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn956(m, b+384, b+32, b+16, b, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	o = R
b:
	m.G0 = b + 400
	return o
c:
	H = Fn2005(m, j, i)
	a = m.M
	c = H
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1009(m *base.Module) int32 {
	a := m.M
	var G, b, i, H, j, k, l, g, d, I, J, K, c, h, n, o int32
	var p, L, N, O, P, Q, q int32
	var r, s, t, u, v, e, R, w, x, y, z, f, S, T, A, B int64
	var C, D, U, V, E, F, W, X, Y, Z int64
	G = m.G0
	b = G - 400
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	if i != 0 {
		q = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	k = 7
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[6]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if uint32(I) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = d + l
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(d)>>4)))) = uint8(k)
	c = d
d:
	h = H + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474977169408
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(c)
	r = 4676623175163838464
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	s = 4679419782989086720
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	Fn959(m, b+320, b+208, b+192, b+176, b+160, 3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = 4675883203838345216
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = 4679420332744900608
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	Fn959(m, b+320, b+144, b+128, b+112, b+96, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = 4676653961489416192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	C = 4679420882500714496
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn956(m, b+320, b+80, b+64, b+48, 10)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	E = 4674668243489652736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn956(m, b+320, b+32, b+16, b, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	q = Q
b:
	m.G0 = b + 400
	return q
c:
	K = Fn2005(m, l, k)
	a = m.M
	c = K
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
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
	d = Fn965(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	af = Fn974(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(af)
	return
b:
	b = Fn989(m)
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
	case 8:
		goto m
	case 9:
		goto n
	case 23:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 35:
		goto r
	case 36:
		goto s
	case 37:
		goto t
	case 38:
		goto u
	case 39:
		goto v
	case 40:
		goto w
	case 42:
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
	case 76:
		goto D
	}
	ad = Fn976(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
B:
	ab = Fn1008(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	return
A:
	Z = Fn1007(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
z:
	X = Fn1006(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
y:
	V = Fn1005(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
x:
	T = Fn999(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
w:
	R = Fn980(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
v:
	P = Fn993(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
u:
	N = Fn982(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
t:
	K = Fn995(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
s:
	I = Fn954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
r:
	G = Fn957(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
q:
	E = Fn978(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
p:
	C = Fn1002(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
o:
	A = Fn1003(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
D:
	y = Fn1001(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn1009(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn964(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn971(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn987(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
j:
	o = Fn967(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
i:
	l = Fn985(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
C:
	j = Fn960(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn968(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
g:
	f = Fn991(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, az, aA, D, E, F, G, H, j, I, J, aB, aC, aD, aE, aF int64
	var K, L, N, O, P, k, Q, R, aG, aH, aI, aJ, aK, S, T, U int64
	var V, W, l, X, Y, aL, aM, aN, n, Z, aa, aO, aP, aQ, aR int64
	var aS, b, o, f, v, ab, ac, ad, w, p, aT, aU, aV, g, q, ae int32
	var aW, af, aX, x, ag, ah, aY, aZ, ai, a0, a1, aj, ak, al, y, r int32
	var a2, a3, a4, h, s, am, a5, an, a6, z, ao, ap, a7, a8, aq, a9 int32
	var ar, as, at, A, t, ba, bb, bc, i, u, au, bd, av, be, B, aw int32
	var ax, bf, bg, ay, bh, bi int32
	var bj, c, d, e, bk, bl float64
	C = 0
	aS = m.G0
	b = aS - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	bj = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(v)
	switch v + -67 {
	case 0:
		goto l
	case 1, 2, 3, 4:
		goto m
	case 5:
		goto n
	default:
	}
	if v == 195 {
		goto o
	}
m:
	Fn2003(m, 42, 33544)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bl
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1948(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.G0 = b + 336
	return
o:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	as = 72
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	A = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(ba) <= uint32(t) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = t + at
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(t)>>4)))) = uint8(as)
	i = t
q:
	u = o + i
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	au = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(au)))
	S = *(*int64)(unsafe.Add(a, uint32(au)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto c
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	U = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(U) {
		goto s
	}
	V = U
t:
	l = V
f:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = bg + i
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	if l == 0 {
		goto u
	}
	X = l
v:
	*(*int64)(unsafe.Add(a, uint32(ay+bf)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	Fn896(m, b+304, b+176, b+160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[6]))))
	y = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if uint32(a2) <= uint32(r) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = r + al
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(r)>>4)))) = uint8(ak)
	h = r
x:
	s = o + h
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	am = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(am)))
	K = *(*int64)(unsafe.Add(a, uint32(am)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto z
	}
	O = N
A:
	k = O
g:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = a8 + h
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if k == 0 {
		goto B
	}
	Q = k
C:
	*(*int64)(unsafe.Add(a, uint32(aq+a7)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn941(m, b+304, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	w = ab * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(aT) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = p + ad
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(p)>>4)))) = uint8(ac)
	g = p
E:
	q = o + g
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	ae = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(ae)))
	D = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto G
	}
	G = F
H:
	j = G
h:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = aZ + g
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	if j == 0 {
		goto I
	}
	I = j
J:
	*(*int64)(unsafe.Add(a, uint32(ai+aY)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn656(m, b+304, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	aV = Fn2005(m, ad, ac)
	a = m.M
	g = aV
	goto E
e:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
L:
	j = base.I64_extend_i32_u(ah) | -2212217395085312
	goto h
G:
	G = 9221120237041090560
	goto H
i:
	aW = 0
	af = Fn1983(m, aW, 4)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af + aX
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto M
	}
	ag = 2
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	ah = af
	goto L
M:
	ag = 1
	goto N
I:
	I = -2243003720663040
	goto J
a:
	return
w:
	a4 = Fn2005(m, al, ak)
	a = m.M
	h = a4
	goto x
d:
	k = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	k = base.I64_extend_i32_u(ap) | -2212217395085312
	goto g
z:
	O = 9221120237041090560
	goto A
j:
	a5 = 0
	an = Fn1983(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = an + a6
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto Q
	}
	ao = 2
R:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	ap = an
	goto P
Q:
	ao = 1
	goto R
B:
	Q = -2243003720663040
	goto C
p:
	bc = Fn2005(m, at, as)
	a = m.M
	i = bc
	goto q
c:
	l = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	l = base.I64_extend_i32_u(ax) | -2212217395085312
	goto f
s:
	V = 9221120237041090560
	goto t
k:
	bd = 0
	av = Fn1983(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	B = av + be
	W = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(e, float64(0))
	if uint64(W) < 4294967296 {
		goto U
	}
	aw = 2
V:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aw
	ax = av
	goto T
U:
	aw = 1
	goto V
u:
	X = -2243003720663040
	goto v
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, o, ad, ae, af, i, j, ag, p, ah, ai, aj, k, ak, q int32
	var B, al, am, an, C, D, E, r, l, ao, ap, aq, s, t, ar, as int32
	var at, n, au, u, F, av int32
	var G, aw, ax, v, H, I, ay, az, w, g, J, K, aA, aB, aC, aD int64
	var aE, aF, L, N, aG, aH, x, h, O, P, aI, aJ, aK, aL, aM, aN int64
	var c int64
	var Q, R, S, T, y, e, U, V, W, X, z, aO, aP, f, Y, Z float64
	var aa, ab, A, aQ, aR, d float64
	ac = m.G0
	b = ac - 240
	m.G0 = b
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(G+-1) {
		goto i
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = float64(0)
	j = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		goto j
	}
	e = base.F64_convert_i32_s(j)
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(H+-1) {
		goto k
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto g
	}
	c = 2
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 240
	return
i:
	if base.B2i32(G == 0) != 0 {
		j = 0
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	o = b + 160
	v = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if v != 1 {
		goto l
	}
	S = *(*float64)(unsafe.Add(a, uint32(o)))
	T = float64(0)
	i = base.F64_gt(S, T) | base.F64_lt(S, T)
c:
	j = i
	goto f
l:
	y = *(*float64)(unsafe.Add(a, uint32(o)))
	if v&-129 == 67 {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[0]))
		af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(y))))
		i = base.B2i32(af != ad)
		goto c
	}
	if v == 4 {
		i = base.F64_ne(y, float64(0))
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto c
j:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	D = 34
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(an)%32))+uint32(_consts[6]))))
	r = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(ao) <= uint32(l) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = l + E
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l)>>4)))) = uint8(D)
	s = l
n:
	*(*int64)(unsafe.Add(a, uint32(am+s))) = base.I64_extend_i32_u(j) | -2234207627640832
	f = base.F64_convert_i32_u(s)
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto h
	}
	c = 34
	d = f
	goto a
g:
	g = 2
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) == 62312 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	J = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn672(m, b+224, b+48, b+32, 132808088)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if q&-129 == 67 {
		c = g
		d = e
		goto a
	}
	if q < 6 {
		c = g
		d = e
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+224))
	B = 0
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aP) != B) == B {
		c = g
		d = e
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn682(m, b+192, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	c = g
	d = e
	goto a
k:
	I = 2
	if H == 0 {
		c = I
		d = e
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	p = b + 64
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if w != 1 {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(p)))
	X = float64(0)
	k = base.F64_gt(W, X) | base.F64_lt(W, X)
d:
	if k == 0 {
		c = I
		d = e
		goto a
	}
	goto g
p:
	z = *(*float64)(unsafe.Add(a, uint32(p)))
	if w&-129 == 67 {
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[0]))
		aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(z))))
		k = base.B2i32(aj != ah)
		goto d
	}
	if w == 4 {
		k = base.F64_ne(z, float64(0))
		goto d
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
b:
	return
m:
	aq = Fn2005(m, E, D)
	a = m.M
	s = aq
	goto n
h:
	h = 34
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aQ) == 62312 {
		c = h
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	O = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn672(m, b+224, b+128, b+112, 132808088)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if u&-129 == 67 {
		c = h
		d = f
		goto a
	}
	if u < 6 {
		c = h
		d = f
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aR) != F) == F {
		c = h
		d = f
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn682(m, b+192, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = h
	d = f
	goto a
o:
	N = 34
	if L == 0 {
		c = N
		d = f
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	t = b + 144
	x = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if x != 1 {
		goto q
	}
	aa = *(*float64)(unsafe.Add(a, uint32(t)))
	ab = float64(0)
	n = base.F64_gt(aa, ab) | base.F64_lt(aa, ab)
e:
	if n == 0 {
		c = N
		d = f
		goto a
	}
	goto h
q:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if x&-129 == 67 {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[0]))
		at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(A))))
		n = base.B2i32(at != ar)
		goto e
	}
	if x == 4 {
		n = base.F64_ne(A, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto e
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, P, Q, y, R, aJ, aK, aL, aM, aN, S, T, p, U, V int32
	var z, aO, e, W, X, aP, f, n, aQ, aR, aS, A, aT, Y, B, q int32
	var aU, aV, Z, aW, aX, aY, aZ, aa, ab, C, r, a0, a1, a2, ac, a3 int32
	var g, o, a4, a5, a6, D, a7, ad, E, s, a8, a9, ae, ba, bb, bc int32
	var bd, t, af, ag, ah, ai, aj int32
	var be, bf, bg, h, F, ak, al, i, bh, bi, j, G, am, an, k, l float64
	var ao, u, c, ap, v, H, d float64
	var bj, bk, bl, bm, bn, bo, aq, I, bp, bq, ar, as, J, at, K, au int64
	var av, w, aw, ax, ay, br, bs, bt, az, L, bu, bv, aA, aB, N, aC int64
	var O, aD, aE, x, aF, aG, aH, bw int64
	_, _, _, _, _, _ = aR, aW, aZ, a5, ba, bd
	aI = m.G0
	b = aI - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(be)
	y = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK != 1 {
		goto n
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = bf
o:
	F = float64(0)
	if base.F64_gt(h, F)|base.F64_lt(h, F) != 1 {
		i = F
		goto a
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	i = h
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM != 1 {
		goto q
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bh
r:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		k = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	k = j
b:
	l = base.F64_convert_i32_s(R)
	if base.F64_lt(i, float64(0)) == 0 {
		u = i
		goto d
	}
	ao = base.F64_add(i, l)
	if base.F64_lt(ao, float64(0)) == 0 {
		u = ao
		goto d
	}
	u = float64(0)
d:
	if base.F64_gt(u, l) != 0 {
		goto t
	}
	c = u
u:
	if base.F64_lt(k, float64(0)) == 0 {
		v = k
		goto e
	}
	ap = base.F64_add(k, l)
	if base.F64_lt(ap, float64(0)) == 0 {
		v = ap
		goto e
	}
	v = float64(0)
e:
	if base.F64_gt(v, l) != 0 {
		goto v
	}
	H = v
w:
	if base.F64_gt(c, H) != 0 {
		goto x
	}
	d = H
y:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
z:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(d)
A:
	if p != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aO {
		aj = Q
		goto h
	}
B:
	e = z - p
	W = e + 6
	if uint32(W) < 8193 {
		goto C
	}
	X = 195
	aP = m.G0
	f = aP - 32
	m.G0 = f
	n = W
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aQ != 0 {
		goto D
	}
	Fn2007(m)
	a = m.M
	goto i
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	Fn750(m, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		bg = *(*float64)(unsafe.Add(a, uint32(b)+32))
		h = bg
		goto o
	}
E:
	return
p:
	ak = float64(0)
	al = base.F64_trunc(h)
	if base.F64_eq(al, ak) != 0 {
		i = ak
		goto a
	}
	i = al
	goto a
q:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn750(m, b+32, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto E
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bi
	goto r
s:
	am = float64(0)
	an = base.F64_trunc(j)
	if base.F64_eq(an, am) != 0 {
		k = am
		goto b
	}
	k = an
	goto b
t:
	c = l
	goto u
v:
	H = l
	goto w
x:
	d = c
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	S = 2147483647
G:
	if base.F64_ne(c, c) != 0 {
		goto H
	}
	T = S
I:
	p = T
	goto z
F:
	S = -2147483648
	goto G
H:
	T = 0
	goto I
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	U = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	V = U
M:
	z = V
	goto A
J:
	U = -2147483648
	goto K
L:
	V = 0
	goto M
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	m.G0 = b + 48
	return
c:
	af = P + t
	if e == 0 {
		goto N
	}
	ag = 4
	base.MemoryCopy(m, af+ag, y+p+ag, e)
N:
	ah = 0
	if ah < e {
		goto O
	}
	ai = ah
P:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	aj = t
	goto h
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[56]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[6]))))
	C = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if uint32(a0) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = r + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(r)>>4)))) = uint8(a2)
	t = r
	goto c
R:
	t = Z
	goto c
S:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	br = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(br) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	aZ = Fn1977(m, aY, 33561946, f)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = f + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = q + Y
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(q)>>4)))) = uint8(X)
	Z = q
	goto j
D:
	aR = 0
	bn = *(*int64)(unsafe.Add(a, _consts[60]))
	bo = *(*int64)(unsafe.Add(a, _consts[61]))
	aq = bn + bo
	I = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bp = *(*int64)(unsafe.Add(a, _consts[63]))
	if bp < 51 {
		K = I
		goto U
	}
	bq = *(*int64)(unsafe.Add(a, _consts[64]))
	ar = bq << 1
	as = 134217728
	if ar < as {
		goto V
	}
	J = as
W:
	if I < J {
		goto X
	}
	at = I
Y:
	K = at
U:
	au = 134217728
	av = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(av) < uint64(au) {
		goto Z
	}
	w = 0
aa:
	aw = 1048576
	if uint64(aw) < uint64(w) {
		goto ab
	}
	ax = aw
ac:
	if uint64(w) < uint64(K) {
		goto ad
	}
	ay = K
ae:
	if aq < ay {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aq)
	a = m.M
af:
	if uint32(n) < 8193 {
		goto ag
	}
	aS = Fn2027(m, n, X)
	a = m.M
	Z = aS
	goto j
V:
	J = ar
	goto W
X:
	at = J
	goto Y
Z:
	w = int64(uint64(au-av) >> 2)
	goto aa
ab:
	ax = w
	goto ac
ad:
	ay = ax
	goto ae
ag:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[56]))))
	aT = Fn2025(m, A)
	a = m.M
	if aT == 0 {
		goto S
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[6]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(aU) <= uint32(q) {
		n = Y
		goto i
	}
	goto T
Q:
	ac = 195
	a3 = m.G0
	g = a3 - 32
	m.G0 = g
	o = ab
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a4 != 0 {
		goto ah
	}
	Fn2007(m)
	a = m.M
	goto k
ai:
	t = ae
	goto c
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	bw = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bw) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[59]))
	bd = Fn1977(m, bc, 33561946, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = s + ad
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(s)>>4)))) = uint8(ac)
	ae = s
	goto l
ah:
	a5 = 0
	bs = *(*int64)(unsafe.Add(a, _consts[60]))
	bt = *(*int64)(unsafe.Add(a, _consts[61]))
	az = bs + bt
	L = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bu = *(*int64)(unsafe.Add(a, _consts[63]))
	if bu < 51 {
		O = L
		goto al
	}
	bv = *(*int64)(unsafe.Add(a, _consts[64]))
	aA = bv << 1
	aB = 134217728
	if aA < aB {
		goto am
	}
	N = aB
an:
	if L < N {
		goto ao
	}
	aC = L
ap:
	O = aC
al:
	aD = 134217728
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aE) < uint64(aD) {
		goto aq
	}
	x = 0
ar:
	aF = 1048576
	if uint64(aF) < uint64(x) {
		goto as
	}
	aG = aF
at:
	if uint64(x) < uint64(O) {
		goto au
	}
	aH = O
av:
	if az < aH {
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, az)
	a = m.M
aw:
	if uint32(o) < 8193 {
		goto ax
	}
	a6 = Fn2027(m, o, ac)
	a = m.M
	ae = a6
	goto l
am:
	N = aA
	goto an
ao:
	aC = N
	goto ap
aq:
	x = int64(uint64(aD-aE) >> 2)
	goto ar
as:
	aG = x
	goto at
au:
	aH = aG
	goto av
ax:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[56]))))
	a7 = Fn2025(m, D)
	a = m.M
	if a7 == 0 {
		goto aj
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if uint32(a8) <= uint32(s) {
		o = ad
		goto k
	}
	goto ak
O:
	ai = e
	goto P
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, Q, R, y, S, aN, aO, aP, aQ, aR, T, U, V, W, X int32
	var p, Y, Z, z, aS, f, aa, ab, aT, g, k, aU, aV, aW, A, aX int32
	var ac, B, q, aY, aZ, ad, a0, a1, a2, a3, ae, af, C, r, a4, a5 int32
	var a6, ag, a7, h, l, a8, a9, ba, D, bb, ah, E, s, bc, bd, ai int32
	var be, bf, bg, bh, t, aj, ak, al, am, an int32
	var bi, bj, bk, i, F, ao, ap, n, bl, bm, j, G, aq, ar, o, u float64
	var as, H, v, at, I, c, d, e float64
	var bn, bo, bp, bq, br, bs, au, J, bt, bu, av, aw, K, ax, L, ay int64
	var az, w, aA, aB, aC, bv, bw, bx, aD, N, by, bz, aE, aF, O, aG int64
	var P, aH, aI, x, aJ, aK, aL, bA int64
	_, _, _, _, _, _ = aV, a0, a3, a9, be, bh
	aM = m.G0
	b = aM - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(bi)
	y = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(S)
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto m
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = bj
n:
	F = float64(0)
	if base.F64_gt(i, F)|base.F64_lt(i, F) != 1 {
		n = F
		goto a
	}
	if base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	n = i
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ != 1 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bl
q:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		o = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	o = j
b:
	u = base.F64_convert_i32_s(S)
	as = float64(0)
	if base.F64_lt(n, as) != 0 {
		goto s
	}
	H = n
t:
	if base.F64_gt(H, u) != 0 {
		goto u
	}
	v = H
v:
	at = float64(0)
	if base.F64_lt(o, at) != 0 {
		goto w
	}
	I = o
x:
	if base.F64_gt(I, u) != 0 {
		goto y
	}
	c = I
z:
	if base.F64_gt(v, c) != 0 {
		goto A
	}
	d = c
	e = v
B:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
C:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	z = base.I32_trunc_sat_f64_s(d)
D:
	if p != 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aS {
		an = R
		goto f
	}
E:
	f = z - p
	aa = f + 6
	if uint32(aa) < 8193 {
		goto F
	}
	ab = 195
	aT = m.G0
	g = aT - 32
	m.G0 = g
	k = aa
g:
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	if aU != 0 {
		goto G
	}
	Fn2007(m)
	a = m.M
	goto g
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn750(m, b+32, b+16)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		bk = *(*float64)(unsafe.Add(a, uint32(b)+32))
		i = bk
		goto n
	}
H:
	return
o:
	ao = float64(0)
	ap = base.F64_trunc(i)
	if base.F64_eq(ap, ao) != 0 {
		n = ao
		goto a
	}
	n = ap
	goto a
p:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn750(m, b+32, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto H
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bm
	goto q
r:
	aq = float64(0)
	ar = base.F64_trunc(j)
	if base.F64_eq(ar, aq) != 0 {
		o = aq
		goto b
	}
	o = ar
	goto b
A:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	V = base.I32_trunc_sat_f64_s(c)
I:
	d = v
	e = base.F64_convert_i32_s(V)
	goto B
s:
	H = as
	goto t
u:
	v = u
	goto v
w:
	I = at
	goto x
y:
	c = u
	goto z
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto J
	}
	T = 2147483647
K:
	if base.F64_ne(c, c) != 0 {
		goto L
	}
	U = T
M:
	V = U
	goto I
J:
	T = -2147483648
	goto K
L:
	U = 0
	goto M
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	W = 2147483647
O:
	if base.F64_ne(e, e) != 0 {
		goto P
	}
	X = W
Q:
	p = X
	goto C
N:
	W = -2147483648
	goto O
P:
	X = 0
	goto Q
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto R
	}
	Y = 2147483647
S:
	if base.F64_ne(d, d) != 0 {
		goto T
	}
	Z = Y
U:
	z = Z
	goto D
R:
	Y = -2147483648
	goto S
T:
	Z = 0
	goto U
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(an)
	m.G0 = b + 48
	return
c:
	aj = Q + t
	if f == 0 {
		goto V
	}
	ak = 4
	base.MemoryCopy(m, aj+ak, y+p+ak, f)
V:
	al = 0
	if al < f {
		goto W
	}
	am = al
X:
	*(*int32)(unsafe.Add(a, uint32(aj))) = am
	an = t
	goto f
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[56]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[6]))))
	C = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if uint32(a4) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = r + af
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	t = r
	goto c
Z:
	t = ad
	goto c
aa:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bv = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bv) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	a3 = Fn1977(m, a2, 33561946, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = q + ac
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(q)>>4)))) = uint8(ab)
	ad = q
	goto i
G:
	aV = 0
	br = *(*int64)(unsafe.Add(a, _consts[60]))
	bs = *(*int64)(unsafe.Add(a, _consts[61]))
	au = br + bs
	J = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bt = *(*int64)(unsafe.Add(a, _consts[63]))
	if bt < 51 {
		L = J
		goto ac
	}
	bu = *(*int64)(unsafe.Add(a, _consts[64]))
	av = bu << 1
	aw = 134217728
	if av < aw {
		goto ad
	}
	K = aw
ae:
	if J < K {
		goto af
	}
	ax = J
ag:
	L = ax
ac:
	ay = 134217728
	az = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(az) < uint64(ay) {
		goto ah
	}
	w = 0
ai:
	aA = 1048576
	if uint64(aA) < uint64(w) {
		goto aj
	}
	aB = aA
ak:
	if uint64(w) < uint64(L) {
		goto al
	}
	aC = L
am:
	if au < aC {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, au)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	aW = Fn2027(m, k, ab)
	a = m.M
	ad = aW
	goto i
ad:
	K = av
	goto ae
af:
	ax = K
	goto ag
ah:
	w = int64(uint64(ay-az) >> 2)
	goto ai
aj:
	aB = w
	goto ak
al:
	aC = aB
	goto am
ao:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	aX = Fn2025(m, A)
	a = m.M
	if aX == 0 {
		goto aa
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[6]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(aY) <= uint32(q) {
		k = ac
		goto g
	}
	goto ab
Y:
	ag = 195
	a7 = m.G0
	h = a7 - 32
	m.G0 = h
	l = af
j:
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a8 != 0 {
		goto ap
	}
	Fn2007(m)
	a = m.M
	goto j
aq:
	t = ai
	goto c
ar:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bA = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = Fn1977(m, bg, 33561946, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = s + ah
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(s)>>4)))) = uint8(ag)
	ai = s
	goto k
ap:
	a9 = 0
	bw = *(*int64)(unsafe.Add(a, _consts[60]))
	bx = *(*int64)(unsafe.Add(a, _consts[61]))
	aD = bw + bx
	N = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	by = *(*int64)(unsafe.Add(a, _consts[63]))
	if by < 51 {
		P = N
		goto at
	}
	bz = *(*int64)(unsafe.Add(a, _consts[64]))
	aE = bz << 1
	aF = 134217728
	if aE < aF {
		goto au
	}
	O = aF
av:
	if N < O {
		goto aw
	}
	aG = N
ax:
	P = aG
at:
	aH = 134217728
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aI) < uint64(aH) {
		goto ay
	}
	x = 0
az:
	aJ = 1048576
	if uint64(aJ) < uint64(x) {
		goto aA
	}
	aK = aJ
aB:
	if uint64(x) < uint64(P) {
		goto aC
	}
	aL = P
aD:
	if aD < aL {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aD)
	a = m.M
aE:
	if uint32(l) < 8193 {
		goto aF
	}
	ba = Fn2027(m, l, ag)
	a = m.M
	ai = ba
	goto k
au:
	O = aE
	goto av
aw:
	aG = O
	goto ax
ay:
	x = int64(uint64(aH-aI) >> 2)
	goto az
aA:
	aK = x
	goto aB
aC:
	aL = aK
	goto aD
aF:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[56]))))
	bb = Fn2025(m, D)
	a = m.M
	if bb == 0 {
		goto ar
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if uint32(bc) <= uint32(s) {
		l = ah
		goto j
	}
	goto as
W:
	am = f
	goto X
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aF, b, g, d, h, x, R, aG, j, aH, S, k, T, l, n int32
	var U, aI, V, W, y, o, aJ, aK, aL, aM, f, X, Y, p, Z, aa int32
	var c, aN, ab, aO, ac, ad, z, A, q, ae, r, af, ag, ah, ai, e int32
	var s, B, C, D, aj, ak, aP, aQ, E, al, F, am, t, aR, an, ao int32
	var ap, aS, aq, u, aT, ar, as, aU, aV, aW, at, aX, G, aY, aZ, a0 int32
	var H, a1, a2, au, a3, a4, a5, v, I, J, K, av, aw, a6, a7, L int32
	var a8, ax, ay, a9, az, aA, ba, bb, bc, aB, bd, be, N, bf, bg, bh int32
	var O, bi, bj, aC, bk, bl, bm int32
	var bn, w, P float64
	var aD, bo, bp, bq, aE, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Q int64
	i = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bn)
	h = g + d
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(x)
	R = g + x
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = (j - aH) << 1
	if i < S {
		goto i
	}
	k = i
j:
	T = 4
	if T < k {
		goto k
	}
	l = T
l:
	if 16777217 <= k {
		goto m
	}
	n = l << 3
	U = n + 16
	if uint32(U) < 8193 {
		goto n
	}
	aI = Fn2005(m, U, 72)
	a = m.M
	f = aI
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Y + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	Z = f + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	if n == X {
		goto o
	}
	base.MemoryFill(m, Y+Z, int32(0), n)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	w = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	aa = 0
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == aa {
		ab = aa
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+c)+4))
	ab = aN
p:
	if j < 1 {
		e = i
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+f)+4))
	ac = g + ab
	ad = j
	z = ac
	A = g + aG
	q = 0
r:
	aD = *(*int64)(unsafe.Add(a, uint32(A)))
	if aD == -1 {
		r = q
		goto s
	}
	ae = q << 3
	*(*int64)(unsafe.Add(a, uint32(g+aO+ae))) = aD
	if c == 0 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(ac+ae))) = bo
t:
	r = q + 1
s:
	af = 8
	ag = ad + -1
	if ag != 0 {
		ad = ag
		z = z + af
		A = A + af
		q = r
		goto r
	}
	ah = 0
	if ah < r {
		goto u
	}
	ai = ah
v:
	e = ai
q:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	B = s + f
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(e) {
		E = s
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(e) {
		E = s
		goto d
	}
	if uint32(C) < uint32(D) {
		goto w
	}
	aj = D
x:
	ak = (aj - e) << 3
	if ak == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, s+aP+e<<3, int32(0), ak)
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(E+f))) = e
	al = -1
	F = j + al
	P = base.F64_convert_i32_s(F)
	if al < F {
		t = F
		goto z
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto A
	}
	am = 0
B:
	t = am
z:
	if 2147483646 < uint32(t) {
		goto e
	}
	if base.F64_ne(P, base.F64_convert_i32_u(t)) != 0 {
		goto e
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn2079(m, x, t, b)
	a = m.M
C:
	if -1 < f {
		ap = f
		goto D
	}
	if base.F64_lt(w, float64(0)) != 0 {
		goto E
	}
	an = 2147483647
F:
	if base.F64_ne(w, w) != 0 {
		goto G
	}
	ao = an
H:
	ap = ao
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if d == 0 {
		goto a
	}
	aS = 0
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aq == aS {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(bw)
	if uint32(d) < uint32(aq) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	ar = int32(uint32(d) >> 5)
	as = aT + ar&134217472 + ar&224
	bx = *(*int64)(unsafe.Add(a, uint32(as)))
	by = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(by^-1) == 0 {
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(d)>>9)))) = uint8(aV)
J:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(d)>>4)))))
	if at == u&255 {
		goto a
	}
	if at == 246 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	G = int32(uint32(d) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+G))))
	switch aY + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
a:
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	I = v + c
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(J) <= uint32(e) {
		L = v
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(K) <= uint32(e) {
		L = v
		goto f
	}
	if uint32(J) < uint32(K) {
		goto M
	}
	av = K
N:
	aw = (av - e) << 3
	if aw == 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	base.MemoryFill(m, v+a6+e<<3, int32(0), aw)
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a7
f:
	*(*int32)(unsafe.Add(a, uint32(L+c))) = e
	a8 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	if ax == a8 {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	az = int32(uint32(c) >> 5)
	aA = a9 + az&134217472 + az&224
	bz = *(*int64)(unsafe.Add(a, uint32(aA)))
	bA = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bA^-1) == 0 {
		goto Q
	}
P:
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	bd = 72
	be = *(*int32)(unsafe.Add(a, _consts[71]))
	N = int32(uint32(c) >> 13)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+N))))
	switch bf + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	m.G0 = b + 128
	return
i:
	k = S
	goto j
k:
	l = k
	goto l
m:
	Fn2072(m, base.I64_extend_i32_u(l))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+23)>>3))+uint32(_consts[56]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[6]))))
	y = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if !(uint32(aJ) <= uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = o + W
		aK = *(*int32)(unsafe.Add(a, _consts[9]))
		aL = 72
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(o)>>4)))) = uint8(aL)
		f = o
		goto c
	}
	aM = Fn2005(m, W, 72)
	a = m.M
	f = aM
	goto c
u:
	ai = r
	goto v
w:
	aj = C
	goto x
A:
	am = -1
	goto B
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = P
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn660(m, b+80, b+48, b+32, b+16)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto C
	}
	return
E:
	an = -2147483648
	goto F
G:
	ao = 0
	goto H
g:
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(d)>>4)))) = uint8(u)
	goto a
L:
	if d&8191 != 0 {
		goto a
	}
	goto g
K:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[72]))
	H = a0 + G*12
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if a1&8 == aZ {
		au = G
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = a2
T:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	a4 = base.I32_rem_u_s(d-au<<13, a3)
	if a4 == 0 {
		goto g
	}
	goto a
M:
	av = J
	goto N
h:
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(c)>>4)))) = uint8(bd)
	goto b
S:
	if c&8191 != 0 {
		goto b
	}
	goto h
R:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[72]))
	O = bh + N*12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bi&8 == bg {
		aC = N
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = bj
U:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bl = base.I32_rem_u_s(c-aC<<13, bk)
	if bl == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[56]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[6]))))
	af = bo * 12
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	if uint32(cu) <= uint32(D) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))) = D + bp
	cv = *(*int32)(unsafe.Add(a, _consts[9]))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b5 != 0 {
		goto N
	}
	Fn2007(m)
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
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	if bU != 0 {
		goto O
	}
	Fn2007(m)
	a = m.M
	goto i
P:
	r = a7
	goto a
Q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bA = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	b2 = *(*int32)(unsafe.Add(a, _consts[59]))
	b3 = Fn1977(m, b2, 33561946, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))) = y + a6
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(y)>>4)))) = uint8(a5)
	a7 = y
	goto j
O:
	bV = 0
	bw = *(*int64)(unsafe.Add(a, _consts[60]))
	bx = *(*int64)(unsafe.Add(a, _consts[61]))
	aj = bw + bx
	F = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	by = *(*int64)(unsafe.Add(a, _consts[63]))
	if by < 51 {
		H = F
		goto S
	}
	bz = *(*int64)(unsafe.Add(a, _consts[64]))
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
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aj)
	a = m.M
ad:
	if uint32(n) < 8193 {
		goto ae
	}
	bW = Fn2027(m, n, a5)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[56]))))
	bX = Fn2025(m, W)
	a = m.M
	if bX == 0 {
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[6]))))
	X = W * 12
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	if uint32(bY) <= uint32(y) {
		n = a6
		goto i
	}
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[56]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[6]))))
	aa = bc * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	if uint32(cf) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))) = A + bd
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(A)>>4)))) = uint8(ch)
	k = A
	goto b
ao:
	k = bb
	goto b
ap:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bF = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bF) >> 20)
	cd = *(*int32)(unsafe.Add(a, _consts[59]))
	ce = Fn1977(m, cd, 33561946, i)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = z + ba
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(z)>>4)))) = uint8(a9)
	bb = z
	goto k
N:
	b6 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[60]))
	bC = *(*int64)(unsafe.Add(a, _consts[61]))
	as = bB + bC
	I = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bD = *(*int64)(unsafe.Add(a, _consts[63]))
	if bD < 51 {
		K = I
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, _consts[64]))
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
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, as)
	a = m.M
aC:
	if uint32(o) < 8193 {
		goto aD
	}
	b7 = Fn2027(m, o, a9)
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[56]))))
	b8 = Fn2025(m, Y)
	a = m.M
	if b8 == 0 {
		goto ap
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[6]))))
	Z = Y * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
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
	cj = *(*int32)(unsafe.Add(a, _consts[11]))
	if cj != 0 {
		goto aE
	}
	Fn2007(m)
	a = m.M
	goto l
aF:
	k = bg
	goto b
aG:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	bK = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bK) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[59]))
	cs = Fn1977(m, cr, 33561946, j)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = B + bf
	co = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(B)>>4)))) = uint8(be)
	bg = B
	goto m
aE:
	ck = 0
	bG = *(*int64)(unsafe.Add(a, _consts[60]))
	bH = *(*int64)(unsafe.Add(a, _consts[61]))
	aB = bG + bH
	L = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bI = *(*int64)(unsafe.Add(a, _consts[63]))
	if bI < 51 {
		O = L
		goto aI
	}
	bJ = *(*int64)(unsafe.Add(a, _consts[64]))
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
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aB)
	a = m.M
aT:
	if uint32(p) < 8193 {
		goto aU
	}
	cl = Fn2027(m, p, be)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[56]))))
	cm = Fn2025(m, ab)
	a = m.M
	if cm == 0 {
		goto aG
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	ac = ab * 12
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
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
	cy = *(*int32)(unsafe.Add(a, _consts[11]))
	if cy != 0 {
		goto aV
	}
	Fn2007(m)
	a = m.M
	goto n
aW:
	r = bs
	goto a
aX:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	bP = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bP) >> 20)
	cG = *(*int32)(unsafe.Add(a, _consts[59]))
	cH = Fn1977(m, cG, 33561946, l)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7]))) = E + br
	cD = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(E)>>4)))) = uint8(bq)
	bs = E
	goto o
aV:
	cz = 0
	bL = *(*int64)(unsafe.Add(a, _consts[60]))
	bM = *(*int64)(unsafe.Add(a, _consts[61]))
	aK = bL + bM
	P = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bN = *(*int64)(unsafe.Add(a, _consts[63]))
	if bN < 51 {
		R = P
		goto aZ
	}
	bO = *(*int64)(unsafe.Add(a, _consts[64]))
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
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, aK)
	a = m.M
ba:
	if uint32(q) < 8193 {
		goto bb
	}
	cA = Fn2027(m, q, bq)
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[56]))))
	cB = Fn2025(m, ag)
	a = m.M
	if cB == 0 {
		goto aX
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	ah = ag * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	if uint32(cC) <= uint32(E) {
		q = br
		goto n
	}
	goto aY
I:
	bv = b
	goto J
}
func Fn1233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, aR, aS, V, w, aT, aU, W, X, x, Y, y, Z, aa, l, ab int64
	var ac, ad, aV, aW, aX, ae, z, aY, aZ, af, ag, A, ah, B, ai, aj int64
	var n, ak, al, am, a0, e, an, ao, a1, a2, a3, a4, a5, ap, aq int64
	var a6, b, f, o, c, ar, as, at, a7, g, j, a8, a9, ba, C, bb int32
	var au, D, p, bc, bd, av, be, bf, bg, bh, aw, ax, E, q, bi, bj int32
	var bk, ay, bl, h, k, bm, bn, bo, F, bp, az, G, r, bq, br, aA int32
	var bs, bt, bu, bv, d, H, aB, aC, s, I, J, bw, bx, by, aD, bz int32
	var aE, K, aF, aG, aH, L, N, aI, t, u, v, bA, aJ, bB, aK, bC int32
	var bD, O, P, aL, Q, R, aM, bE, aN int32
	var bF, aO, i, aP, S, aQ, T float64
	_, _, _, _, _, _ = a9, be, bh, bn, bs, bv
	U = 0
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = f + base.I32_trunc_sat_f64_u(bF)
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = c << 1
	as = ar + 6
	if uint32(as) < 8193 {
		goto i
	}
	at = 67
	a7 = m.G0
	g = a7 - 32
	m.G0 = g
	j = as
e:
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a8 != 0 {
		goto j
	}
	Fn2007(m)
	a = m.M
	goto e
a:
	H = 0
	aB = f + d
	if H < c {
		goto k
	}
	aC = H
l:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if c < 1 {
		goto b
	}
	s = H
	I = aB + 4
	aO = float64(1)
	J = f
m:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bw) <= uint32(s) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bx) <= uint32(s) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(J+by)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	if base.I32_wrap_i64(ao) != 1 {
		goto o
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
p:
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
r:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(K)
	if K&65280 != 0 {
		goto s
	}
	T = aO
t:
	aF = s + 1
	if c != aF {
		s = aF
		I = I + 2
		aO = T
		J = J + 8
		goto m
	}
	aG = base.F64_eq(T, float64(0))
	if aG == 0 {
		goto u
	}
	if aG != 0 {
		goto v
	}
	ap = 195
w:
	aq = ap
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+13)>>3))+uint32(_consts[56]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[6]))))
	E = aw * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if uint32(bi) <= uint32(q) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = q + ax
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = 67
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(q)>>4)))) = uint8(bk)
	d = q
	goto a
z:
	d = av
	goto a
A:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	aV = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(aV) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = Fn1977(m, bg, 33561946, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = g + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7]))) = p + au
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(p)>>4)))) = uint8(at)
	av = p
	goto f
j:
	a9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[60]))
	aS = *(*int64)(unsafe.Add(a, _consts[61]))
	V = aR + aS
	w = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aT = *(*int64)(unsafe.Add(a, _consts[63]))
	if aT < 51 {
		y = w
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, _consts[64]))
	W = aU << 1
	X = 134217728
	if W < X {
		goto D
	}
	x = X
E:
	if w < x {
		goto F
	}
	Y = w
G:
	y = Y
C:
	Z = 134217728
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aa) < uint64(Z) {
		goto H
	}
	l = 0
I:
	ab = 1048576
	if uint64(ab) < uint64(l) {
		goto J
	}
	ac = ab
K:
	if uint64(l) < uint64(y) {
		goto L
	}
	ad = y
M:
	if V < ad {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, V)
	a = m.M
N:
	if uint32(j) < 8193 {
		goto O
	}
	ba = Fn2027(m, j, at)
	a = m.M
	av = ba
	goto f
D:
	x = W
	goto E
F:
	Y = x
	goto G
H:
	l = int64(uint64(Z-aa) >> 2)
	goto I
J:
	ac = l
	goto K
L:
	ad = ac
	goto M
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	bb = Fn2025(m, C)
	a = m.M
	if bb == 0 {
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[6]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	if uint32(bc) <= uint32(p) {
		j = au
		goto e
	}
	goto B
y:
	ay = 67
	bl = m.G0
	h = bl - 32
	m.G0 = h
	k = ax
g:
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	if bm != 0 {
		goto P
	}
	Fn2007(m)
	a = m.M
	goto g
Q:
	d = aA
	goto a
R:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	a0 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a0) >> 20)
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	bv = Fn1977(m, bu, 33561946, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = h + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))) = r + az
	br = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(r)>>4)))) = uint8(ay)
	aA = r
	goto h
P:
	bn = 0
	aW = *(*int64)(unsafe.Add(a, _consts[60]))
	aX = *(*int64)(unsafe.Add(a, _consts[61]))
	ae = aW + aX
	z = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aY = *(*int64)(unsafe.Add(a, _consts[63]))
	if aY < 51 {
		B = z
		goto T
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[64]))
	af = aZ << 1
	ag = 134217728
	if af < ag {
		goto U
	}
	A = ag
V:
	if z < A {
		goto W
	}
	ah = z
X:
	B = ah
T:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aj) < uint64(ai) {
		goto Y
	}
	n = 0
Z:
	ak = 1048576
	if uint64(ak) < uint64(n) {
		goto aa
	}
	al = ak
ab:
	if uint64(n) < uint64(B) {
		goto ac
	}
	am = B
ad:
	if ae < am {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, ae)
	a = m.M
ae:
	if uint32(k) < 8193 {
		goto af
	}
	bo = Fn2027(m, k, ay)
	a = m.M
	aA = bo
	goto h
U:
	A = af
	goto V
W:
	ah = A
	goto X
Y:
	n = int64(uint64(ai-aj) >> 2)
	goto Z
aa:
	al = n
	goto ab
ac:
	am = al
	goto ad
af:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	bp = Fn2025(m, F)
	a = m.M
	if bp == 0 {
		goto R
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[6]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	if uint32(bq) <= uint32(r) {
		k = az
		goto g
	}
	goto S
k:
	aC = c
	goto l
b:
	aq = 195
	goto x
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	goto d
n:
	if e&4398046511104 != 0 {
		aD = b + 16
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn750(m, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		goto p
	}
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aE = 0
		goto ag
	}
	aP = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aP)), i)
	if base.F64_lt(S, float64(0)) != 0 {
		goto ah
	}
	aQ = S
ai:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
ag:
	K = aE
	goto r
ah:
	aQ = base.F64_add(S, aP)
	goto ai
s:
	T = float64(0)
	goto t
u:
	aH = c & 3
	if uint32(c) < 4 {
		P = 0
		goto aj
	}
	L = f
	N = f
	aI = 0
ak:
	t = N + d
	u = 4
	v = L + d
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+u))))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(bA)
	aJ = 6
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(bB)
	aK = 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v+aK))))
	*(*uint8)(unsafe.Add(a, uint32(t+aJ))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(bD)
	O = aI + u
	if c&2147483644 != O {
		L = L + aK
		N = N + u
		aI = O
		goto ak
	}
	if aH == 0 {
		goto b
	}
	P = O
aj:
	aL = 4
	Q = d + P + f + aL
	R = d + P<<1 + f + aL
	aM = aH
al:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bE)
	aN = aM + -1
	if aN != 0 {
		Q = Q + 1
		R = R + 2
		aM = aN
		goto al
	}
	goto b
v:
	ap = 67
	goto w
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn475(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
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
	Fn840(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	y = Fn1977(m, x, 33561788, d)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2112(m, b+288, b+128, 112208, 1272240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1300(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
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
	Fn779(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 1432 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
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
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[90])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, f, g, t, u int32
	var v, d, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, c, T, U, V, W, X, Y int64
	var Z float64
	_ = x
	h = m.G0
	b = h - 2368
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto c
	}
	Fn475(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 20:
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn2112(m, b+256, b+128, 112336, 1273896)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q == 6 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1300(m, b+240, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
b:
	m.G0 = b + 2368
	return
a:
	return
i:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	w = *(*int32)(unsafe.Add(a, _consts[59]))
	x = Fn1977(m, w, 33561788, d)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn842(m, l0, b+224, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn599(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn649(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = base.I32_trunc_sat_f64_u(Z)
	g = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if 1432 <= uint32(g) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[90])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn475(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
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
	Fn889(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	y = Fn1977(m, x, 33561788, d)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2112(m, b+288, b+128, 112368, 1274040)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1300(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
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
	Fn846(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 1432 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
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
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[90])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn1338(m, l0, 524, b+128, 0, b+112, b+96, l4+3, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
r:
	Fn2003(m, 42, 0)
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	X = Fn1977(m, W, 33561788, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = S + base.I32_trunc_sat_f64_u(an)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1432 <= uint32(g) {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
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
	Fn1339(m, l0, x&39, g, b+32, w, b+16, b, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	Fn2003(m, 42, 0)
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
	o = Fn1983(m, L, 4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = Fn1983(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1338(m, l0, g, b+80, w, b+64, b+48, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1947(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = h + 1
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	if h < X {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	Y = 0
	C = *(*int32)(unsafe.Add(a, _consts[73]))
	r = *(*int32)(unsafe.Add(a, _consts[74]))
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
	*(*int32)(unsafe.Add(a, _consts[74])) = i
	D = i
l:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	E = Fn471(m, aa, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[75])) = E
	if E != 0 {
		goto g
	}
	Fn1129(m)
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
	Fn2006(m, 33561643)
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
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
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
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[91])) = al
	aL = *(*int64)(unsafe.Add(a, _consts[92]))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[92])) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aL
	aN = *(*int64)(unsafe.Add(a, _consts[93]))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[93])) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	am = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[94])) = am
	k = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == ak {
		goto c
	}
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if N == an {
		goto c
	}
	if uint32(k) < uint32(N) {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	O = int32(uint32(k) >> 5)
	P = ao + O&134217472 + O&224
	aP = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aQ^-1) == 0 {
		goto c
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aT = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn893(m, b+128, b+104, b+88)
	a = m.M
	goto b
x:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = d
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
	Fn816(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	goto b
a:
	ah = Fn2122(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	if J == ad {
		goto a
	}
	if uint32(j) < uint32(J) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	K = int32(uint32(j) >> 5)
	L = ae + K&134217472 + K&224
	aB = *(*int64)(unsafe.Add(a, uint32(L)))
	aC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(aC^-1) == 0 {
		goto a
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2117(m, b+24, c, b+8)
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
	Fn23(m, t, R)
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
func Fn2011(m *base.Module, l0 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C == B {
		o = B
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	g = int32(uint32(al) >> 6)
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 33742752
	q = 0 - g<<6
k:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto l
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = C + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = (p + -1) & p
	F = base.I32_wrap_i64(base.I64_ctz(p)) - q
	*(*int32)(unsafe.Add(a, _consts[98])) = F + 1
	return F
a:
	return o
j:
	if 16 < uint32(l0) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))))
	if I == 0 {
		goto c
	}
	J = I + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(l0<<5+J&255<<2)+uint32(_consts[100])))
	o = ao
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = H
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
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(K) < uint32(l0) {
		o = ap
		goto a
	}
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	d = int32(uint32(aq) >> 13)
	if uint32(d) < uint32(r) {
		goto m
	}
	N = d
n:
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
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
	as = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[102])))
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
	au = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[102])))
	if au == 0 {
		goto u
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[102])))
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
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[102])))
	aj = -2
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[102]))) = aw & base.I64_rotl(aj, base.I64_extend_i32_u(f))
	af = f + 1
	ag = int32(uint32(af)>>(uint(ac)%32)) & ad
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[102]))) = ax & base.I64_rotl(aj, base.I64_extend_i32_u(af))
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
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[102]))) = ay & base.I64_rotl(int64(-2), base.I64_extend_i32_u(A))
A:
	*(*int32)(unsafe.Add(a, _consts[97])) = K - l0
y:
	*(*int32)(unsafe.Add(a, _consts[101])) = n + l0
	return n
m:
	N = r
	goto n
o:
	e = N
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[102])))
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
func Fn2016(m *base.Module) {
	a := m.M
	var w, c, x, h, i, y, b, j, z, A, f, B, C, D, E, F int32
	var k, G, H, l, I, e, g, J, n, o, p, K, q, L, r, N int32
	var O, P, s, Q, t, u, R int32
	var d, S, v int64
	var T, U float64
	_, _, _ = B, K, Q
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(x) <= uint32(c+8) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = c + 8
d:
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if h < 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn2069(m, i, i+h*164)
	a = m.M
e:
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, _consts[104]))
	if uint64(d) < 18444492273895866368 {
		goto b
	}
	if d&4398046511104 == 0 {
		goto f
	}
	Fn1984(m, b, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S
g:
	j = base.I32_wrap_i64(v)
	if uint32(j) < 3 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn2015(m, T, j)
	a = m.M
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	if A == z {
		goto h
	}
	f = 0
i:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[106]))
	D = *(*int32)(unsafe.Add(a, _consts[107]))
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	F = *(*int32)(unsafe.Add(a, uint32(C+(D+-1)&(f+E)<<2)))
	Fn2044(m, F)
	a = m.M
	k = f + 1
	G = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(k) < uint32(G) {
		f = k
		goto i
	}
h:
	m.G0 = b + 16
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if l == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == 0 {
		n = e
		goto k
	}
	J = Fn2037(m, g)
	a = m.M
	if J == 0 {
		goto l
	}
	n = I + g
k:
	Fn2121(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if o != 0 {
		e = o
		goto j
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if p < 1 {
		goto m
	}
	K = 0
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = q
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	r = L + q<<3
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn2017(m, N, O)
	a = m.M
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	v = int64(uint64(d)>>43) & 255
	goto g
c:
	m.G0 = c + 16
	return
m:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	if s == P {
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (t + 1) & 15
	u = t << 4
	U = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	Fn2018(m, U, R)
	a = m.M
	goto a
	goto c
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, o, b, g, c, p, q, r, X, s, e, t, u, v, h, w int32
	var Y, x, y, z, A, B, C, D, E, Z, j, F, G, f, i, aa int32
	var ab, ac, ad, k, H, I, l, ae, af, J, n, ag, d, K, ah, ai int32
	var L, aj, ak, N, al, am, O, P, an, ao int32
	var Q, ap, R, S, aq, T, U, V, ar, as int64
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	b = o + l0*12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))))
	p = c << 3
	q = 1
	if uint32(q) < uint32(p) {
		goto d
	}
	r = q
e:
	X = *(*int32)(unsafe.Add(a, _consts[13]))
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	if y == 0 {
		goto b
	}
	z = y + -1
	if z != l0 {
		goto j
	}
	E = x + 33809552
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
	aa = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+f))) = uint8(i)
	ab = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(ab+l0+f+1))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(ac+l0+f+2))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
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
	af = *(*int32)(unsafe.Add(a, _consts[71]))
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	if 7 < uint32(n) {
		goto c
	}
	ag = n + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c<<5+n<<2)+uint32(_consts[100]))) = l0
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
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[117]))))
	if uint32(am) <= uint32(h) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O&4 != 0 {
		goto a
	}
	P = g << 2
	an = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116]))) = l0 + 1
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
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(ah)
	L = int32(uint32(d)>>3) & 536870904
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[102]))) = int64(1)<<(uint(base.I64_extend_i32_u(d))%64) | ar
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aj + 1
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(ak) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = d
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
func Fn2066(m *base.Module) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	if ag < 1 {
		goto h
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, _consts[119]))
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
	an = *(*int32)(unsafe.Add(a, _consts[120]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(O) < uint32(ap) {
		P = N
		goto r
	}
d:
	aq = Fn2041(m, q, L)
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
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(T) < uint32(ar) {
		U = S
		goto v
	}
f:
	as = Fn2041(m, r, R)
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
	aA = *(*int32)(unsafe.Add(a, _consts[118]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	l = ak + int32(uint32(c)>>5)&67108832
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if aB&p == 0 {
		d = f
		g = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[120]))
	if am == al {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aC&p == 0 {
		d = f
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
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
	X = *(*int32)(unsafe.Add(a, _consts[122]))
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	au = *(*int32)(unsafe.Add(a, _consts[124]))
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
	*(*int32)(unsafe.Add(a, _consts[124])) = z
	av = 0
	A = Fn471(m, X, z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[122])) = A
	if A == av {
		goto x
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, _consts[123]))
	az = *(*int32)(unsafe.Add(a, _consts[119]))
	Y = ax
	Z = az
	aa = A
	B = ay
C:
	*(*int32)(unsafe.Add(a, _consts[123])) = B + 1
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
func Fn2101(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bV, b, bW, y, T, bX, z, U, ay, az, aA, bY, aB, A, aC, V int32
	var bZ, aD, B, aE, C, W, aF, aG, aH, D, aI, aJ, aK, aL, X, E int32
	var F, aM, aN, Y, aO, aP, G, b0, Z, b1, aa, p, aQ, aR, b2, j int32
	var q, b3, b4, b5, ab, b6, aS, ac, H, b7, b8, aT, b9, ca, cb, cc int32
	var aU, aV, ad, I, cd, ce, cf, aW, cg, k, r, ch, ci, cj, ae, ck int32
	var aX, af, J, cl, cm, aY, cn, co, cp, cq, K, cr, cs, aZ int32
	var e, s, a0, g, a1, a2, L, h, N, i, a3, a4, c, a5, a6, a7 float64
	var O, t, a8, a9, ba, P, l, d, u, bb, ag, bc, bd, f, be, bf float64
	var n, bg float64
	var v, ah, bh, bi, bj, w, ai, bk, bl, bm, bn, x, aj, o, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, ak, al, am, an, bz, bA, ao int64
	var ap, Q, aq, bB, ar, bC, ct, cu, bD, as, cv, cw, bE, bF, at, bG int64
	var au, bH, bI, R, bJ, bK, bL, cx, cy, cz, bM, av, cA, cB, bN, bO int64
	var aw, bP, ax, bQ, bR, S, bS, bT, bU, cC int64
	_, _, _, _, _, _ = b4, b9, cc, ci, cn, cq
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
	Fn2100(m, l0, l1)
	a = m.M
x:
	m.G0 = b + 2208
	return
w:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto y
	}
	e = l1
z:
	s = base.F64_floor(e)
	a0 = base.F64_sub(e, s)
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(e, e)&base.F64_eq(g, g) != 0 {
		goto A
	}
	L = base.F64_add(e, g)
b:
	h = base.F64_mul(base.F64_sub(L, e), float64(0.5))
	N = float64(0)
	i = float64(1)
	if base.F64_eq(N, N)&base.F64_eq(i, i) != 0 {
		goto B
	}
	c = base.F64_add(N, i)
c:
	if base.F64_ne(h, h) != 0 {
		a7 = c
		goto g
	}
	if base.F64_eq(c, c) != 0 {
		goto C
	}
	O = h
h:
	if base.F64_ge(a0, O) != 0 {
		goto D
	}
	d = base.F64_convert_i32_s(l2)
	u = s
	A = 1100
d:
	bb = base.F64_div(u, d)
	if base.F64_ge(bb, float64(9.007199254740992e+15)) == 0 {
		bd = u
		aD = 1100
		goto E
	}
	ag = bb
	aC = 1100
F:
	V = aC + -1
	bZ = 48
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(bZ)
	bc = base.F64_div(ag, d)
	if base.F64_ge(bc, float64(9.007199254740992e+15)) != 0 {
		ag = bc
		aC = V
		goto F
	}
	bd = ag
	aD = V
E:
	f = bd
	B = aD + -1
G:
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
		goto H
	}
i:
	be = base.F64_mul(f, d)
	n = base.F64_div(be, be)
a:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(b0)
	Z = B + -1
	bg = base.F64_div(base.F64_sub(f, n), d)
	if base.F64_gt(bg, float64(0)) != 0 {
		f = bg
		B = Z
		goto G
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto I
	}
	aa = B + 0
J:
	p = A - aa
	aQ = p + 4
	if uint32(aQ) < 8193 {
		goto K
	}
	aR = 195
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	q = aQ
j:
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b3 != 0 {
		goto L
	}
	Fn2007(m)
	a = m.M
	goto j
D:
	bW = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1100)) = uint8(bW)
	t = base.F64_convert_i32_s(l2)
	a8 = a0
	a9 = O
	y = 1101
M:
	ba = base.F64_mul(a8, t)
	T = base.I32_trunc_sat_f64_s(ba)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(bX)
	P = base.F64_mul(a9, t)
	l = base.F64_sub(ba, base.F64_convert_i32_s(T))
	if base.F64_gt(l, float64(0.5)) != 0 {
		goto N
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
		goto M
	}
	d = t
	u = s
	A = aB
	goto d
y:
	e = base.F64_neg(l1)
	goto z
A:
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
		goto O
	}
	if bi == 0 {
		goto P
	}
	a1 = base.F64_copysign(float64(5e-324), g)
Q:
	L = a1
	goto b
l:
	L = a2
	goto b
O:
	if uint64(bi) < uint64(bj) {
		goto R
	}
	if -1 < ah^v {
		goto S
	}
R:
	L = base.F64_reinterpret_i64(v + -1)
	goto b
P:
	a1 = g
	goto Q
S:
	a2 = base.F64_reinterpret_i64(v + 1)
	goto l
B:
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
		goto T
	}
	if bl == 0 {
		goto U
	}
	a3 = base.F64_copysign(float64(5e-324), i)
V:
	c = a3
	goto c
m:
	c = a4
	goto c
T:
	if uint64(bl) < uint64(bm) {
		goto W
	}
	if -1 < ai^w {
		goto X
	}
W:
	c = base.F64_reinterpret_i64(w + -1)
	goto c
U:
	a3 = i
	goto V
X:
	a4 = base.F64_reinterpret_i64(w + 1)
	goto m
g:
	O = a7
	goto h
C:
	bn = base.I64_reinterpret_f64(h)
	if -1 < base.I64_reinterpret_f64(c)^bn {
		goto Y
	}
	if bn < 0 {
		goto Z
	}
	a5 = h
aa:
	O = a5
	goto h
Y:
	if base.F64_lt(h, c) != 0 {
		goto ab
	}
	a6 = h
ac:
	a7 = a6
	goto g
Z:
	a5 = c
	goto aa
ab:
	a6 = c
	goto ac
k:
	z = y + 2
ad:
	if z != 1102 {
		goto ae
	}
	d = t
	u = base.F64_add(s, float64(1))
	A = 1100
	goto d
N:
	if base.F64_gt(base.F64_add(P, l), float64(1)) == 0 {
		goto e
	}
	goto k
af:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+-1))) = uint8(bY)
	d = t
	u = s
	A = U
	goto d
ae:
	U = z + -1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b+z+-2))))
	if 57 < ay {
		goto ag
	}
	az = -48
ah:
	aA = ay + az
	if l2 <= aA+1 {
		z = U
		goto ad
	}
	goto af
ag:
	az = -87
	goto ah
H:
	bo = o << 1
	if uint64(aj) < uint64(bo) {
		goto ai
	}
	if bo == aj {
		goto aj
	}
	bf = f
ak:
	n = bf
	goto a
ai:
	W = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if C != 0 {
		goto al
	}
	aF = 0
	bp = o << 12
	if bp < 0 {
		D = aF
		goto am
	}
	bq = bp
	aG = aF
an:
	aH = aG + -1
	br = bq << 1
	if -1 < br {
		bq = br
		aG = aH
		goto an
	}
	D = aH
am:
	bs = o << (uint(base.I64_extend_i32_u(1-D)) % 64)
	if W != 0 {
		bu = bs
		aI = D
		goto n
	}
	bv = bs
	aJ = D
ao:
	bw = x << 12
	if 0 <= bw {
		goto ap
	}
	X = 0
aq:
	ak = x << (uint(base.I64_extend_i32_u(1-X)) % 64)
	al = bv
	E = aJ
	F = X
ar:
	if E <= F {
		ao = al
		Y = E
		goto o
	}
	am = al
	aM = E
as:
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
aj:
	bf = base.F64_mul(f, float64(0))
	goto ak
n:
	ak = x&4503599627370495 | 4503599627370496
	al = bu
	E = aI
	F = W
	goto ar
al:
	bt = o&4503599627370495 | 4503599627370496
	if W == 0 {
		bv = bt
		aJ = C
		goto ao
	}
	bu = bt
	aI = C
	goto n
ap:
	bx = bw
	aK = 0
at:
	aL = aK + -1
	by = bx << 1
	if -1 < by {
		bx = by
		aK = aL
		goto at
	}
	X = aL
	goto aq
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
au:
	ao = bA
	Y = F
	goto o
p:
	bA = bz << 1
	aN = aM + -1
	if F < aN {
		am = bA
		aM = aN
		goto as
	}
	goto au
q:
	if 4503599627370495 < uint64(Q) {
		ar = Q
		G = Y
		goto av
	}
	aq = Q
	aO = Y
aw:
	aP = aO + -1
	bB = aq << 1
	if uint64(aq) < 2251799813685248 {
		aq = bB
		aO = aP
		goto aw
	}
	ar = bB
	G = aP
av:
	if G <= 0 {
		goto ax
	}
	bC = ar + -4503599627370496 | base.I64_extend_i32_u(G)<<52
ay:
	n = base.F64_reinterpret_i64(bC | o&int64(-9223372036854775807-1))
	goto a
ax:
	bC = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(1-G)) % 64))
	goto ay
I:
	b1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(b1)
	aa = Z
	goto J
f:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = cs + K
	*(*int32)(unsafe.Add(a, uint32(aZ))) = p
	if p == cr {
		goto az
	}
	base.MemoryCopy(m, aZ+4, b+aa, p)
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	goto x
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+11)>>3))+uint32(_consts[56]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[6]))))
	ad = aU * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	if uint32(cd) <= uint32(I) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = I + aV
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = 195
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(I)>>4)))) = uint8(cf)
	K = I
	goto f
aB:
	K = aT
	goto f
aC:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cx = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cx) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[59]))
	cc = Fn1977(m, cb, 33561946, j)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = H + aS
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(H)>>4)))) = uint8(aR)
	aT = H
	goto r
L:
	b4 = 0
	ct = *(*int64)(unsafe.Add(a, _consts[60]))
	cu = *(*int64)(unsafe.Add(a, _consts[61]))
	bD = ct + cu
	as = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	cv = *(*int64)(unsafe.Add(a, _consts[63]))
	if cv < 51 {
		au = as
		goto aE
	}
	cw = *(*int64)(unsafe.Add(a, _consts[64]))
	bE = cw << 1
	bF = 134217728
	if bE < bF {
		goto aF
	}
	at = bF
aG:
	if as < at {
		goto aH
	}
	bG = as
aI:
	au = bG
aE:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(bI) < uint64(bH) {
		goto aJ
	}
	R = 0
aK:
	bJ = 1048576
	if uint64(bJ) < uint64(R) {
		goto aL
	}
	bK = bJ
aM:
	if uint64(R) < uint64(au) {
		goto aN
	}
	bL = au
aO:
	if bD < bL {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, bD)
	a = m.M
aP:
	if uint32(q) < 8193 {
		goto aQ
	}
	b5 = Fn2027(m, q, aR)
	a = m.M
	aT = b5
	goto r
aF:
	at = bE
	goto aG
aH:
	bG = at
	goto aI
aJ:
	R = int64(uint64(bH-bI) >> 2)
	goto aK
aL:
	bK = R
	goto aM
aN:
	bL = bK
	goto aO
aQ:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[56]))))
	b6 = Fn2025(m, ab)
	a = m.M
	if b6 == 0 {
		goto aC
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	ac = ab * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	if uint32(b7) <= uint32(H) {
		q = aS
		goto j
	}
	goto aD
aA:
	aW = 195
	cg = m.G0
	k = cg - 32
	m.G0 = k
	r = aV
s:
	ch = *(*int32)(unsafe.Add(a, _consts[11]))
	if ch != 0 {
		goto aR
	}
	Fn2007(m)
	a = m.M
	goto s
aS:
	K = aY
	goto f
aT:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = co
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	cC = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cC) >> 20)
	cp = *(*int32)(unsafe.Add(a, _consts[59]))
	cq = Fn1977(m, cp, 33561946, k)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = k + 32
	goto aS
u:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))) = J + aX
	cm = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(J)>>4)))) = uint8(aW)
	aY = J
	goto t
aR:
	ci = 0
	cy = *(*int64)(unsafe.Add(a, _consts[60]))
	cz = *(*int64)(unsafe.Add(a, _consts[61]))
	bM = cy + cz
	av = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	cA = *(*int64)(unsafe.Add(a, _consts[63]))
	if cA < 51 {
		ax = av
		goto aU
	}
	cB = *(*int64)(unsafe.Add(a, _consts[64]))
	bN = cB << 1
	bO = 134217728
	if bN < bO {
		goto aV
	}
	aw = bO
aW:
	if av < aw {
		goto aX
	}
	bP = av
aY:
	ax = bP
aU:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(bR) < uint64(bQ) {
		goto aZ
	}
	S = 0
a0:
	bS = 1048576
	if uint64(bS) < uint64(S) {
		goto a1
	}
	bT = bS
a2:
	if uint64(S) < uint64(ax) {
		goto a3
	}
	bU = ax
a4:
	if bM < bU {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2026(m, bM)
	a = m.M
a5:
	if uint32(r) < 8193 {
		goto a6
	}
	cj = Fn2027(m, r, aW)
	a = m.M
	aY = cj
	goto t
aV:
	aw = bN
	goto aW
aX:
	bP = aw
	goto aY
aZ:
	S = int64(uint64(bQ-bR) >> 2)
	goto a0
a1:
	bT = S
	goto a2
a3:
	bU = bT
	goto a4
a6:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[56]))))
	ck = Fn2025(m, ae)
	a = m.M
	if ck == 0 {
		goto aT
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[6]))))
	af = ae * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	if uint32(cl) <= uint32(J) {
		r = aX
		goto s
	}
	goto u
	goto u
}
func Fn2102(m *base.Module, l0 int32, l1 int32) float64 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = base.I32_trunc_sat_f64_u(a4)
	g = aH + J
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 256 {
		goto j
	}
	v = Fn469(m, e+17, 4)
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
	*(*int32)(unsafe.Add(a, _consts[127])) = 48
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
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ay)&65535)%64))+-4))) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[128]))) = s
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
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1277(m, au, 0)
	a = m.M
	av = 1
	Fn1280(m, c, au, av, av)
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
	a5 = Fn2164(m, a3, a2)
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
	aS = 33561399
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
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))<<(uint(aA)%32)+-4))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131]))) = s
	goto i
}
func Fn2140(m *base.Module, l0 float64) float64 {
	u := m.M
	var P, f, Q, R, v, w int32
	var l, n, x, j, y int64
	var z, g, h, A, a, B, C, k, D, E, F, G, o, p, H, q float64
	var c, i, I, b, r, e, s, J, K, L, N, O, t, d float64
	P = m.G0
	f = P - 16
	m.G0 = f
	l = base.I64_reinterpret_f64(l0)
	n = int64(uint64(l)>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l0, l0)
		} else {
			Q = Fn2141(m, l0, f)
			u = m.M
			o = *(*float64)(unsafe.Add(u, uint32(f)+8))
			p = *(*float64)(unsafe.Add(u, uint32(f)))
			j = base.I64_reinterpret_f64(p)
			R = base.B2i32(4604249089280835584 < uint64(j&9223372002495037440))
			if 4604249089280835584 < uint64(j&9223372002495037440) {
				if j < 0 {
					H = base.F64_neg(o)
				} else {
					H = o
				}
				q = float64(0)
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), H))
				v = base.I32_wrap_i64(int64(uint64(j) >> 63))
			} else {
				q = o
				c = p
				v = 0
			}
			w = Q & 1
			i = base.F64_mul(c, c)
			I = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			r = base.F64_add(base.F64_mul(I, float64(0.3333333333333341)), base.F64_add(q, base.F64_mul(i, base.F64_add(q, base.F64_mul(I, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
			e = base.F64_add(c, r)
			if R == 0 {
				if w == 0 {
					d = e
				} else {
					N = base.F64_div(float64(-1), e)
					y = -4294967296
					O = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & y)
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & y)
					d = base.F64_add(base.F64_mul(N, base.F64_add(base.F64_add(base.F64_mul(O, t), float64(1)), base.F64_mul(base.F64_sub(r, base.F64_sub(O, c)), t))), t)
				}
			} else {
				if w != 0 {
					s = float64(-1)
				} else {
					s = float64(1)
				}
				J = base.F64_add(c, base.F64_sub(r, base.F64_div(base.F64_mul(e, e), base.F64_add(s, e))))
				K = base.F64_sub(s, base.F64_add(J, J))
				if v&1 != 0 {
					L = base.F64_neg(K)
				} else {
					L = K
				}
				d = L
			}
		}
	} else {
		if uint64(n) < 1044381696 {
			d = l0
		} else {
			z = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), float64(3.061616997868383e-17))
			x = l & 9223372002495037440
			if 4604249089280835584 < uint64(x) {
				g = z
			} else {
				g = l0
			}
			h = base.F64_mul(g, g)
			A = base.F64_mul(g, h)
			a = base.F64_mul(h, h)
			B = float64(0)
			C = base.F64_add(base.F64_mul(A, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), B)), B))
			k = base.F64_add(g, C)
			if uint64(x) < 4604249089280835585 {
				d = k
			} else {
				D = float64(1)
				E = base.F64_add(z, base.F64_sub(C, base.F64_div(base.F64_mul(k, k), base.F64_add(k, D))))
				F = base.F64_sub(D, base.F64_add(E, E))
				if l < 0 {
					G = base.F64_neg(F)
				} else {
					G = F
				}
				d = G
			}
		}
	}
	m.G0 = f + 16
	return d
}
func Fn2147(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
		j = 33739696
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 33739704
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
	Fn2153(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn2152(m, b, T, U, T, U)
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
	aC = 33739696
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
	h = 33739704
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
	aK = 33739696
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
	i = 33739704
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
	j = 33739712
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 33739720
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 33739720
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
	j = 33739712
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 33739704
	goto Q
N:
	aw = 33739704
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
	Fn2153(m, b+80, l3, d, 0, 4645181540655955968)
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
	Fn2153(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn2153(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn2153(m, b+112, l1, l2, ab, ab)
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
	h = 33739712
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 33739720
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 33739720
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
	h = 33739712
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 33739704
	goto ag
ad:
	aI = 33739704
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
	i = 33739712
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 33739720
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 33739720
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
	i = 33739712
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 33739704
	goto ar
ao:
	aQ = 33739704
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
	Fn2153(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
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
	Fn2153(m, b+48, l1, l2, ao, ao)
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
func Fn2151(m *base.Module, l0 float64) float64 {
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
			x = Fn2141(m, l0, g)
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
