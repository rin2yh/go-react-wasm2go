package p32

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p31"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, g, j, am, G, an, H, I, r, k, ao, ap, aq int32
	var ar, l, as, at, n, J, K, L, f, au, av, N, aw, ax, c, ay int32
	var h, s, O, t, az, aA, aB, u, v, w, aC, aD, P, Q, aE, aF int32
	var R, aG, S, T, x, o, aH, aI, aJ, aK, p, aL, aM, q, U, V int32
	var W, d, aN, X, aO, aP, e, aQ, i, y, Y, z, aR, aS, aT, A int32
	var B, C, aU, aV, Z, aa, aW, aX, D, E, F int32
	var ab, aY, ac, ad, aZ, ae, a0, a1, a2, a3, af, ag, a4, ah, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, ai, bi, bj, bk float64
	aj = m.G0
	b = aj - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ak-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + l1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	bg = *(*float64)(unsafe.Add(a, uint32(j)+120))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = b + 160
	an = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[2]))))
	r = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(ao) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = k + I
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(k)>>4)))) = uint8(aq)
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(l)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	n = at + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	J = l + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto f
	}
	L = K
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = g + base.I32_trunc_sat_f64_u(ai)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -4616189618054758400
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if N != 0 {
		goto h
	}
	aw = 0
	ax = m.G0
	c = ax - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	s = Fn1828(m, h, h)
	a = m.M
	O = h << 3
	if O == aw {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+az, t+69632, O)
i:
	if h < 1 {
		goto j
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 69632
	v = aA
	w = aB
k:
	ac = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ac&-8796093022208 != -1618481116086272 {
		P = w
		goto l
	}
	aC = Fn1837(m, base.I32_wrap_i64(ac))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aC)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	Fn1834(m, s, v, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aD
l:
	Q = v + 1
	if h != Q {
		u = u + 8
		v = Q
		w = P
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	Fn721(m, b+112, b+80, 1053696, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
m:
	bi = *(*float64)(unsafe.Add(a, uint32(j)+344))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+352)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	R = b + 144
	aG = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	x = S * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(aH) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = o + T
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(o)>>4)))) = uint8(aJ)
	p = o
o:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(p)
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aM + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	U = p + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto p
	}
	W = V
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	bj = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = g + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bg
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bi
	aN = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aN)
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if X != 0 {
		goto r
	}
	aO = 0
	aP = m.G0
	e = aP - 32
	m.G0 = e
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	y = Fn1828(m, i, i)
	a = m.M
	Y = i << 3
	if Y == aO {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aR, z+69664, Y)
s:
	if i < 1 {
		goto t
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 69664
	B = aS
	C = aT
u:
	af = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if af&-8796093022208 != -1618481116086272 {
		Z = C
		goto v
	}
	aU = Fn1837(m, base.I32_wrap_i64(af))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aU)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	Fn1834(m, y, B, e)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = aV
v:
	aa = B + 1
	if i != aa {
		A = A + 8
		B = aa
		C = Z
		goto u
	}
t:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(y)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	Fn721(m, b+112, b+48, 1053768, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto c
	}
	if E&2147483519 == 67 {
		goto c
	}
	bk = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0) != 0 {
		F = D
		goto y
	}
c:
	F = b
y:
	bc = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
z:
	m.G0 = b + 2224
	return
a:
	return
d:
	ar = Fn1760(m, I, 7)
	a = m.M
	l = ar
	goto e
f:
	L = J
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(N)
	goto m
n:
	aK = Fn1760(m, T, 7)
	a = m.M
	p = aK
	goto o
p:
	W = U
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(X)
	goto w
x:
	be = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto z
}
func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, c, z, A, B, C, f, D, E, F, d int32
	var G, H, I int32
	var J, K, j, L, N, O, P, Q, R, S, k, l, n, T, U, V int64
	var W, X, e, Y, Z, aa, g, o, p, ab, ac, q int64
	var ad, ae, h, r, s, t, i float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(v-(b+240)) < 131073 {
		goto d
	}
	Fn390(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn1867(m, b+224, b+176, 82544, 1095744)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	ad = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1180(m, b+2288, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn1867(m, b+2288, b+112, 83064, 1095888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn1180(m, b+2288, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn1867(m, b+2288, b+48, 83080, 1096032)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	h = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h
	if 1 < uint64(e+-1) {
		goto f
	}
	r = float64(0)
	if base.F64_gt(h, r)|base.F64_lt(h, r) == 1 {
		goto e
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2304
	return
a:
	return
g:
	Fn1758(m, 42, 67216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto g
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn529(m, b+208, b+16, 83080, b, 1096104, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	if e == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	f = b + 32
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if g != 1 {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)))
	t = float64(0)
	d = base.F64_gt(s, t) | base.F64_lt(s, t)
c:
	if d == 0 {
		goto b
	}
	goto e
h:
	i = *(*float64)(unsafe.Add(a, uint32(f)))
	if g&-129 == 67 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[0]))
		F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(i))))
		d = base.B2i32(F != D)
		goto c
	}
	if g == 4 {
		d = base.F64_ne(i, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) != 0)
	goto c
}
func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, j, e, O, P, c, u, k, Q, R, S, v, w int32
	var x, y, l, T, n, o, U, V, W, X, Y, Z, f, aa, ab, z int32
	var g, A, ac, h, ad, p, q, r int32
	var B, C, ae, af, D, d, E, F, ag, ah, ai, aj, ak, G, al, am int64
	var H, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, s, aC, i, I, t, J, aD float64
	K = m.G0
	b = K - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(L-(b+160)) < 131073 {
		goto d
	}
	Fn390(m, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = base.I32_wrap_i64(C)
	if j != 33 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	e = b + 112
	O = 0
	P = m.G0
	c = P - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(b+96)))
	k = u + base.I32_trunc_sat_f64_u(az)
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q == O {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if R != 0 {
		goto j
	}
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
a:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	v = base.I32_wrap_i64(F)
	if v == 33 {
		goto k
	}
	if v != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
f:
	m.G0 = c + 48
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	w = b + 80
	x = 7664
	y = 6
	G = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if G&-129 == 67 {
		goto m
	}
	f = 0
b:
	s = base.F64_convert_i32_s(f)
n:
	if base.F64_eq(s, float64(0)) != 0 {
		i = s
		goto o
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_convert_i32_u(base.B2i32(C&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = i
	I = float64(0)
	if base.F64_gt(i, I)|base.F64_lt(i, I) != 1 {
		goto p
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn1867(m, b+128, b+64, 67896, 1065864)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ab + l1
	t = *(*float64)(unsafe.Add(a, uint32(z)+56))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = t
	J = *(*float64)(unsafe.Add(a, uint32(b)+128))
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if H != 1 {
		goto q
	}
	h = base.B2i32(g == 1) & base.F64_eq(J, t)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(h)
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto r
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto g
	}
	if q&2147483519 == 67 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		r = p
		goto s
	}
g:
	r = b
s:
	av = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
t:
	m.G0 = b + 2224
	return
e:
	return
h:
	s = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto n
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(u+S)))
	if d == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto f
k:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aA))
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(w)))
	l = base.I32_trunc_sat_f64_u(aB)
	if x == l {
		f = 1
		goto b
	}
	T = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != y {
		goto u
	}
	if G == 195 {
		goto v
	}
	V = Fn1848(m, x, l, y)
	a = m.M
	f = V
	goto b
u:
	f = T
	goto b
v:
	W = *(*int32)(unsafe.Add(a, uint32(o+4)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	Y = *(*int32)(unsafe.Add(a, uint32(o+6)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	f = base.B2i32(W == X) & base.B2i32(Y == Z)
	goto b
q:
	A = base.I32_wrap_i64(H)
	if A&-129 != 67 {
		goto w
	}
	if g&127 == 67 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
		ac = Fn1850(m, b+48, b+32)
		a = m.M
		h = ac
		goto c
	}
w:
	if A != g {
		h = 0
		goto c
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(t))
	goto c
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto t
}
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, e, H, I, o, p, q, f, J, r, s, K, L int32
	var g, h, i, t, u, v, w, j, d, N, O, P, k, l, n int32
	var c, x, y, Q, R, S, T, z, A, U, V, W, X, B, C, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, D, ar, as, at float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(F-(b+288)) < 131073 {
		goto e
	}
	Fn390(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn795(m, b+272, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn740(m, b+256, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	o = b + 96
	p = 91912
	q = 1
	B = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if B&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	D = float64(96224)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = D
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1037(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ab != 1 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ac != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	as = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(ar, as)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		n = k
		goto n
	}
g:
	n = b
n:
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2336
	return
a:
	return
b:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	goto h
i:
	aq = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.I32_trunc_sat_f64_u(aq)
	if p == f {
		d = 1
		goto c
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + f
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != q {
		j = J
		goto d
	}
	if B == 195 {
		goto p
	}
	L = Fn1848(m, p, f, q)
	a = m.M
	d = L
	goto c
d:
	d = j
	goto c
p:
	g = s + 4
	h = r + 91916
	i = 0
q:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = base.B2i32(t == u)
	if t != u {
		j = v
		goto d
	}
	w = 1
	if i != 0 {
		g = g + w
		h = h + w
		i = i + -1
		goto q
	}
	j = v
	goto d
j:
	D = float64(96216)
	goto k
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1037(m, b+208, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto o
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, e, H, I, o, p, q, f, J, r, s, K, L int32
	var g, h, i, t, u, v, w, j, d, N, O, P, k, l, n int32
	var c, x, y, Q, R, S, T, z, A, U, V, W, X, B, C, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, D, ar, as, at float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(F-(b+288)) < 131073 {
		goto e
	}
	Fn390(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn795(m, b+272, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn740(m, b+256, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	o = b + 96
	p = 91912
	q = 1
	B = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if B&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	D = float64(91936)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = D
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1037(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ab != 1 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ac != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	as = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(ar, as)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		n = k
		goto n
	}
g:
	n = b
n:
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2336
	return
a:
	return
b:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	goto h
i:
	aq = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.I32_trunc_sat_f64_u(aq)
	if p == f {
		d = 1
		goto c
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + f
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != q {
		j = J
		goto d
	}
	if B == 195 {
		goto p
	}
	L = Fn1848(m, p, f, q)
	a = m.M
	d = L
	goto c
d:
	d = j
	goto c
p:
	g = s + 4
	h = r + 91916
	i = 0
q:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = base.B2i32(t == u)
	if t != u {
		j = v
		goto d
	}
	w = 1
	if i != 0 {
		g = g + w
		h = h + w
		i = i + -1
		goto q
	}
	j = v
	goto d
j:
	D = float64(91920)
	goto k
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1037(m, b+208, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto o
}
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, d, x, e, y, z int32
	var f, A, B, C, D, E, g, h, i, F, G, H, I, j, c, J int64
	var K, L, N, O, P, Q, R, S, T, U, k int64
	var V, l float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(o-(b+320)) < 131073 {
		goto b
	}
	Fn390(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn1867(m, b+288, b+176, 83856, 1106400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	V = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = V
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn1867(m, b+256, b+160, 83880, 1106472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
	switch base.I32_wrap_i64(g) {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
e:
	h = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn529(m, b+256, b+144, 68192, b+128, 1106544, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn1867(m, b+272, b+112, 83040, 1106616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	d = Fn1738(m, v, 6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 289
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(d)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn28(m, b+192, b+96, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 2368
	return
a:
	return
d:
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto f
	}
	goto e
c:
	Fn1758(m, 42, 67216)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto h
}
func Fn184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, q, P, r, s, j, f, Q int32
	var R, S, T, g, U, V, h, t, u, v, w, c, x, W, X, y int32
	var Y, Z, d, aa, e, k, z, l, ab, ac, ad, n, o, p, ae, af int32
	var A, B, ag int32
	var C, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, i, D, E int64
	var at, F, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE float64
	G = m.G0
	b = G - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(H-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 7 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn1867(m, b+112, b+80, 95424, 1198776)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn1867(m, b+112, b+64, 95424, 1198848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1867(m, b+112, b+48, 96952, 1198920)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+112))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn1867(m, b+112, b+32, 96952, 1198992)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+112))
	as = *(*int64)(unsafe.Add(a, uint32(b)+120))
	q = b + 128
	P = 16
	r = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	j = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(Q) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = f + s
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(f)>>4)))) = uint8(S)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(g)
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	h = V + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	t = g + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = w + base.I32_trunc_sat_f64_u(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	x = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ap)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(W)
	i = 4681296099581886464
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	X = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	if y != 0 {
		goto i
	}
	Y = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	k = Fn1828(m, e, e)
	a = m.M
	z = e << 3
	if z == Y {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ab, l+97016, z)
j:
	if e < 1 {
		goto k
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 97016
	o = ac
	p = ad
l:
	D = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if D&-8796093022208 != -1618481116086272 {
		A = p
		goto m
	}
	ae = Fn1837(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn1834(m, k, o, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	A = af
m:
	B = o + 1
	if e != B {
		n = n + 8
		o = B
		p = A
		goto l
	}
k:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(k)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn721(m, b+112, b+16, 1059240, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto d
e:
	T = Fn1760(m, s, 7)
	a = m.M
	g = T
	goto f
g:
	v = t
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto n
}
func Fn186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, n, g, o, p, q, k, h, R, S, T, f, i int32
	var r, U, s, V, l, t, u, W, X, v, Y, Z, aa, ab, ac, w int32
	var ad, x, y, ae, af int32
	var z, A, B, C, D, E, F, G, H, j, I, e, J, K, L, ag int64
	var c, ah, ai, aj, ak, al, am int64
	var N, d float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(P-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	N = *(*float64)(unsafe.Add(a, uint32(g)+1128))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1136)))
	if A != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto d
	}
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[2]))))
	k = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(R) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = h + q
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(o)
	f = h
i:
	i = n + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	B = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	r = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	D = *(*int64)(unsafe.Add(a, uint32(r)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto k
	}
	G = F
l:
	j = G
e:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	v = X + f
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if j == 0 {
		goto m
	}
	I = j
n:
	*(*int64)(unsafe.Add(a, uint32(v+W)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	J = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn1756(m, b)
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
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	ab = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+1136)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(g)+1128)) = 0
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if w == ac {
		goto f
	}
	if uint32(l1) < uint32(w) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	x = int32(uint32(l1) >> 5)
	y = ad + x&134217472 + x&224
	al = *(*int64)(unsafe.Add(a, uint32(y)))
	am = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(am^-1) == 0 {
		goto f
	}
o:
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(l1)>>9)))) = uint8(af)
f:
	m.G0 = b + 2368
	return
h:
	T = Fn1760(m, q, o)
	a = m.M
	f = T
	goto i
b:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
q:
	j = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
k:
	G = 9221120237041090560
	goto l
g:
	U = 0
	s = Fn1738(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	l = s + V
	H = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(H) < 4294967296 {
		goto r
	}
	t = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	u = s
	goto q
r:
	t = 1
	goto s
m:
	I = -2243003720663040
	goto n
}
func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, s, G, H, t, g, aB, aC, aD, aE, c, aF, h int32
	var I, J, aG, K, aH, L, N, aI, i, aJ, O, aK, P, Q, aL, aM int32
	var R, aN, S, T, u, j, aO, aP, aQ, aR, k, aS, aT, l, U, V int32
	var W, aU, X, aV, Y, Z, aW, aX, v, aY, aZ, a0, n, a1, a2, aa int32
	var a3, ab, ac, a4, ad, ae, w, o, a5, a6, a7, a8, p, a9, ba, q int32
	var af, ag, ah, e, bb, bc, bd, ai, be, bf, d, bg, f, x, aj, y int32
	var bh, bi, bj, z, A, B, bk, bl, ak, al, bm, bn int32
	var r, am, an, bo, bp, bq, C, br, bs, D, bt, bu, bv, E, ao, ap int64
	var aq, bw, ar, bx, by, bz, as, at, bA, bB, bC, bD int64
	var bE, bF, au, av, aw, ax, F, bG float64
	ay = m.G0
	b = ay - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(az-(b+176)) < 131073 {
		goto f
	}
	Fn390(m, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[2]))))
	t = G * 12
	g = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(aB) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = g + H
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = 37
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(g)>>4)))) = uint8(aD)
	c = g
i:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF+c))) = l1
	h = c + 32
	I = 0
j:
	J = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aG + h
	*(*uint8)(unsafe.Add(a, uint32(K+-16))) = uint8(J)
	am = 0
	*(*int64)(unsafe.Add(a, uint32(K+-24))) = am
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aH + h
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(L+-8))) = am
	N = I + 2
	if 2 != N {
		h = h + 32
		I = N
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aI+c)+4)) = 2
	i = s + c
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bE
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto b
	}
	aJ = 0
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	if O == aJ {
		goto b
	}
	if uint32(c) < uint32(O) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	P = int32(uint32(c) >> 5)
	Q = aK + P&134217472 + P&224
	bo = *(*int64)(unsafe.Add(a, uint32(Q)))
	bp = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bp^-1) == 0 {
		goto b
	}
k:
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(c)>>9)))) = uint8(aM)
b:
	R = b + 160
	aN = 2
	S = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	u = S * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aO) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = j + T
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(j)>>4)))) = uint8(aQ)
	k = j
m:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(k)
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aT + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	U = k + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	bq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(C)
	bF = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bF
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto c
	}
	aU = 0
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if X == aU {
		goto c
	}
	if uint32(c) < uint32(X) {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = int32(uint32(c) >> 5)
	Z = aV + Y&134217472 + Y&224
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	bs = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if br&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bs^-1) == 0 {
		goto c
	}
p:
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
c:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	if 1 < uint64(D+-1) {
		goto q
	}
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto g
	}
d:
	m.G0 = b + 2224
	return
a:
	return
h:
	aE = Fn1760(m, H, 37)
	a = m.M
	c = aE
	goto i
l:
	aR = Fn1760(m, T, 7)
	a = m.M
	k = aR
	goto m
n:
	W = U
	goto o
g:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = Fn1738(m, a1, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aa + a3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 257
	ac = b + 144
	a4 = 3
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[2]))))
	w = ad * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(a5) <= uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = o + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(o)>>4)))) = uint8(a7)
	p = o
s:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(p)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	q = ba + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	af = p + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto t
	}
	ah = ag
u:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah
	bG = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = s + base.I32_trunc_sat_f64_u(bG)
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bb)
	bc = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(bc)
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(aa)
	bd = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bd)
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	if ai != 0 {
		goto v
	}
	be = 0
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	x = Fn1828(m, f, f)
	a = m.M
	aj = f << 3
	if aj == be {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bh, y+97856, aj)
w:
	if f < 1 {
		goto x
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 97856
	A = bi
	B = bj
y:
	ap = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ap&-8796093022208 != -1618481116086272 {
		ak = B
		goto z
	}
	bk = Fn1837(m, base.I32_wrap_i64(ap))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bk)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bw
	Fn1834(m, x, A, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bl
z:
	al = A + 1
	if f != al {
		z = z + 8
		A = al
		B = ak
		goto y
	}
x:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(x)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	bx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn721(m, b+112, b+64, 1060392, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
A:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = 4681203740605153280
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn808(m, b+112, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
q:
	if D == 0 {
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	v = b + 80
	E = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if E != 1 {
		goto B
	}
	aw = *(*float64)(unsafe.Add(a, uint32(v)))
	ax = float64(0)
	n = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
e:
	if n == 0 {
		goto d
	}
	goto g
B:
	F = *(*float64)(unsafe.Add(a, uint32(v)))
	if E&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[0]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(F))))
		n = base.B2i32(a0 != aY)
		goto e
	}
	if E == 4 {
		n = base.F64_ne(F, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto e
r:
	a8 = Fn1760(m, ae, 7)
	a = m.M
	p = a8
	goto s
t:
	ah = af
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ai)
	goto A
}
func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, k, l, n, R, q, r, s, o, g int32
	var S, T, U, f, h, t, V, u, W, p, v, w, X, Y, x, Z int32
	var aa, ab int32
	var y, i, ac, ad, ae, af, ag, ah, ai, aj, ak, al, z, A, B, C int64
	var D, E, F, j, G, e, H, I, J, am, c, an, ao, ap, aq int64
	var ar, as, d float64
	K = m.G0
	b = K - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(L-(b+400)) < 131073 {
		goto c
	}
	Fn390(m, b+400)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	O = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if O != 0 {
		goto g
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto h
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	Fn1170(m, b+384, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	k = b + 176
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto d
	}
	if l&2147483519 == 67 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != 0) != 0 {
		n = k
		goto j
	}
d:
	n = b + 160
j:
	ai = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
k:
	m.G0 = b + 2448
	return
a:
	return
h:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 72
	r = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	o = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	S = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(S) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = g + s
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(g)>>4)))) = uint8(q)
	f = g
m:
	h = R + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	z = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	t = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(t)))
	B = *(*int64)(unsafe.Add(a, uint32(t)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto o
	}
	E = D
p:
	j = E
e:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Y + f
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	if j == 0 {
		goto q
	}
	G = j
r:
	*(*int64)(unsafe.Add(a, uint32(x+X)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	H = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn214(m, b+384, b+128, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn471(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn1756(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto k
l:
	U = Fn1760(m, s, q)
	a = m.M
	f = U
	goto m
b:
	j = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
n:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
t:
	j = base.I64_extend_i32_u(w) | -2212217395085312
	goto e
o:
	E = 9221120237041090560
	goto p
f:
	V = 0
	u = Fn1738(m, V, 4)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	p = u + W
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto u
	}
	v = 2
v:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	w = u
	goto t
u:
	v = 1
	goto v
q:
	G = -2243003720663040
	goto r
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, d, e, f, A, B, C, D, E, F, G, H, g, h int64
	var i, I, J, K, L, N, O, P, Q, j int64
	var R, S float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn390(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn1867(m, b+192, b+144, 71168, 1143552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn1160(m, b+208, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn529(m, b+192, b+96, 71168, b+80, 1143624, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn1867(m, b+192, b+64, 71256, 1143696)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if g == 0 {
		goto g
	}
	if g != 7 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto d
	}
g:
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1160(m, b+192, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	if t == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn529(m, b+192, b+16, 71256, b, 1143768, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2272
	return
a:
	return
h:
	Fn1758(m, 42, 67216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(C-(b+240)) < 131073 {
		goto b
	}
	Fn390(m, b+240)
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
	Fn489(m, b+208, b+112)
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	e = F + l1
	ae = *(*float64)(unsafe.Add(a, uint32(e)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1088)))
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
	Fn1159(m, b+192, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1104)))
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
	Fn489(m, b+144, b+48)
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
	Fn489(m, b+128, b+32)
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
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, y, z, A, B, C, D, E, F, G, f, H, I, J int64
	var K, L, N, O, d, P, Q, g int64
	var h, R, S, T, e float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn390(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn1867(m, b+176, b+144, 83216, 1110000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = float64(1)
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if n != 7 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		e = h
		goto c
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1867(m, b+176, b+128, 82320, 1110072)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if p != 7 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		e = h
		goto c
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn1867(m, b+192, b+112, 82320, 1110144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn1867(m, b+176, b+96, 68192, 1110216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = base.F64_convert_i32_u(base.B2i32(G != 1) | base.F64_ne(T, float64(5)))
c:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn281(m, b+176, l1, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn283(m, b+176, l1, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1867(m, b+224, b+32, 84040, 1110288)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1170(m, b+176, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2288
		return
	}
a:
	return
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(r-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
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
	Fn993(m, b+256, b+144)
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
	Fn1005(m, b+240, b+32, b+16, b)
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
	Fn1867(m, b+272, b+224, 7544, 1254936)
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
	Fn1166(m, b+240, b+208, b+192, b+176, b+160)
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
	Fn1867(m, b+288, b+112, 7544, 1067952)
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
	Fn1166(m, b+240, b+96, b+80, b+64, b+48)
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
func Fn307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(G-(b+208)) < 131073 {
		goto d
	}
	Fn390(m, b+208)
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
	Fn1867(m, b+144, b+80, 70752, 1078896)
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
	Fn1867(m, b+160, b+64, 70624, 1078968)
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
	Fn1166(m, b+144, b+48, b+32, b+16, b)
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
	Fn1867(m, b+144, b+112, 71168, 1078824)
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
	p = 71184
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
	P = Fn1848(m, p, g, q)
	a = m.M
	c = P
	goto b
t:
	c = N
	goto b
u:
	ac = *(*int64)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	ae = *(*int64)(unsafe.Add(a, uint32(i+11)))
	af = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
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
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, p, W, q, X, r, Y, s, t, u, k, g, Z int32
	var aa, ab, e, h, v, ac, w, ad, l, x, y, ae, af, z, A, ag int32
	var B, ah, n, C, D, ai, E, aj, ak, al, am int32
	var f, o, an, ao, F, G, H, I, J, i, K, ap, aq, L, N, O int64
	var P, Q, j, R, S, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	var aI, c, d float64
	T = m.G0
	b = T - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(U-(b+224)) < 131073 {
		goto d
	}
	Fn390(m, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == f {
		goto e
	}
	if o != 7 {
		goto j
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto e
	}
j:
	p = 0
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	q = Fn1738(m, p, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + X
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 329
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(q)
	if base.I32_wrap_i64(o) != 72 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[2]))))
	k = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(Z) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = g + u
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(g)>>4)))) = uint8(t)
	e = g
m:
	h = Y + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	v = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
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
	i = I
f:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	z = af + e
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if i == 0 {
		goto q
	}
	K = i
r:
	*(*int64)(unsafe.Add(a, uint32(z+ae)+16)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	A = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	O = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(O) {
		goto t
	}
	P = O
u:
	j = P
g:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ai + e
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	if j == 0 {
		goto v
	}
	R = j
w:
	*(*int64)(unsafe.Add(a, uint32(E+8)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	Fn591(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
x:
	m.G0 = b + 2272
	return
a:
	return
e:
	Fn1758(m, 42, 68032)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn1867(m, b+192, b+160, 100784, 1285464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1166(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto x
l:
	ab = Fn1760(m, u, t)
	a = m.M
	e = ab
	goto m
b:
	i = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
z:
	i = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
o:
	I = 9221120237041090560
	goto p
h:
	ac = 0
	w = Fn1738(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + ad
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto A
	}
	x = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	y = w
	goto z
A:
	x = 1
	goto B
q:
	K = -2243003720663040
	goto r
c:
	j = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
D:
	j = base.I64_extend_i32_u(D) | -2212217395085312
	goto g
t:
	P = 9221120237041090560
	goto u
i:
	ag = 0
	B = Fn1738(m, ag, 4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	n = B + ah
	Q = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(Q) < 4294967296 {
		goto E
	}
	C = 2
F:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	D = B
	goto D
E:
	C = 1
	goto F
v:
	R = -2243003720663040
	goto w
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, d, s, e, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, f, c int64
	var K, L, N, O, P, Q, R, S, T, U, V, g, h, W, X int64
	i = m.G0
	b = i - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+384)) < 131073 {
		goto b
	}
	Fn390(m, b+384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn1867(m, b+368, b+256, 80136, 1124976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	Fn1867(m, b+352, b+240, 85448, 1125048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	Fn1867(m, b+336, b+224, 82880, 1125120)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn338(m, b+320, b, b+208, b+192, b+176, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	d = Fn1738(m, q, 6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 295
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(d)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn31(m, b+272, b+144, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn1867(m, b+272, b+32, 85448, 1125768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn339(m, l0, b, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
}
func Fn381(m *base.Module, l0 float64) float64 {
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
func Fn386(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30]))) = h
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
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28]))) = h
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	if q == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y<<16+q+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))) = aO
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
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if s == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = aP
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
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if t&65535 != 0 {
		goto A
	}
	ac = 0
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	if u == ac {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, _consts[28])) = aQ
	v = u
C:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = v + r
	b = v
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = t + r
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
	aW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(f+aj+-4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30]))) = f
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	if B == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av<<16+B+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28]))) = aS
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
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if D == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+D+-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = aT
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
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if E&65535 != 0 {
		goto U
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	if F == az {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, _consts[28])) = aU
	G = F
W:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = G + C
	d = G
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = E + C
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
	aX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))<<(uint(aF)%32)+-4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[28]))) = f
	l = H
	goto e
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(am-(b+192)) < 131073 {
		goto g
	}
	Fn390(m, b+192)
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
	aL = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	Fn789(m, l0, b+80, b+64)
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
	N = 63936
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
	Fn401(m, b+2240, b+16)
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
	Fn1160(m, b+176, b+128, b+112)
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
	z = 63744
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
	ar = Fn1848(m, z, n, A)
	a = m.M
	g = ar
	goto d
e:
	g = r
	goto d
D:
	o = C + 4
	p = B + 63748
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
		Fn1739(m, c+32, d)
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
	Fn732(m, c+32, c)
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
	aB = Fn1848(m, N, t, O)
	a = m.M
	f = aB
	goto c
H:
	f = az
	goto c
I:
	aW = *(*int64)(unsafe.Add(a, uint32(v+4)))
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	aY = *(*int64)(unsafe.Add(a, uint32(v+4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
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
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, e, f, s, t, u, v, w, x, y, z, A, g int32
	var B, C, D, E, F, G int32
	var h, i, c, d, H, I, J float64
	var j, k, K, L, N, O, P, Q, R, S, l, T, U, V, n, o int64
	_, _, _ = v, y, z
	p = m.G0
	b = p - 4240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(q-(b+144)) < 131073 {
		goto e
	}
	Fn390(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, _consts[35]))
	i = *(*float64)(unsafe.Add(a, _consts[36]))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto i
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(h, i) != 0 {
		goto c
	}
b:
	P = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1157(m, b+2192, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	u = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if u != 0 {
		d = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		d = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 4240
	return
a:
	return
d:
	v = base.B2i32(33030144 <= uint32(b+2192))
	if 33030144 <= uint32(b+2192) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(w-(b+2192)) < 131073 {
		goto f
	}
	Fn390(m, b+2192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	y = 8
	*(*float64)(unsafe.Add(a, _consts[39])) = d
	z = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = 6
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	g = A + l1
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	T = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn789(m, b+2192, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if 33030144 <= uint32(b+2192) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(C-(b+2192)) < 131073 {
		goto g
	}
	Fn390(m, b+2192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[43])) = I
	*(*int64)(unsafe.Add(a, _consts[44])) = 6
	J = *(*float64)(unsafe.Add(a, _consts[45]))
	if 33030144 <= uint32(b+2192) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(E-(b+2192)) < 131073 {
		goto h
	}
	Fn390(m, b+2192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(2))
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn398(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
c:
	d = float64(0)
	goto d
i:
	e = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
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
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto c
l:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	s = Fn1850(m, b+96, b+80)
	a = m.M
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(t-(b+192)) < 131073 {
		goto c
	}
	Fn390(m, b+192)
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
	Fn616(m, l0, b+16, b)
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
	Fn404(m, b+2240, b+144, b+128)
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
	ad = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn789(m, b+176, b+64, b+48)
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
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(D-(b+2240)) < 131073 {
		goto g
	}
	Fn390(m, b+2240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[39])) = af
	*(*int64)(unsafe.Add(a, _consts[40])) = 6
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2240) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(F-(b+2240)) < 131073 {
		goto h
	}
	Fn390(m, b+2240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	g = H + base.I32_trunc_sat_f64_u(ag)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[46])) = I
	if j == 195 {
		goto l
	}
	h = 5
m:
	*(*int32)(unsafe.Add(a, _consts[44])) = h
	*(*float64)(unsafe.Add(a, _consts[43])) = base.F64_convert_i32_u(g + 4)
	ah = *(*float64)(unsafe.Add(a, _consts[47]))
	if 33030144 <= uint32(b+2240) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(J-(b+2240)) < 131073 {
		goto i
	}
	Fn390(m, b+2240)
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
	Fn398(m, l0, b+32)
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
	Fn405(m, l0, b+96, b+80)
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
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(n-(b+304)) < 131073 {
		goto b
	}
	Fn390(m, b+304)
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = 4679091578768195584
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
	Fn807(m, b+240, b+192, b+176, -2005222134)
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
	F = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1159(m, b+272, b+160, b+144, b+128)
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
	Fn954(m, b+256, b+64, b+48, b+32)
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
	J = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn589(m, b+272, b+112, b+96, b+80)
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
func Fn442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, v, w, o, g, ac, ad, ae, af, e int32
	var ag, x, h, y, ah, f, p, ai, c, z, aj, A, q, ak, al, am int32
	var an, ao, ap, r, aq, ar, as, i, at, B, au, C, D, s, j, av int32
	var aw, ax, ay, k, az, aA, l, E, F, G, aB, aC, aD int32
	var n, aE, aF, H, aG, aH, aI, aJ, aK, I, d, J, K, L, N, aL int64
	var aM, t, aN, aO, aP, aQ, aR, aS, O, P, Q, aT, aU, aV int64
	var R, aW, aX, S, T, U, V, u float64
	W = m.G0
	b = W - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(X-(b+304)) < 131073 {
		goto e
	}
	Fn390(m, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	aE = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	Fn1867(m, b+288, b+176, 64872, 1051744)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	o = v * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(ac) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = g + w
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>4)))) = uint8(ae)
	e = g
h:
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	h = x + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	y = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	base.MemoryFill(m, x+y, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ab+e))) = 0
	R = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = R
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn611(m, b+224, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	f = b + 208
	p = b + 128
	ai = m.G0
	c = ai - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if z == 6 {
		goto i
	}
	if z != 33 {
		goto j
	}
	aj = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(p)))
	q = A + base.I32_trunc_sat_f64_u(aW)
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == aj {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if al != 0 {
		goto l
	}
k:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
b:
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	Fn726(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(N+-1) {
		goto m
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
n:
	B = b + 272
	au = 4
	C = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	s = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(av) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = j + D
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = 7
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(ax)
	k = j
p:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(k)
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aA + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	E = k + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto q
	}
	G = F
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1867(m, b+256, b+96, 328, 1051816)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn816(m, b+224, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	af = Fn1760(m, w, 72)
	a = m.M
	e = af
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(aX))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[53]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ap)>>4) & 1)
	goto f
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
l:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+am)))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn1758(m, 42, 64888)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if N == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	r = b + 112
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(r)))
	V = float64(0)
	i = base.F64_gt(U, V) | base.F64_lt(U, V)
d:
	if i != 0 {
		goto n
	}
	goto c
s:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[0]))
		as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(as != aq)
		goto d
	}
	if t == 4 {
		i = base.F64_ne(u, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
o:
	ay = Fn1760(m, D, 7)
	a = m.M
	k = ay
	goto p
q:
	G = E
	goto r
}
func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	au = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(au^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn843(m, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	w = int32(uint32(c) >> 5)
	x = aa + w&134217472 + w&224
	aI = *(*int64)(unsafe.Add(a, uint32(x)))
	aJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(aJ^-1) == 0 {
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
p:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn1758(m, 42, 3768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 3712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[55]))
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
	U = Fn699(m, b+48)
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
	s = Fn700(m, b+32, b+16, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn488(m *base.Module, l0 int32, l1 int32) {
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
	Fn896(m, a+240, a+160, a+144, a+128)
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
	Fn795(m, a+256, a+112, a+96)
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
	Fn1758(m, 42, 41136)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 5200)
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
	o = 4675884303349972992
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn789(m, a+208, a+48, a+32)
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
	Fn1170(m, a+192, a+16, a)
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
	Fn489(m, a+272, a+80)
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
	Fn489(m, a+256, a+64)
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
func Fn524(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, c, D, d, E, ab, ac, l, f, F, G, H, ad, ae, s int32
	var t, u, v, I, aK, g, n, aL, aM, aN, J, aO, w, K, h, aP int32
	var aQ, aR, aS, aT, L, aU, aV, aW, aX, af, x, N, i, aY, aZ, a0 int32
	var a1, a2, j, o, a3, a4, a5, O, a6, y, P, k, a7, a8, a9, ba int32
	var bb, Q, bc, bd, be, bf, p, ag, q, ah, ai, z, R, S, T, A int32
	var aj, ak, al, bg, bh, am, U, r, an, ao, ap, bi, aq, bj, bk int32
	var bl, e, bm, bn, bo float64
	var bp, bq, ar, V, br, bs, as, at, W, au, X, av, aw, B, ax, ay int64
	var az, bt, bu, bv, aA, Y, bw, bx, aB, aC, Z, aD, aa, aE, aF, C int64
	var aG, aH, aI, by int64
	_, _, _, _, _, _ = aM, aU, aX, a4, bc, bf
	aJ = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = b + base.I32_trunc_sat_f64_u(bl)
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(d) {
		goto h
	}
	s = aJ
	t = 162
	u = 80
	v = 0
b:
	I = s + u
	if uint32(I) < 8193 {
		goto i
	}
	aK = m.G0
	g = aK - 32
	m.G0 = g
	n = I
e:
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	if aL != 0 {
		goto j
	}
	Fn1762(m)
	a = m.M
	goto e
h:
	E = 2
k:
	ab = 1
	ac = E + ab
	if ac < E {
		goto l
	}
	l = ac
m:
	if ab<<(uint(l)%32) < d {
		E = l
		goto k
	}
	f = l & 31
	F = int32(20) << (uint(f) % 32)
	G = base.B2i32(3 < uint32(f))
	H = l | -96
	if 4 <= uint32(f) {
		goto n
	}
	s = 0
	t = H
	u = F
	v = G
	goto b
l:
	l = 2147483647
	goto m
n:
	if 15 < uint32(f) {
		goto o
	}
	e = base.F64_convert_i32_u(int32(5) << (uint(f) % 32))
p:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) != 0 {
		s = base.I32_trunc_sat_f64_s(e)
		t = H
		u = F
		v = G
		goto b
	}
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto r
	}
	ad = 2147483647
s:
	if base.F64_ne(e, e) != 0 {
		goto t
	}
	ae = ad
u:
	s = ae
	t = H
	u = F
	v = G
	goto b
o:
	e = base.F64_convert_i32_s(int32(10) << (uint(f) % 32))
	goto p
r:
	ad = -2147483648
	goto s
t:
	ae = 0
	goto u
a:
	ag = 2147483647
	if uint32(p) < uint32(ag) {
		goto v
	}
	q = ag
w:
	ah = b + q
	*(*uint8)(unsafe.Add(a, uint32(ah)+19)) = uint8(t)
	if d == 0 {
		goto f
	}
	if d == 1 {
		r = 0
		goto x
	}
	ai = 0
	z = ai
	R = ai
	S = 8
	T = q
y:
	A = b + T
	aj = 8
	ak = b + (S + (D + z&-8))
	bm = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(A+aj))) = bm
	al = b + (z + (D + R&-64))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(A+17))) = uint8(bg)
	bn = *(*float64)(unsafe.Add(a, uint32(ak+aj)))
	*(*float64)(unsafe.Add(a, uint32(A+28))) = bn
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	*(*uint8)(unsafe.Add(a, uint32(A+37))) = uint8(bh)
	am = 16
	U = z + 2
	if d&65534 != U {
		z = U
		R = R + am
		S = S + am
		T = T + 40
		goto y
	}
	if d&1 == 0 {
		goto f
	}
	r = U
x:
	an = ah + r*20
	ao = b + D
	ap = r << 3
	bo = *(*float64)(unsafe.Add(a, uint32(ao+8+ap+r&2147483640)))
	*(*float64)(unsafe.Add(a, uint32(an)+8)) = bo
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao+r+ap&-64))))
	*(*uint8)(unsafe.Add(a, uint32(an)+17)) = uint8(bi)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aq)
	if v == aq {
		goto z
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bk = bj | 40
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bk)
z:
	return q
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[56]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	N = af * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(aY) <= uint32(i) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = i + x
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = 254
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(i)>>4)))) = uint8(a1)
	if x == aZ {
		p = i
		goto a
	}
	base.MemoryFill(m, b+i, int32(0), x)
	p = i
	goto a
B:
	p = L
	goto a
C:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bt = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bt) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	aX = Fn1732(m, aW, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = h + w
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = -2
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(h)>>4)))) = uint8(aR)
	if w == 0 {
		L = h
		goto c
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aT+h, aS, w)
	L = h
	goto c
j:
	aM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[60]))
	bq = *(*int64)(unsafe.Add(a, _consts[61]))
	ar = bp + bq
	V = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	br = *(*int64)(unsafe.Add(a, _consts[63]))
	if br < 51 {
		X = V
		goto E
	}
	bs = *(*int64)(unsafe.Add(a, _consts[64]))
	as = bs << 1
	at = 134217728
	if as < at {
		goto F
	}
	W = at
G:
	if V < W {
		goto H
	}
	au = V
I:
	X = au
E:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aw) < uint64(av) {
		goto J
	}
	B = 0
K:
	ax = 1048576
	if uint64(ax) < uint64(B) {
		goto L
	}
	ay = ax
M:
	if uint64(B) < uint64(X) {
		goto N
	}
	az = X
O:
	if ar < az {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, ar)
	a = m.M
P:
	if uint32(n) < 8193 {
		goto Q
	}
	aN = Fn1782(m, n, 0)
	a = m.M
	L = aN
	goto c
F:
	W = as
	goto G
H:
	au = W
	goto I
J:
	B = int64(uint64(av-aw) >> 2)
	goto K
L:
	ay = B
	goto M
N:
	az = ay
	goto O
Q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[56]))))
	aO = Fn1780(m, J)
	a = m.M
	if aO == 0 {
		goto C
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	K = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(aP) <= uint32(h) {
		n = w
		goto e
	}
	goto D
A:
	a2 = m.G0
	j = a2 - 32
	m.G0 = j
	o = x
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a3 != 0 {
		goto R
	}
	Fn1762(m)
	a = m.M
	goto g
S:
	p = Q
	goto a
T:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	by = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(by) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[59]))
	bf = Fn1732(m, be, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = k + y
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = -2
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(k)>>4)))) = uint8(a9)
	if y == 0 {
		Q = k
		goto d
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bb+k, ba, y)
	Q = k
	goto d
R:
	a4 = 0
	bu = *(*int64)(unsafe.Add(a, _consts[60]))
	bv = *(*int64)(unsafe.Add(a, _consts[61]))
	aA = bu + bv
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bw = *(*int64)(unsafe.Add(a, _consts[63]))
	if bw < 51 {
		aa = Y
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, _consts[64]))
	aB = bx << 1
	aC = 134217728
	if aB < aC {
		goto W
	}
	Z = aC
X:
	if Y < Z {
		goto Y
	}
	aD = Y
Z:
	aa = aD
V:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aF) < uint64(aE) {
		goto aa
	}
	C = 0
ab:
	aG = 1048576
	if uint64(aG) < uint64(C) {
		goto ac
	}
	aH = aG
ad:
	if uint64(C) < uint64(aa) {
		goto ae
	}
	aI = aa
af:
	if aA < aI {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, aA)
	a = m.M
ag:
	if uint32(o) < 8193 {
		goto ah
	}
	a5 = Fn1782(m, o, 0)
	a = m.M
	Q = a5
	goto d
W:
	Z = aB
	goto X
Y:
	aD = Z
	goto Z
aa:
	C = int64(uint64(aE-aF) >> 2)
	goto ab
ac:
	aH = C
	goto ad
ae:
	aI = aH
	goto af
ah:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[56]))))
	a6 = Fn1780(m, O)
	a = m.M
	if a6 == 0 {
		goto T
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	P = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(a7) <= uint32(k) {
		o = y
		goto g
	}
	goto U
v:
	q = p
	goto w
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn526(m, l0, b+16, b, l3)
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
	C = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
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
	af = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn830(m, l0, b+32, b+16, b, aN, l4, l5)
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
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if P == aU {
		goto b
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	R = int32(uint32(c) >> 5)
	S = aV + R&134217472 + R&224
	bC = *(*int64)(unsafe.Add(a, uint32(S)))
	bD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(bD^-1) == 0 {
		goto s
	}
r:
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
s:
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aY+Q))))
	if T == 7 {
		goto b
	}
	if T == 246 {
		goto b
	}
	aZ = 7
	a0 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>4)))) = uint8(aZ)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto g
t:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	if ab == bi {
		goto a
	}
	if uint32(c) < uint32(ab) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	ac = int32(uint32(c) >> 5)
	ad = bj + ac&134217472 + ac&224
	bG = *(*int64)(unsafe.Add(a, uint32(ad)))
	bH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[19]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
A:
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = bm + int32(uint32(c)>>4)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 7 {
		goto a
	}
	if af == 246 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, c, u, f, v, w, x, y, g, z, d, h, A, B, i int32
	var j, k, l, C, D, E, F int32
	var e, n, G, H, I, J, K, L, N, O, P, Q, o, R, S, p int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var q, af, ag, ah, ai, r, s float64
	t = m.G0
	b = t - 240
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	n = e & 4294967295
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G&4294967167 == 67 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
e:
	if c != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	if n != 9 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn993(m, b+224, b+128)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(af)
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+f))))
	if w != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	p = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn832(m, b+208, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 6 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ag) != 62544 {
		goto a
	}
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = z + base.I32_trunc_sat_f64_u(ah)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if A == g {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn767(m, l0, b+48, b+32, 1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	m.G0 = b + 240
	return
c:
	Fn1758(m, 42, 30784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn694(m, b+224, b+144)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
b:
	return
a:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn535(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto j
	}
	r = float64(0)
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if E == 7 {
		goto l
	}
	s = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
i:
	if h&33 == 0 {
		l = g
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if j < i {
		goto o
	}
	k = j
p:
	l = k
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn855(m, l0, b+16, b, 1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto d
o:
	k = i
	goto p
j:
	r = float64(1)
	goto k
l:
	s = r
	goto m
}
func Fn552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, f, u, v, w int64
	var x, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int64
	var N int64
	var O, b, P, Q, g, h, R, S, i, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab float64
	d = 0
	O = m.G0
	b = O - 288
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
	e = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if base.I32_wrap_i64(e) != 12 {
		goto e
	}
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ab))+8))
	if h == Q {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	R = Fn699(m, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(R)
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	i = Fn700(m, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if U == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn702(m, l0, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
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
	Fn694(m, b+272, b+192)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	return
g:
	Fn1758(m, 42, 7792)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 3984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn693(m, b+240, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[67]))
	if X != 12 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn843(m, b+272, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn571(m *base.Module, l0 int32, l1 int32) {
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
	W = Fn1863(m, e+16, e)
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
	bN = Fn1753(m, U, ab)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ad = 195
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(ab)%32))+uint32(_consts[2]))))
	A = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bj) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = q + ae
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn879(m, b+80, b+16)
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
	Fn576(m, b+80, b)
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
	bQ = Fn1752(m, U, k)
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
	bx = Fn1760(m, aO, 195)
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
	bl = Fn1760(m, ae, ad)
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
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	P = aP * a3
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if !(uint32(by) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = v + aQ
		bz = *(*int32)(unsafe.Add(a, _consts[5]))
		bA = 195
		*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(v)>>4)))) = uint8(bA)
		w = v
		goto d
	}
	bB = Fn1760(m, aQ, 195)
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
func Fn576(m *base.Module, l0 int32, l1 int32) {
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
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[2]))))
	h = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(N) <= uint32(d) {
		P = Fn1760(m, r, q)
		a = m.M
		i = P
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = d + r
		O = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Q = Fn612(m, b+128, b+112, b+96)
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
	S = Fn612(m, b+80, b+64, b+48)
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
	U = Fn612(m, b+w, b+16, b)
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
func Fn594(m *base.Module, l0 int32, l1 int32) {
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
	Fn896(m, b+240, b+176, b+160, b+144)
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
	Fn714(m, b+224, 72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn663(m)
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
	O = Fn1863(m, b+128, b+112)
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
	Fn587(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
d:
	Fn1758(m, 42, 5200)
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
	Fn789(m, b+256, b+96, b+80)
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
	Fn1170(m, b+304, b+48, b+32)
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
	Fn745(m, l0, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, w, S, T, U, V, n, d, e, x, y, W, z, A, o int32
	var g, X, Y, Z, aa, f, B, C, p, q, h, i, j, ab, D, ac int32
	var E, ad, ae, r, s, F, t, u, G, af, H, ag, I, k, J, l int32
	var v, ah, ai, aj, K, ak, al, L int32
	var am, an, ao float64
	var ap, aq, ar, as, at, au, av, aw, ax, c, N, O, P, ay, Q, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH int64
	R = m.G0
	b = R - 128
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto e
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap&4294967167 != 67 {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 195 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(an)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	W = Fn1760(m, y, 67)
	a = m.M
	f = W
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	h = d + p
	i = 4
	j = d + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	*(*uint16)(unsafe.Add(a, uint32(h+i))) = uint16(ab)
	D = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+D))) = uint16(ac)
	E = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	*(*uint16)(unsafe.Add(a, uint32(h+E))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(ae)
	r = C + i
	if e&-4 != r {
		C = r
		p = p + E
		q = q + i
		goto n
	}
	if B == 0 {
		goto g
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(af)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	ag = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = I + base.I32_trunc_sat_f64_u(ao)
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J < 1 {
		goto p
	}
	l = ag
	v = I
q:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ah) <= uint32(l) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ai) <= uint32(l) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int64)(unsafe.Add(a, uint32(v+aj)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	if Q&4294967167 == 67 {
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn694(m, b+96, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
s:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if aB&4294967167 == 67 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn694(m, b+112, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
t:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn739(m, l0, b+16, b)
	a = m.M
	L = l + 1
	if J != L {
		l = L
		v = v + 8
		goto q
	}
p:
	m.G0 = b + 128
	return
i:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto d
	}
	Fn1758(m, 42, 42720)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 42720)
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
j:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn694(m, b+112, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[56]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if !(uint32(X) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = g + A
		Y = *(*int32)(unsafe.Add(a, _consts[5]))
		Z = 67
		*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
		f = g
		goto f
	}
	aa = Fn1760(m, A, 67)
	a = m.M
	f = aa
	goto f
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	goto c
r:
	if c&4398046511104 != 0 {
		K = b + 112
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, w, P, Q, R, S, n, d, e, x, y, T, z, A, o int32
	var i, U, V, W, X, f, B, C, p, q, j, k, l, Y, D, Z int32
	var E, aa, ab, r, s, F, t, u, G, ac, H, ad, ae, v, af, I int32
	var ag, ah, J, K, g, ai int32
	var aj, ak, al, am, an, h, L, N, c float64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	O = m.G0
	b = O - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao&4294967167 != 67 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S != 195 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ak)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	T = Fn1760(m, y, 67)
	a = m.M
	f = T
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(Y)
	D = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(Z)
	E = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ab)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ac)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
p:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av&4294967167 != 67 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
r:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB
	v = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(al))))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto s
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = am
t:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto a
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto u
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto a
	}
	c = N
u:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
a:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	ai = Fn621(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(ai)
	m.G0 = b + 96
	return
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto c
	}
	Fn1758(m, 42, 31944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 31944)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn694(m, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[56]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if !(uint32(U) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = i + A
		V = *(*int32)(unsafe.Add(a, _consts[5]))
		W = 67
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
		f = i
		goto e
	}
	X = Fn1760(m, A, 67)
	a = m.M
	f = X
	goto e
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn694(m, b+80, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto r
s:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn477(m, b+80, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = an
	goto t
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto a
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, F, G, e, l, H, n, I, J, K, o, L, p, q, N int64
	var O, f, r, s, P, Q, R, S int64
	var T, b, d, t, u, i, g, U, V, W, X, c, Y, v, Z, w int32
	var aa, h, ab, x, ac, y, z, ad, ae, af, A, ag, ah, B, ai, aj int32
	var ak, C, D, al, E, am, an int32
	var ao, ap, aq float64
	j = 0
	T = m.G0
	b = T - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(U) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = g + u
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = 37
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(g)>>4)))) = uint8(W)
	c = g
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = l1
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Z + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa+c)+4)) = 1
	h = d + c
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ao
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	ab = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x == ab {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	y = int32(uint32(c) >> 5)
	z = ac + y&134217472 + y&224
	F = *(*int64)(unsafe.Add(a, uint32(z)))
	G = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(G^-1) == 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(c)>>9)))) = uint8(ae)
b:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + af
	ap = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn1170(m, b+304, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ah
	aq = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn640(m, b+272, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 4506554564870144
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	C = 6
	D = Fn1738(m, aj, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(D)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn1834(m, 1049248, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 1
	p = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn789(m, b+224, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257297565450240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	X = Fn1760(m, u, 37)
	a = m.M
	c = X
	goto d
a:
	return
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, E, F, e, l, G, n, H, I, J, o, K, p, q, L int64
	var N, f, r, s, O, P, Q, R int64
	var S, b, d, t, u, i, g, T, U, V, W, c, X, v, Y, w int32
	var Z, h, aa, x, ab, y, z, ac, ad, ae, A, af, ag, B, ah, ai int32
	var aj, C, ak, D, al, am int32
	var an, ao, ap float64
	j = 0
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(T) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = g + u
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = 37
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(g)>>4)))) = uint8(V)
	c = g
d:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c))) = l1
	v = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Y + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z+c)+4)) = 1
	h = d + c
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = an
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	aa = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x == aa {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	y = int32(uint32(c) >> 5)
	z = ab + y&134217472 + y&224
	E = *(*int64)(unsafe.Add(a, uint32(z)))
	F = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F^-1) == 0 {
		goto b
	}
e:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
b:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + ae
	ao = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn1170(m, b+304, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ag
	ap = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn640(m, b+272, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = 4506692003823616
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	C = Fn1738(m, ai, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 8
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn1834(m, 1049280, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = 1
	p = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn789(m, b+224, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257435004403712
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	W = Fn1760(m, u, 37)
	a = m.M
	c = W
	goto d
a:
	return
}
func Fn644(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[77])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675966766722056192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	if J != 0 {
		goto g
	}
	K = Fn643(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678094321721802752
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn664(m *base.Module) int32 {
	b := m.M
	var s, a, t, u, v, w, x, y, z, A int32
	var d, e, f, g, h, i, j, B, C, k, l, n, o, D, E, p int64
	var q, c, F, G, H, I, r, J, K, L, N, O int64
	s = m.G0
	a = s - 400
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	t = *(*int32)(unsafe.Add(b, _consts[79]))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[79])) = 1
	e = 4678105316838080512
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn797(m, a+384, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	h = 4676094310070878208
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	i = 4678790312582184960
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	Fn498(m, a+320, a+192, a+176, a+160, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 4676096509094133760
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 4678789213070557184
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	D = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn498(m, a+320, a+144, a+128, a+112, 10)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 4678782616000790528
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	H = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn649(m, a+320, a+96, a+80, a+64, a+48, 3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4644477853214179328
	y = Fn665(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(y)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn498(m, a+320, a+32, a+16, a, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = a + 400
	return 57280
a:
	return 0
}
func Fn667(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[82])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675977761838333952
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	if J != 0 {
		goto g
	}
	K = Fn666(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678107515861336064
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn669(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675972264280195072
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J != 0 {
		goto g
	}
	K = Fn668(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678108615372963840
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn678(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675975562815078400
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	if J != 0 {
		goto g
	}
	K = Fn677(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678114112931102720
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[86]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn680(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675970065256939520
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	if J != 0 {
		goto g
	}
	K = Fn679(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678115212442730496
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn682(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675979960861589504
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn646(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn646(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn647(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	if J != 0 {
		goto g
	}
	K = Fn681(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678116311954358272
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn646(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1760(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, V, W, X, Y, Z, k, w, x, y, z, e, l, A, aa, ab int64
	var n, B, C, ac, ad, ae, af, ag, ah int64
	var ai, b, aj, ak, al, D, E, F, o, f, am, an, ao, G, ap, aq int32
	var H, I, J, p, g, ar, as, at, K, au, L, av, q, N, O, aw int32
	var ax, r, ay, az, aA, h, aB, s, P, aC int32
	var Q, c, d, i, j, t, R, S, T, U, u, aD, aE float64
	v = 0
	ai = m.G0
	b = ai - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak != 0 {
		goto i
	}
	al = 1
	D = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	E = 5
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(al)%32))+uint32(_consts[2]))))
	o = D * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(am) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = f + F
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(f)>>4)))) = uint8(E)
	G = f
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	Q = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	i = Q
	e = 0
	j = float64(0)
b:
	t = i
	l = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
e:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(t)))) = l
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(A+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
a:
	m.G0 = b + 144
	return
h:
	Fn1758(m, 42, 2504)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V&4294967167 != 67 {
		goto m
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aq = 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	I = 5
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<(uint(aq)%32))+uint32(_consts[2]))))
	p = H * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(ar) <= uint32(g) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = g + J
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(g)>>4)))) = uint8(I)
	K = g
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	d = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	w = k + -1
	if 3 < uint64(w) {
		i = d
		e = k
		j = c
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		i = d
		e = k
		j = c
		goto b
	case 3:
		goto q
	}
	x = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(x) {
		goto r
	}
	y = x
s:
	t = d
	l = y
	goto e
j:
	ao = Fn1760(m, F, E)
	a = m.M
	G = ao
	goto k
m:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn694(m, b+128, b+80)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto n
	}
c:
	return
o:
	at = Fn1760(m, J, I)
	a = m.M
	K = at
	goto p
q:
	if base.F64_ge(c, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		i = d
		e = 4
		j = c
		goto b
	}
t:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
u:
	t = d
	l = base.I64_extend_i32_u(O) | -2212217395085312
	goto e
r:
	y = 9221120237041090560
	goto s
g:
	au = 0
	L = Fn1738(m, au, 4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	q = L + av
	z = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(c, float64(0))
	if uint64(z) < 4294967296 {
		goto v
	}
	N = 2
w:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	O = L
	goto u
v:
	N = 1
	goto w
f:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57336 {
		goto a
	}
	B = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn807(m, b+128, b+48, b+32, 132808088)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s&-129 == 67 {
		goto a
	}
	if s < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	P = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != P) == P {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn816(m, b+96, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto a
l:
	if A == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	r = b + 64
	n = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if n != 1 {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(r)))
	U = float64(0)
	h = base.F64_gt(T, U) | base.F64_lt(T, U)
d:
	if h == 0 {
		goto a
	}
	goto f
x:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if n&-129 == 67 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[0]))
		aA = *(*int32)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(u))))
		h = base.B2i32(aA != ay)
		goto d
	}
	if n == 4 {
		h = base.F64_ne(u, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
}
func Fn694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, o, f, g, p, q, h, i, r, s, j, k, t, u int64
	var v, w, x, y, z int64
	var A, b, c, B, l, C, D, E, F int32
	var G float64
	d = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 160
	return
d:
	switch c {
	case 0:
		goto e
	default:
	case 5:
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(G)
	if e&4294967295 != 7 {
		goto c
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657935875538157568
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657900691166068736
	goto a
f:
	Fn1758(m, 42, 2536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	switch c + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c == 36 {
		goto i
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	Fn795(m, b+128, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if v&4294967167 != 67 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto a
g:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn703(m, l0, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
h:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	C = Fn1863(m, b+64, b+48)
	a = m.M
	switch C {
	case 0, 2:
		goto k
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657953467724201984
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657971059910246400
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto a
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn694(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	J = Fn699(m, b+112)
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
	L = Fn700(m, b+96, b+80, b+64)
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
	Fn489(m, b+144, b+48)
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
	Fn489(m, b+144, b+32)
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
	x = Fn1863(m, b+16, b)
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
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, w, x, j, y, z, A, B, C, k, l, c, n, D, E, o int64
	var F, G, H, I, J int64
	var K, b, L, N, e, p, O, P, q, Q, r, s, t, f, u, d int32
	var g, R, S, T, v, U, V int32
	var W, X, h float64
	i = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 12 {
		goto e
	}
	N = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(W))+8))
	if p == N {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	O = Fn699(m, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(O)
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	q = Fn700(m, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+p+q<<2)))
	if r != 0 {
		goto f
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 160
	return
e:
	Fn1758(m, 42, 3880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(X))+4))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(s)
	t = -1
	f = r + t
	h = base.F64_convert_i32_s(f)
	if t < f {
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
		goto d
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	g = e + s
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(R) <= uint32(d) {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(d) < uint32(S) {
		goto l
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto g
a:
	return
i:
	u = -1
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn789(m, b+128, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+T+d<<3)))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		v = b + 112
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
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
	d = Fn652(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	Z = Fn661(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
b:
	b = Fn674(m)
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
	case 23:
		goto m
	case 26:
		goto n
	case 27:
		goto o
	case 35:
		goto p
	case 36:
		goto q
	case 37:
		goto r
	case 38:
		goto s
	case 39:
		goto t
	case 40:
		goto u
	case 42:
		goto v
	case 48:
		goto w
	case 49:
		goto x
	case 50:
		goto y
	case 51:
		goto z
	case 67:
		goto A
	}
	X = Fn663(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
z:
	V = Fn688(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
y:
	T = Fn687(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
x:
	R = Fn686(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
w:
	P = Fn685(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
v:
	N = Fn682(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
u:
	K = Fn667(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
t:
	I = Fn678(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
s:
	G = Fn669(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
r:
	E = Fn680(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
q:
	C = Fn644(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
p:
	A = Fn647(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
o:
	y = Fn665(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn683(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn684(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn658(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn672(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
j:
	o = Fn654(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
i:
	l = Fn689(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
A:
	j = Fn650(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn655(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
g:
	f = Fn676(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		ab = a5
		goto n
	}
	a8 = 0
	cc = *(*float64)(unsafe.Add(a, _consts[93]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[94]))
	ac = bb + 2
	H = *(*int32)(unsafe.Add(a, _consts[95]))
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
	bd = Fn1760(m, e, 0)
	a = m.M
	n = bd
a:
	af = 2147483647
	if uint32(n) < uint32(af) {
		goto v
	}
	J = af
w:
	aW = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto f
	}
	bl = 0
	ag = *(*int32)(unsafe.Add(a, _consts[94]))
	if ag == bl {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ah+J, ah+base.I32_trunc_sat_f64_u(aW), ag)
f:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bm = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, _consts[95])) = e
p:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	o = ai + 2
	*(*int32)(unsafe.Add(a, _consts[94])) = o
	cd = *(*float64)(unsafe.Add(a, _consts[96]))
	*(*uint16)(unsafe.Add(a, uint32(ai+(c+base.I32_trunc_sat_f64_u(cd))))) = uint16(ab)
	bo = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = bo + 32
	K = *(*int32)(unsafe.Add(a, _consts[95]))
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
	bq = Fn1760(m, f, 0)
	a = m.M
	p = bq
b:
	am = 2147483647
	if uint32(p) < uint32(am) {
		goto D
	}
	N = am
E:
	aX = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto h
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[94]))
	if an == by {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ao+N, ao+base.I32_trunc_sat_f64_u(aX), an)
h:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bz = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, _consts[95])) = f
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	bA = 0
	ce = *(*float64)(unsafe.Add(a, _consts[96]))
	A = c + base.I32_trunc_sat_f64_u(ce) + o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(A))) = F
	bB = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bB + 32
	if l2 < 1 {
		goto F
	}
	B = l1
G:
	cf = *(*float64)(unsafe.Add(a, _consts[93]))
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
	cg = *(*float64)(unsafe.Add(a, _consts[96]))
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
	ch = *(*float64)(unsafe.Add(a, _consts[96]))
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
	ci = *(*float64)(unsafe.Add(a, _consts[96]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[94]))
	aG = bJ + 4
	P = *(*int32)(unsafe.Add(a, _consts[95]))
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
	bL = Fn1760(m, g, 0)
	a = m.M
	s = bL
c:
	aJ = 2147483647
	if uint32(s) < uint32(aJ) {
		goto Y
	}
	R = aJ
Z:
	aY = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto k
	}
	bT = 0
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	if aK == bT {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aL+R, aL+base.I32_trunc_sat_f64_u(aY), aK)
k:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(R)
	*(*int32)(unsafe.Add(a, _consts[95])) = g
S:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	bV = 0
	cj = *(*float64)(unsafe.Add(a, _consts[96]))
	bW = *(*int32)(unsafe.Add(a, _consts[94]))
	aM = 256
	if aM < d {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj)+bW))) = aN
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aO + 4
	aP = aO + 8
	S = *(*int32)(unsafe.Add(a, _consts[95]))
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
	bZ = Fn1760(m, h, 0)
	a = m.M
	t = bZ
d:
	aS = 2147483647
	if uint32(t) < uint32(aS) {
		goto ai
	}
	U = aS
aj:
	aZ = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto m
	}
	b7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[94]))
	if aT == b7 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aU+U, aU+base.I32_trunc_sat_f64_u(aZ), aT)
m:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	b8 = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[95])) = h
ac:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	b9 = 0
	ck = *(*float64)(unsafe.Add(a, _consts[96]))
	ca = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck)+ca))) = C
	cb = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cb + 4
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
	bc = Fn1747(m, u)
	a = m.M
	ad = bc
	goto s
q:
	u = base.F64_convert_i32_s(H)
	goto r
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[56]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	I = ae * 12
	i = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(be) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = i + y
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = 254
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(i)>>4)))) = uint8(bh)
	if y == bf {
		n = i
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bj+i, bi, y)
	n = i
	goto a
am:
	bk = Fn1760(m, y, 0)
	a = m.M
	n = bk
	goto a
v:
	J = n
	goto w
g:
	bp = Fn1747(m, v)
	a = m.M
	ak = bp
	goto A
y:
	v = base.F64_convert_i32_s(K)
	goto z
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[56]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[2]))))
	L = al * 12
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(br) <= uint32(j) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = j + z
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(j)>>4)))) = uint8(bu)
	if z == bs {
		p = j
		goto b
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bw+j, bv, z)
	p = j
	goto b
an:
	bx = Fn1760(m, z, 0)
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
	bK = Fn1747(m, w)
	a = m.M
	aH = bK
	goto V
T:
	w = base.F64_convert_i32_s(P)
	goto U
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[56]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[2]))))
	Q = aI * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(bM) <= uint32(k) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = k + D
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	bP = 254
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(k)>>4)))) = uint8(bP)
	if D == bN {
		s = k
		goto c
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bR+k, bQ, D)
	s = k
	goto c
ao:
	bS = Fn1760(m, D, 0)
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
	bY = Fn1747(m, x)
	a = m.M
	aQ = bY
	goto af
ad:
	x = base.F64_convert_i32_s(S)
	goto ae
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[56]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[2]))))
	T = aR * 12
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(b0) <= uint32(l) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = l + E
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = 254
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(l)>>4)))) = uint8(b3)
	if E == b1 {
		t = l
		goto d
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b5+l, b4, E)
	t = l
	goto d
ap:
	b6 = Fn1760(m, E, 0)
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
func Fn771(m *base.Module, l0 int32) {
	a := m.M
	var O, i, j, w, P, e, c, x, t, n, b, q, Q, R, o, y int32
	var k, S, T, z, U, V, A, W, X, B, p, C, f, g, l, D int32
	var r, u, Y, E, Z int32
	var aa, ab, F, d, G, s, H, h, I, v, J float64
	var K, L, N int64
	_ = Z
	O = m.G0
	i = O - 32
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1 <= j {
		goto c
	}
	J = float64(0)
	E = 0
d:
	*(*int64)(unsafe.Add(a, _consts[99])) = 2
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[100])) = J
	*(*int32)(unsafe.Add(a, _consts[101])) = E
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	m.G0 = i + 32
	return
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, _consts[102]))
	e = P + base.I32_trunc_sat_f64_u(aa)
	ab = *(*float64)(unsafe.Add(a, _consts[103]))
	F = float64(0)
	d = F
	c = w
	x = w
	G = F
e:
	t = x
	s = G
f:
	n = t << 1
	b = t + 3
g:
	q = base.F64_eq(ab, float64(0))
	if q != 0 {
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+4))))
	o = Q
i:
	if o != 92 {
		goto j
	}
	y = b + 2
	if b+-1 < j {
		n = n + 4
		b = y
		goto g
	}
	v = d
	r = c
	u = y
b:
	if r < 32767 {
		J = v
		E = r
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = K
	L = 4665465331165167616
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = L
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	Fn749(m, u, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.F64_eq(s, float64(0)) != 0 {
		goto l
	}
	if o == 93 {
		goto m
	}
	H = s
n:
	I = H
o:
	D = b + -2
	if D < j {
		t = D
		s = I
		goto f
	}
	v = d
	r = c
	u = b
	goto b
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+1))))
	o = R
	goto i
l:
	if o == 91 {
		I = float64(1)
		goto o
	}
	if o != 40 {
		goto p
	}
	k = b + -2
	if j <= k {
		goto q
	}
	if q != 0 {
		goto r
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+6))))
	z = S
s:
	if z == 63 {
		goto t
	}
q:
	h = d
	f = c + 1
	g = k
	l = b
a:
	if g < j {
		d = h
		c = f
		x = g
		G = s
		goto e
	}
	v = h
	r = f
	u = l
	goto b
m:
	H = float64(0)
	goto n
p:
	h = d
	f = c
	g = b + -2
	l = b
	goto a
t:
	if j <= b+-1 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if q != 0 {
		goto u
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+8))))
	A = U
v:
	if A != 60 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if j <= b {
		C = b
		goto w
	}
	if q != 0 {
		goto x
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+10))))
	B = W
y:
	p = B & 65535
	if p == 33 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	if p == 61 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	C = p
w:
	h = float64(1)
	f = c + 1
	g = k
	l = C
	goto a
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+2))))
	z = T
	goto s
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+3))))
	A = V
	goto v
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+4))))
	B = X
	goto y
k:
	return
}
func Fn790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, d, G, H, q, h, r, I, i, j, s, t, g, n, u int32
	var v, o, w, x, y, p, J, K int32
	var L, N, k, e, c, z, O, f, A, B, l float64
	var C, D, P, Q, E, R, S int64
	F = m.G0
	b = F - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(L))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
a:
	m.G0 = b + 96
	return
i:
	if 11 < uint32(d+-80) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = q + base.I32_trunc_sat_f64_u(N)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != -1 {
		p = r
		goto d
	}
	k = float64(0)
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(q+(I-i)+-4)))
	if j < 0 {
		c = k
		goto b
	}
	if 83 <= uint32(d) {
		goto k
	}
	g = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		c = k
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
m:
	if o < 0 {
		c = k
		goto b
	}
	w = o
n:
	c = base.F64_convert_i32_u(w)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
	goto a
j:
	C = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn789(m, b+80, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(E) == 1 {
		f = z
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn477(m, b+80, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = O
o:
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 1 {
		goto h
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = f
		goto p
	}
	B = base.F64_trunc(f)
	if base.F64_eq(B, float64(0)) != 0 {
		goto h
	}
	l = B
p:
	if base.F64_le(l, float64(0)) == 0 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	if !(85 <= uint32(d)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto c
	}
	if d == 90 {
		goto r
	}
	s = 8
s:
	if d == 89 {
		goto t
	}
	t = s
u:
	g = t
	goto c
r:
	s = 4
	goto s
t:
	t = 2
	goto u
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	u = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	v = u
y:
	o = v
	goto m
l:
	if n*g+i <= j {
		w = n
		goto n
	}
	c = k
	goto b
v:
	u = -2147483648
	goto w
x:
	v = 0
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	x = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	y = x
C:
	p = y
	goto d
z:
	x = -2147483648
	goto A
B:
	y = 0
	goto C
g:
	return
q:
	if base.F64_gt(l, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn812(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	A = 195
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	p = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(ah) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = h + B
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(A)
	c = h
f:
	i = b + c
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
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
		J = 32776
		goto i
	}
	e = q
	j = 0
j:
	D = b + j
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(ak)
	E = e + 1
	if E < e {
		goto k
	}
	F = E
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[107]))))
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
	J = j + 32778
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
	s = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[108])))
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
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
		ad = 32792
		goto C
	}
	f = w
	o = 0
D:
	X = b + o
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(ap)
	Y = f + 1
	if Y < f {
		goto E
	}
	Z = Y
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[111]))))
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
	ad = o + 32794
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
	Fn1758(m, 42, 32712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = Fn1760(m, B, A)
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
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, e, l, g, n, P, h, o, Q, R, S, p, T, q int32
	var r, s, t, u, v, w, U, x, y, z, A, B, V, C, D, E int32
	var F, i int32
	var W, c, G, j, H, d float64
	var X, Y, I, J, Z, aa, ab, ac, K, ad, ae, af, k, ag, L, ah int64
	var ai, N int64
	O = m.G0
	b = O - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(W)
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f+l)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn1842(m, b+208, l, b+128)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n != 0 {
		goto d
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn707(m, b+208, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = g
b:
	m.G0 = b + 224
	return i
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = h * 3
	if g<<2+4 <= o {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1043(m, b+208, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f+S)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(h << (uint(base.B2i32(o < p<<3)) % 32))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn707(m, b+192, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = p + -1
		goto b
	}
a:
	return 0
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	q = h + -1
	c = *(*float64)(unsafe.Add(a, uint32(b+208)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	t = f + n
	u = s & q
	v = 2
	w = t + u<<(uint(v)%32)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(U+1) < uint32(v) {
		C = w
		goto i
	}
	x = u
j:
	y = 1
	z = (x + y) & q
	A = 2
	B = t + z<<(uint(A)%32)
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(A) <= uint32(V+y) {
		x = z
		goto j
	}
	C = B
i:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn1860(m, b+208, b+96, b+80)
	a = m.M
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(d)
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	i = g
	goto b
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto l
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	H = j
n:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
l:
	s = r
	goto h
m:
	H = base.F64_add(j, G)
	goto n
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto o
	}
	D = 2147483647
p:
	if base.F64_ne(d, d) != 0 {
		goto q
	}
	E = D
r:
	F = E
	goto k
o:
	D = -2147483648
	goto p
q:
	E = 0
	goto r
}
func Fn848(m *base.Module, l0 int32) {
	a := m.M
	var k, D, b, d, l, E, F, n, o, G, p, q, H, e, f, r int32
	var I, J, K, L, s, t, N, O, u, v, P, w, x, Q, g, R int32
	var S, T, U, V, i, W, X, y, Y, Z, aa, ab int32
	var z, ac, ad, j, ae, af, ag, ah, ai, aj, ak, al, am, an, c, A int64
	var B, h, ao, ap, aq, ar, C int64
	var as, at, au float64
	_, _, _, _ = E, J, N, T
	k = 0
	z = 0
	D = m.G0
	b = D - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[112]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[115]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[114])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[112])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = H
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
	ac = *(*int64)(unsafe.Add(a, _consts[116]))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[116])) = ad
	Fn1743(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = ac
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[113]))
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[114])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[112])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	as = *(*float64)(unsafe.Add(a, _consts[117]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[118])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn592(m, b+144, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	if j != 6 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = d + base.I32_trunc_sat_f64_u(at)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+34)))
	if W&255 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if X&255 != 2 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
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
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn1166(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	au = *(*float64)(unsafe.Add(a, _consts[117]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))))
	if Z != 0 {
		goto k
	}
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn945(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ag = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn590(m, b+112, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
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
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if base.I32_trunc_sat_f64_u(ap) != 57312 {
		goto b
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4678109714884591616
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
	Fn987(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[2]))))
	h = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(ad) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = d + t
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = 72
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(d)>>4)))) = uint8(af)
	c = d
e:
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1842(m, w, c, b+208)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn1842(m, w, c, b+192)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[2]))))
	i = y * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(aj) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = f + z
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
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
	q = 4644477853214179328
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
	Fn807(m, b+288, b+176, b+160, 132808088)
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
	Fn816(m, b+224, b+144, b+128)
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
	Fn1703(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto c
	}
a:
	return
d:
	ag = Fn1760(m, t, 72)
	a = m.M
	c = ag
	goto e
f:
	al = Fn1760(m, z, x)
	a = m.M
	g = al
	goto g
h:
	C = A
	goto i
}
func Fn868(m *base.Module, l0 int32, l1 int32) {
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
	h = 33731128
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
	ag = Fn1863(m, b+16, b)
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
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+ah)))
	ai = base.B2i32(bf == bd)
k:
	if ai == 0 {
		goto a
	}
l:
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == 2 {
		goto m
	}
	ak = 28012
n:
	if l1 == 1 {
		goto o
	}
	al = ak
p:
	if l1 != 0 {
		goto q
	}
	z = 25620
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
	*(*int32)(unsafe.Add(a, _consts[123])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[18]))
	if bi != 0 {
		goto u
	}
	Fn1762(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 33731144
		goto c
	case 1:
		goto v
	default:
	}
	h = 33731176
	goto c
v:
	h = 33731160
	goto c
a:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 64
	return
m:
	ak = 27108
	goto n
o:
	al = 26428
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
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	N = at + z
	O = as
	au = as
z:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[123]))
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
	*(*int32)(unsafe.Add(a, _consts[123])) = S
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
	*(*int32)(unsafe.Add(a, _consts[123])) = W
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
	*(*int32)(unsafe.Add(a, _consts[123])) = aJ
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
	*(*int64)(unsafe.Add(a, _consts[124])) = 195
	*(*float64)(unsafe.Add(a, _consts[125])) = y
	u = 33732000
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[56]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[2]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[59]))
	bu = Fn1732(m, bt, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = -2
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(d)>>4)))) = uint8(bo)
	if o == 0 {
		G = d
		goto e
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bq+d, bp, o)
	G = d
	goto e
u:
	bj = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[60]))
	bR = *(*int64)(unsafe.Add(a, _consts[61]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bS = *(*int64)(unsafe.Add(a, _consts[63]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[64]))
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
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn1782(m, j, 0)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	bl = Fn1780(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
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
	bA = *(*int32)(unsafe.Add(a, _consts[18]))
	if bA != 0 {
		goto Y
	}
	Fn1762(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[59]))
	bM = Fn1732(m, bL, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(g)>>4)))) = uint8(bG)
	if q == 0 {
		K = g
		goto f
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bI+g, bH, q)
	K = g
	goto f
Y:
	bB = 0
	bV = *(*int64)(unsafe.Add(a, _consts[60]))
	bW = *(*int64)(unsafe.Add(a, _consts[61]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bX = *(*int64)(unsafe.Add(a, _consts[63]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[64]))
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
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn1782(m, k, 0)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	bD = Fn1780(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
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
	bO = Fn1747(m, n)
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
	*(*int64)(unsafe.Add(a, _consts[126])) = 195
	*(*float64)(unsafe.Add(a, _consts[127])) = y
	u = 33732012
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[128])) = 195
	*(*float64)(unsafe.Add(a, _consts[129])) = y
	u = 33732008
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[130])) = 195
	*(*float64)(unsafe.Add(a, _consts[131])) = y
	u = 33732004
	goto d
}
func Fn885(m *base.Module, l0 float64) float64 {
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
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn477(m, b+16, b)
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
	Fn1758(m, 45, 37232)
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
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	if aB != 0 {
		goto r
	}
	Fn1762(m)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[56]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	x = R * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(aL) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = p + S
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(p)>>4)))) = uint8(aN)
	l = p
	goto b
D:
	l = Q
	goto b
E:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	a9 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a9) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	aK = Fn1732(m, aJ, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = o + P
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(o)>>4)))) = uint8(O)
	Q = o
	goto f
r:
	aC = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[60]))
	a6 = *(*int64)(unsafe.Add(a, _consts[61]))
	af = a5 + a6
	D = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	a7 = *(*int64)(unsafe.Add(a, _consts[63]))
	if a7 < 51 {
		F = D
		goto G
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[64]))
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
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, af)
	a = m.M
R:
	if uint32(j) < 8193 {
		goto S
	}
	aD = Fn1782(m, j, O)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	aE = Fn1780(m, v)
	a = m.M
	if aE == 0 {
		goto E
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	w = v * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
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
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	if aP != 0 {
		goto T
	}
	Fn1762(m)
	a = m.M
	goto g
U:
	l = V
	goto b
V:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	be = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(be) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[59]))
	aY = Fn1732(m, aX, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = q + U
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(q)>>4)))) = uint8(T)
	V = q
	goto h
T:
	aQ = 0
	ba = *(*int64)(unsafe.Add(a, _consts[60]))
	bb = *(*int64)(unsafe.Add(a, _consts[61]))
	ao = ba + bb
	G = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bc = *(*int64)(unsafe.Add(a, _consts[63]))
	if bc < 51 {
		I = G
		goto X
	}
	bd = *(*int64)(unsafe.Add(a, _consts[64]))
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
	at = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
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
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, ao)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	aR = Fn1782(m, k, T)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[56]))))
	aS = Fn1780(m, y)
	a = m.M
	if aS == 0 {
		goto V
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[2]))))
	z = y * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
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
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn789(m, b+64, b+16, b)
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
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, C, l, c, n, D, E, o, p, q, F, G, H, r, s int64
	var I, J, K, L int64
	var N, b, O, t, P, f, g, Q, R, S, u, v, w, x, h, d int32
	var T, U, V, e, i, y, z, A, W, X, Y int32
	var Z, B float64
	j = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != O {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(t)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn515(m, b+128, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + t
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Q) < 3 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 < uint32(R) {
		goto e
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	v = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	w = 7
	x = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	h = v * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(T) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = d + x
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(d)>>4)))) = uint8(w)
	e = d
g:
	i = f + e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 281474976841728
	y = e + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	B = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	o = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn810(m, b+176, b+80, b+64, b+48, 344506837)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn810(m, b+176, b+32, b+16, b, 931225541)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 224
	return
c:
	Fn1758(m, 42, 40456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+S)+16))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		u = b + 208
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
f:
	V = Fn1760(m, x, w)
	a = m.M
	e = V
	goto g
h:
	A = y
	goto i
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[2]))))
	af = bo * 12
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cu) <= uint32(D) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = D + bp
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if b5 != 0 {
		goto N
	}
	Fn1762(m)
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
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	if bU != 0 {
		goto O
	}
	Fn1762(m)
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
	b3 = Fn1732(m, b2, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = y + a6
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1781(m, aj)
	a = m.M
ad:
	if uint32(n) < 8193 {
		goto ae
	}
	bW = Fn1782(m, n, a5)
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
	bX = Fn1780(m, W)
	a = m.M
	if bX == 0 {
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	X = W * 12
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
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
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	aa = bc * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(cf) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = A + bd
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ce = Fn1732(m, cd, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = z + ba
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1781(m, as)
	a = m.M
aC:
	if uint32(o) < 8193 {
		goto aD
	}
	b7 = Fn1782(m, o, a9)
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
	b8 = Fn1780(m, Y)
	a = m.M
	if b8 == 0 {
		goto ap
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	Z = Y * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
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
	cj = *(*int32)(unsafe.Add(a, _consts[18]))
	if cj != 0 {
		goto aE
	}
	Fn1762(m)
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
	cs = Fn1732(m, cr, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = B + bf
	co = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1781(m, aB)
	a = m.M
aT:
	if uint32(p) < 8193 {
		goto aU
	}
	cl = Fn1782(m, p, be)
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
	cm = Fn1780(m, ab)
	a = m.M
	if cm == 0 {
		goto aG
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[2]))))
	ac = ab * 12
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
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
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	if cy != 0 {
		goto aV
	}
	Fn1762(m)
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
	cH = Fn1732(m, cG, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = E + br
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1781(m, aK)
	a = m.M
ba:
	if uint32(q) < 8193 {
		goto bb
	}
	cA = Fn1782(m, q, bq)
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
	cB = Fn1780(m, ag)
	a = m.M
	if cB == 0 {
		goto aX
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	ah = ag * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(cC) <= uint32(E) {
		q = br
		goto n
	}
	goto aY
I:
	bv = b
	goto J
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, i, j, n, k, l, e, K, L, N, r, O, P, Q, s int32
	var t, R, S, u, v, w, x, y, T, z, A int32
	var U, V, B, C, o, p, D, q, f float64
	var W, c, E, X, Y, d, F, g, G, Z, h, H, I int64
	_, _ = R, S
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = Fn1863(m, b+16, b)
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
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn1863(m, b+80, b+64)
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1053(m, b+112, b+16, b)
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
	Fn789(m, b+128, b+48, b+32)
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
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(t-(b+176)) < 131073 {
		goto d
	}
	Fn390(m, b+176)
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
	Fn789(m, b+160, b+16, b)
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
	Fn584(m, b+160, b+96, b+80)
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
	Fn789(m, b+160, b+128, b+112)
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn789(m, b+160, b+64, b+48)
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
	Fn1040(m, b+160, b+32, c)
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
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn390(m, b+304)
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
	Fn633(m, l0, b+176, b+160, b+144)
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
	y = Fn1732(m, x, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn1867(m, b+288, b+128, 103672, 1286832)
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
	Fn1158(m, b+240, b+112, b+96, b+80)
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
	Fn599(m, l0, b+224, b+208, b+192)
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
	if 1274 <= uint32(j) {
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
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[132])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, g, o, h, d, p, q, r, e, s int32
	var f, i, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, c float64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(k-(b+192)) < 131073 {
		goto c
	}
	Fn390(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 1 {
		goto g
	}
	g = base.I32_wrap_i64(i)
	if g == 72 {
		goto h
	}
	if g != 0 {
		goto i
	}
	Fn1758(m, 42, 103520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn1758(m, 42, 103520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2240
	return
g:
	if i == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn794(m, b+160, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = b + 160
	goto b
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn794(m, b+176, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b + 176
	goto b
h:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_u(c)
k:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1834(m, base.I32_trunc_sat_f64_u(U), d, b+48)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	e = b + 176
	goto b
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto l
	}
	h = 0
m:
	d = h
	goto k
l:
	h = -1
	goto m
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn794(m, b+160, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, f, g, u int32
	var v, w, d, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, L, N, c int64
	var O, P, Q, R int64
	var S float64
	_ = y
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(i-(b+224)) < 131073 {
		goto c
	}
	Fn390(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -53 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn1867(m, b+208, b+112, 4208, 1287264)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if r == 6 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1169(m, b+192, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
b:
	m.G0 = b + 2336
	return
a:
	return
j:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	y = Fn1732(m, x, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn937(m, l0, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn936(m, l0, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn935(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn932(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = base.I32_trunc_sat_f64_u(S)
	g = *(*int32)(unsafe.Add(a, uint32(t+f)))
	if 1274 <= uint32(g) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[132])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+192, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn390(m, b+288)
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
	Fn1098(m, l0, b+192, b+176, b+160)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn1867(m, b+272, b+144, 103688, 1287336)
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
	Fn1165(m, b+256, b+128, b+112, b+96, b+80)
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
	Fn999(m, l0, b+240, b+224, b+208)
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
	if 1274 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[132])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn390(m, b+240)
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
	Fn577(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1867(m, b+224, b+128, 103728, 1287696)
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
	Fn1158(m, b+208, b+112, b+96, b+80)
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
	Fn996(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1274 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[132])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, c, I, J, K, L int64
	var N, O int64
	var P float64
	_ = w
	i = m.G0
	b = i - 2320
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+208)) < 131073 {
		goto c
	}
	Fn390(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 72 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn1867(m, b+192, b+112, 103800, 1288200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if p == 6 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn1169(m, b+176, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
b:
	m.G0 = b + 2320
	return
a:
	return
f:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	Fn914(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn965(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn900(m, l0, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	g = base.I32_trunc_sat_f64_u(P)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1274 <= uint32(h) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[132])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+176, base.I64_extend_i32_u(g), b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(i-(b+272)) < 131073 {
		goto c
	}
	Fn390(m, b+272)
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
	Fn1867(m, b+256, b+128, 103816, 1288344)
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
	Fn1158(m, b+240, b+112, b+96, b+80)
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
	x = Fn1732(m, w, 33561788, d)
	a = m.M
	Fn983(m)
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
	Fn553(m, l0, b+224, b+208)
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
	Fn698(m, l0, b+192, b+176)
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
	Fn735(m, l0, b+160, b+144)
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
	if 1274 <= uint32(g) {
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
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[132])))
	m.T0[t].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn390(m, b+240)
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
	Fn631(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1867(m, b+224, b+128, 103832, 1288416)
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
	Fn1158(m, b+208, b+112, b+96, b+80)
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
	Fn998(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1274 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[132])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn390(m, b+304)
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
	Fn877(m, l0, b+176, b+160, b+144)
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
	y = Fn1732(m, x, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn1867(m, b+288, b+128, 103848, 1288488)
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
	Fn1158(m, b+240, b+112, b+96, b+80)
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
	Fn834(m, l0, b+224, b+208, b+192)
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
	if 1274 <= uint32(j) {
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
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[132])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1194(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1195(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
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
	q = Fn1738(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = Fn1738(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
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
	w = Fn1738(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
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
	z = Fn1738(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1195(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	m.G0 = b + 96
	return
n:
	Fn1758(m, 42, 0)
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
	q = Fn1738(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = Fn1738(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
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
	w = Fn1738(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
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
	z = Fn1738(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, h, D, i, j, k, l, E, n, o, p, q, r, F, s int32
	var t, G, u, H, v, w, x, I, y, J, d, z, K, g int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, A int64
	var b, B, ab, ac, e, f, ad, ae, af, ag int64
	var ah float64
	C = m.G0
	c = C - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
		L = int64(*(*int32)(unsafe.Add(a, uint32(i))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
		N = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
	case 3:
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = (E + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
		Q = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 4:
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 4
		O = int64(*(*int32)(unsafe.Add(a, uint32(k))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
	case 5:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		P = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
	case 6:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*int16)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 7:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*uint16)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 8:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*int8)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 9:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		U = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 10:
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		s = (F + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 8
		V = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 11:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 12:
		G = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = (G + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 8
		X = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 13:
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		v = (H + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 8
		Y = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 14:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		Z = int64(*(*int32)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 15:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 16:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ah = *(*float64)(unsafe.Add(a, uint32(y)))
		J = m.G0
		d = J - 16
		m.G0 = d
		A = base.I64_reinterpret_f64(ah)
		b = A & 9223372036854775807
		if 9214364837600034815 < uint64(b+-4503599627370496) {
			if uint64(b) < 9218868437227405312 {
				if base.B2i32(b == 0) == 0 {
					z = base.I32_wrap_i64(base.I64_clz(b))
					Fn1925(m, d, b, 0, z+49)
					a = m.M
					ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
					ac = *(*int64)(unsafe.Add(a, uint32(d)))
					e = base.I64_extend_i32_u(15361-(z+117)&127)<<48 | (ab ^ 281474976710656)
					f = ac
				} else {
					B = 0
					e = B
					f = B
				}
			} else {
				e = int64(uint64(b)>>4) | 9223090561878065152
				f = b << 60
			}
		} else {
			e = int64(uint64(b)>>4) + 4323455642275676160
			f = b << 60
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e | A&int64(-9223372036854775807-1)
		m.G0 = d + 16
		ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 17:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		g = (K + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = g + 16
		af = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
		ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	default:
	}
	m.G0 = c + 16
	return
}
func Fn1752(m *base.Module, l0 float64, l1 int32) float64 {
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
	bu = *(*float64)(unsafe.Add(a, _consts[133]))
	if base.F64_ge(l0, bu) == aC {
		goto h
	}
	aE = 0
	bv = *(*float64)(unsafe.Add(a, _consts[135]))
	if base.F64_lt(l0, bv) == aE {
		goto h
	}
	if l1 == 0 {
		goto j
	}
	aF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
j:
	bw = *(*float64)(unsafe.Add(a, _consts[140]))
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
	S = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < S {
		h = S
		goto b
	}
	z = 1
	o = Fn1708(m, 33561726)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = z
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
	A = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aI == 47 {
		goto l
	}
	U = 33561493
m:
	if A != 0 {
		goto n
	}
	W = 33561501
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = c + 16
	aK = Fn1723(m, X, 1024, U, c)
	a = m.M
	p = Fn1130(m, X, 33561703)
	a = m.M
	if p == 0 {
		goto e
	}
	Y = 4
	aL = Fn1724(m, c+12, 1, Y, p)
	a = m.M
	if aL != Y {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 1718180436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
p:
	aQ = Fn1149(m, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[134]))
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
	Fn1725(m, P, Z, b+72, b+76, Z, b+80)
	a = m.M
	bB = int64(*(*int32)(unsafe.Add(a, uint32(C)+36)))
	aS = Fn1726(m, P+bB, C)
	a = m.M
	if -1 < aS {
		aa = C
		goto s
	}
r:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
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
	ae = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < ae {
		j = ae
		goto c
	}
	E = 1
	s = Fn1708(m, 33561726)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = E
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
	F = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aZ == 47 {
		goto w
	}
	ag = 33561493
x:
	if F != 0 {
		goto y
	}
	ai = 33561501
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a1 = Fn1723(m, aj, 1024, ag, d)
	a = m.M
	t = Fn1130(m, aj, 33561703)
	a = m.M
	if t == 0 {
		goto f
	}
	ak = 4
	a2 = Fn1724(m, d+12, 1, ak, t)
	a = m.M
	if a2 != ak {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
A:
	a7 = Fn1149(m, t)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[134]))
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
	Fn1725(m, Q, al, b+72, b+76, al, b+80)
	a = m.M
	bC = int64(*(*int32)(unsafe.Add(a, uint32(H)+36)))
	a9 = Fn1726(m, Q+bC, H)
	a = m.M
	if -1 < a9 {
		am = H
		goto C
	}
B:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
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
	*(*float64)(unsafe.Add(a, _consts[133])) = y
	*(*float64)(unsafe.Add(a, _consts[140])) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[139])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[138])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[137])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[136])) = bG
	*(*float64)(unsafe.Add(a, _consts[135])) = base.F64_add(y, float64(3.6e+06))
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
	D = 33562119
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
	U = 33561477
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aJ != 0 {
		goto K
	}
	V = 33561501
L:
	W = V
	goto o
K:
	V = A
	goto L
e:
	aN = Fn364(m, g, 44)
	a = m.M
	if aN != 0 {
		B = 0
		goto M
	}
	aO = Fn364(m, g, 47)
	a = m.M
	B = base.B2i32(aO == 0)
M:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = B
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
	ag = 33561477
	goto x
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a0 != 0 {
		goto N
	}
	ah = 33561501
O:
	ai = ah
	goto z
N:
	ah = F
	goto O
f:
	a4 = Fn364(m, i, 44)
	a = m.M
	if a4 != 0 {
		G = 0
		goto P
	}
	a5 = Fn364(m, i, 47)
	a = m.M
	G = base.B2i32(a5 == 0)
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = G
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
	an = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < an {
		l = an
		goto d
	}
	I = 1
	u = Fn1708(m, 33561726)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = I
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
	J = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf == 47 {
		goto R
	}
	ap = 33561493
S:
	if J != 0 {
		goto T
	}
	ar = 33561501
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bh = Fn1723(m, as, 1024, ap, e)
	a = m.M
	v = Fn1130(m, as, 33561703)
	a = m.M
	if v == 0 {
		goto g
	}
	at = 4
	bi = Fn1724(m, e+12, 1, at, v)
	a = m.M
	if bi != at {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bj != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
V:
	bn = Fn1149(m, v)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[134]))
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
	Fn1725(m, R, au, b+72, b+76, au, b+80)
	a = m.M
	bL = int64(*(*int32)(unsafe.Add(a, uint32(L)+36)))
	bp = Fn1726(m, R+bL, L)
	a = m.M
	if -1 < bp {
		av = L
		goto Y
	}
X:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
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
	N = 33562119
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
	ap = 33561477
	goto S
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bg != 0 {
		goto ah
	}
	aq = 33561501
ai:
	ar = aq
	goto U
ah:
	aq = J
	goto ai
g:
	bk = Fn364(m, k, 44)
	a = m.M
	if bk != 0 {
		K = 0
		goto aj
	}
	bl = Fn364(m, k, 47)
	a = m.M
	K = base.B2i32(bl == 0)
aj:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = K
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
func Fn1753(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var aT, b, aU, aV, aW, d, ae, D, v, aX, af, l, E, aY, ag, aZ int32
	var ah, ai, aj, a0, w, ak, a1, a2, a3, a4, F, a5, a6, a7, n, G int32
	var al, a8, a9, am, ba, bb, e, an, H, x, bc, ao, o, I, bd, ap int32
	var be, aq, ar, as, bf, y, at, bg, bh, bi, bj, J, bk, bl, bm, p int32
	var K, au, bn, bo, av, bp, bq, br, f, aw, L, z, bs, ax, q, N int32
	var bt, ay, bu, az, aA, aB, bv, A, aC, bw, bx, by, bz, O, bA, bB int32
	var bC, r, P, aD, bD, bE, aE, bF, bG, g, aF, Q, B, bH, aG, s int32
	var R, bI, aH, bJ, aI, aJ, aK, bK, C, aL, bL, bM, bN, bO, S, bP int32
	var bQ, bR, t, T, aM, bS, bT, aN, bU, bV, j, bW, bX, bY, bZ, k int32
	var b0, b1, b2 int32
	var b3, b4, b5, b6, aO, U, V, u, aP, W, X, c, h, Y, Z, aQ float64
	var aR, aS, i float64
	var aa, b7, ab, b8, ac, b9, ad, ca int64
	_, _, _, _, _, _, _, _, _ = a0, a6, bf, bl, bq, bv, bB, bK, bQ
	aT = m.G0
	b = aT - 64
	m.G0 = b
	if 9218868437227405311 < base.I64_reinterpret_f64(l0)&9223372036854775807 {
		i = float64(0)
		goto a
	}
	if l1 == 0 {
		goto o
	}
	b3 = Fn1752(m, l0, 0)
	a = m.M
	i = b3
a:
	m.G0 = b + 64
	return i
o:
	aU = 0
	b4 = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_ge(l0, b4) == aU {
		goto p
	}
	aV = 0
	b5 = *(*float64)(unsafe.Add(a, _consts[142]))
	if base.F64_lt(l0, b5) != aV {
		b6 = *(*float64)(unsafe.Add(a, _consts[143]))
		i = b6
		goto a
	}
p:
	aO = float64(3.6e+06)
	U = base.F64_mul(base.F64_floor(base.F64_div(l0, aO)), aO)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(U, float64(-5.76e+07)), float64(1000))))
	V = float64(0)
	aW = m.G0
	d = aW - 1040
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < ae {
		n = ae
		goto b
	}
	D = 1
	v = Fn1708(m, 33561726)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = D
	if v == aX {
		n = D
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if af == 0 {
		n = D
		goto b
	}
	if af != 58 {
		l = v
		goto q
	}
	l = v + 1
q:
	E = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 47 {
		goto r
	}
	ag = 33561493
s:
	if E != 0 {
		goto t
	}
	ai = 33561501
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a0 = Fn1723(m, aj, 1024, ag, d)
	a = m.M
	w = Fn1130(m, aj, 33561703)
	a = m.M
	if w == 0 {
		goto f
	}
	ak = 4
	a1 = Fn1724(m, d+12, 1, ak, w)
	a = m.M
	if a1 != ak {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
v:
	a6 = Fn1149(m, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[134]))
	n = a7
b:
	m.G0 = d + 1040
	if n == 0 {
		u = V
		goto j
	}
	G = b + 8
	aa = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(aa+-67908586878892801) < 18310926899920143615 {
		goto w
	}
	al = 0
	Fn1725(m, aa, al, b+40, b+44, al, b+48)
	a = m.M
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(G)+36)))
	a8 = Fn1726(m, aa+b7, G)
	a = m.M
	if -1 < a8 {
		am = G
		goto x
	}
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
	am = a9
x:
	if am == 0 {
		u = float64(0)
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = base.F64_mul(base.F64_convert_i32_s(ba), float64(1000))
j:
	aP = base.F64_add(U, float64(3.6e+06))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(aP, float64(5.76e+07)), float64(1000))))
	bb = m.G0
	e = bb - 1040
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < an {
		p = an
		goto c
	}
	H = 1
	x = Fn1708(m, 33561726)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = H
	if x == bc {
		p = H
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		p = H
		goto c
	}
	if ao != 58 {
		o = x
		goto y
	}
	o = x + 1
y:
	I = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd == 47 {
		goto z
	}
	ap = 33561493
A:
	if I != 0 {
		goto B
	}
	ar = 33561501
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bf = Fn1723(m, as, 1024, ap, e)
	a = m.M
	y = Fn1130(m, as, 33561703)
	a = m.M
	if y == 0 {
		goto g
	}
	at = 4
	bg = Fn1724(m, e+12, 1, at, y)
	a = m.M
	if bg != at {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bh != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
D:
	bl = Fn1149(m, y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[134]))
	p = bm
c:
	m.G0 = e + 1040
	if p == 0 {
		W = V
		goto k
	}
	K = b + 8
	ab = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ab+-67908586878892801) < 18310926899920143615 {
		goto E
	}
	au = 0
	Fn1725(m, ab, au, b+40, b+44, au, b+48)
	a = m.M
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(K)+36)))
	bn = Fn1726(m, ab+b8, K)
	a = m.M
	if -1 < bn {
		av = K
		goto F
	}
E:
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
	av = bo
F:
	if av == 0 {
		W = V
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = base.F64_mul(base.F64_convert_i32_s(bp), float64(1000))
k:
	if base.F64_ne(u, W) != 0 {
		goto G
	}
	bq = 0
	*(*float64)(unsafe.Add(a, _consts[142])) = aP
	*(*float64)(unsafe.Add(a, _consts[141])) = U
	*(*float64)(unsafe.Add(a, _consts[143])) = u
	i = u
	goto a
r:
	ag = 33561477
	goto s
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 0 {
		goto H
	}
	ah = 33561501
I:
	ai = ah
	goto u
H:
	ah = E
	goto I
f:
	a3 = Fn364(m, l, 44)
	a = m.M
	if a3 != 0 {
		F = 0
		goto J
	}
	a4 = Fn364(m, l, 47)
	a = m.M
	F = base.B2i32(a4 == 0)
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = F
	if w == a5 {
		n = F
		goto b
	}
	goto v
z:
	ap = 33561477
	goto A
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		goto K
	}
	aq = 33561501
L:
	ar = aq
	goto C
K:
	aq = I
	goto L
g:
	bi = Fn364(m, o, 44)
	a = m.M
	if bi != 0 {
		J = 0
		goto M
	}
	bj = Fn364(m, o, 47)
	a = m.M
	J = base.B2i32(bj == 0)
M:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = J
	if y == bk {
		p = J
		goto c
	}
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(-5.76e+07)), float64(1000))))
	X = float64(0)
	br = m.G0
	f = br - 1040
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < aw {
		r = aw
		goto d
	}
	L = 1
	z = Fn1708(m, 33561726)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = L
	if z == bs {
		r = L
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		r = L
		goto d
	}
	if ax != 58 {
		q = z
		goto N
	}
	q = z + 1
N:
	N = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bt == 47 {
		goto O
	}
	ay = 33561493
P:
	if N != 0 {
		goto Q
	}
	aA = 33561501
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = f + 16
	bv = Fn1723(m, aB, 1024, ay, f)
	a = m.M
	A = Fn1130(m, aB, 33561703)
	a = m.M
	if A == 0 {
		goto h
	}
	aC = 4
	bw = Fn1724(m, f+12, 1, aC, A)
	a = m.M
	if bw != aC {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bx != 1718180436 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
S:
	bB = Fn1149(m, A)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[134]))
	r = bC
d:
	m.G0 = f + 1040
	if r == 0 {
		c = X
		goto l
	}
	P = b + 8
	ac = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ac+-67908586878892801) < 18310926899920143615 {
		goto T
	}
	aD = 0
	Fn1725(m, ac, aD, b+40, b+44, aD, b+48)
	a = m.M
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(P)+36)))
	bD = Fn1726(m, ac+b9, P)
	a = m.M
	if -1 < bD {
		aE = P
		goto U
	}
T:
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
	aE = bE
U:
	if aE == 0 {
		c = float64(0)
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = base.F64_mul(base.F64_convert_i32_s(bF), float64(1000))
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(5.76e+07)), float64(1000))))
	bG = m.G0
	g = bG - 1040
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, _consts[134]))
	if -1 < aF {
		t = aF
		goto e
	}
	Q = 1
	B = Fn1708(m, 33561726)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = Q
	if B == bH {
		t = Q
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aG == 0 {
		t = Q
		goto e
	}
	if aG != 58 {
		s = B
		goto V
	}
	s = B + 1
V:
	R = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bI == 47 {
		goto W
	}
	aH = 33561493
X:
	if R != 0 {
		goto Y
	}
	aJ = 33561501
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	aK = g + 16
	bK = Fn1723(m, aK, 1024, aH, g)
	a = m.M
	C = Fn1130(m, aK, 33561703)
	a = m.M
	if C == 0 {
		goto i
	}
	aL = 4
	bL = Fn1724(m, g+12, 1, aL, C)
	a = m.M
	if bL != aL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bM != 1718180436 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
aa:
	bQ = Fn1149(m, C)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[134]))
	t = bR
e:
	m.G0 = g + 1040
	if t == 0 {
		h = X
		goto m
	}
	T = b + 8
	ad = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ad+-67908586878892801) < 18310926899920143615 {
		goto ab
	}
	aM = 0
	Fn1725(m, ad, aM, b+40, b+44, aM, b+48)
	a = m.M
	ca = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	bS = Fn1726(m, ad+ca, T)
	a = m.M
	if -1 < bS {
		aN = T
		goto ac
	}
ab:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
	aN = bT
ac:
	if aN == 0 {
		h = X
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = base.F64_mul(base.F64_convert_i32_s(bU), float64(1000))
m:
	if base.F64_eq(c, h) != 0 {
		i = c
		goto a
	}
	bV = m.G0
	j = bV - 64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, c), float64(1000))))
	bW = Fn1750(m)
	a = m.M
	if bW == 0 {
		goto ad
	}
	bX = Fn1727(m, j+56, j+8)
	a = m.M
	if bX != 0 {
		goto ae
	}
ad:
	Y = float64(0)
af:
	m.G0 = j + 64
	bZ = m.G0
	k = bZ - 64
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, h), float64(1000))))
	b0 = Fn1750(m)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	b1 = Fn1727(m, k+56, k+8)
	a = m.M
	if b1 != 0 {
		goto ah
	}
ag:
	Z = float64(0)
ai:
	m.G0 = k + 64
	if base.F64_ne(Y, c) != 0 {
		goto n
	}
	if base.F64_ne(Z, h) != 0 {
		goto n
	}
	if base.F64_gt(c, h) != 0 {
		goto aj
	}
	aQ = h
ak:
	i = aQ
	goto a
O:
	ay = 33561477
	goto P
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bu != 0 {
		goto al
	}
	az = 33561501
am:
	aA = az
	goto R
al:
	az = N
	goto am
h:
	by = Fn364(m, q, 44)
	a = m.M
	if by != 0 {
		O = 0
		goto an
	}
	bz = Fn364(m, q, 47)
	a = m.M
	O = base.B2i32(bz == 0)
an:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = O
	if A == bA {
		r = O
		goto d
	}
	goto S
W:
	aH = 33561477
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ao
	}
	aI = 33561501
ap:
	aJ = aI
	goto Z
ao:
	aI = R
	goto ap
i:
	bN = Fn364(m, s, 44)
	a = m.M
	if bN != 0 {
		S = 0
		goto aq
	}
	bO = Fn364(m, s, 47)
	a = m.M
	S = base.B2i32(bO == 0)
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = S
	if C == bP {
		t = S
		goto e
	}
	goto aa
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Y = base.F64_mul(base.F64_convert_i32_s(bY), float64(1000))
	goto af
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Z = base.F64_mul(base.F64_convert_i32_s(b2), float64(1000))
	goto ai
n:
	if base.F64_eq(Y, c) != 0 {
		goto ar
	}
	aR = h
as:
	if base.F64_eq(Z, h) != 0 {
		goto at
	}
	aS = c
au:
	i = aS
	goto a
aj:
	aQ = c
	goto ak
ar:
	aR = c
	goto as
at:
	aS = aR
	goto au
}
func Fn1782(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn1767(m, e)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 0
	al = *(*int64)(unsafe.Add(a, _consts[60]))
	l = j & -8192
	*(*int64)(unsafe.Add(a, _consts[60])) = al + base.I64_extend_i32_u(l)
	I = *(*int32)(unsafe.Add(a, _consts[54]))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I+b))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[55]))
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
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(N+b+f+1))) = uint8(t)
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(O+h+-12))) = b
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(P+b+f+u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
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
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	x = w + b
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(S+x))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(U+x*12)+8)) = b
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	d = W + b<<8&134217472
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = am | G
	an = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | G
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao & -2
	X = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Z+n, Y, l)
b:
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	B = aa + b*12
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if C&1 != 0 {
		goto m
	}
	ab = C | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(ab)
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	ad = *(*int32)(unsafe.Add(a, _consts[146]))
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
	*(*int32)(unsafe.Add(a, _consts[146])) = o
	ae = 0
	p = Fn386(m, D, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[144])) = p
	if p == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[145]))
	E = p
	q = af
n:
	*(*int32)(unsafe.Add(a, _consts[145])) = q + 1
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
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = m.G0
	F = 16
	r = aj - F
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ak = Fn1717(m, ai, 33562018, c)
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
func Fn1807(m *base.Module, l0 int32) {
	a := m.M
	var Q, ah, b, ai, c, aj, p, R, ak, al, am, an, ao, z, ap, aq int32
	var ar, A, as, at, S, au, av, aw, ax, ay, h, az, aA, aB, B, aC int32
	var aD, aE, C, aF, aG, T, aH, aI, aJ, aK, U, D, E, V, W, g int32
	var d, aL, q, aM, aN, e, f, i, aO, r, X, aP, F, G, k, aQ int32
	var aR, aS, H, aT, aU, aV, s, Y, I, j, aW, t, Z, aX, J, K int32
	var l, aY, aZ, a0, L, aa, a1, ab, u, a2, N, a3, O, a4, ac, P int32
	var a5, v, a6, ad, a7, w, a8, ae, n, a9, af, o, ba, ag int64
	var x, bb, y, bc float64
	_, _, _ = aP, aX, a1
	Q = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	if c == Q {
		goto a
	}
	if c < 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	p = aj + int32(uint32(c)>>5)&67108832
	a5 = *(*int64)(unsafe.Add(a, uint32(p)))
	R = int32(uint32(c) >> 4)
	v = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if a5&v == 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[147]))
	if al == ak {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a6&v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 1
k:
	ad = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ad&v != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ad | v
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	if an == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(ay+c)+4))
	if h == c+16 {
		goto a
	}
	if h < 1 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	if aA == az {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[54]))
	B = int32(uint32(h) >> 13)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+B))))
	switch aC + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	U = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == U {
		e = Q
		f = U
		goto b
	}
	E = D + c
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(V) < uint32(W) {
		goto p
	}
	g = W
q:
	d = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if d == c+16 {
		e = g
		f = d
		goto b
	}
	if d < 1 {
		e = g
		f = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[20]))
	q = aL + int32(uint32(d)>>5)&67108832
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if a7&w == 0 {
		e = g
		f = d
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[147]))
	if aN == aM {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a8&w == 0 {
		e = g
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 1
r:
	ae = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if ae&w != 0 {
		e = g
		f = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ae | w
	e = g
	f = d
b:
	n = *(*int64)(unsafe.Add(a, uint32(D+f)))
	if uint64(n) < 18444492273895866368 {
		goto d
	}
	if n&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = a9
t:
	i = base.I32_wrap_i64(af)
	if uint32(i) < 3 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, _consts[149]))
	if aO != 0 {
		goto u
	}
	Fn1773(m, x, i)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, _consts[147]))
	if aT != 0 {
		goto v
	}
	s = 1
w:
	if uint32(e) <= uint32(s) {
		goto x
	}
	Y = s
	I = f + s<<3 + D + 8
y:
	o = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(o) < 18444492273895866368 {
		goto e
	}
	if o&4398046511104 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = ba
A:
	j = base.I32_wrap_i64(ag)
	if uint32(j) < 3 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, _consts[149]))
	if aW != 0 {
		goto B
	}
	Fn1773(m, y, j)
	a = m.M
e:
	aa = Y + 3
	if uint32(aa) < uint32(e) {
		Y = aa
		I = I + 24
		goto y
	}
x:
	a1 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[150]))
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	a2 = *(*int32)(unsafe.Add(a, _consts[152]))
	if u != a2 {
		ac = ab
		P = u
		goto C
	}
	if u != 0 {
		goto D
	}
	N = 64
E:
	*(*int32)(unsafe.Add(a, _consts[152])) = N
	a3 = 0
	O = Fn386(m, ab, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[150])) = O
	if O == a3 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[151]))
	ac = O
	P = a4
C:
	*(*int32)(unsafe.Add(a, _consts[151])) = P + 1
	*(*int32)(unsafe.Add(a, uint32(ac+P<<2))) = l0
	m.G0 = b + 16
	return
i:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = 246
	*(*uint8)(unsafe.Add(a, uint32(aw+R))) = uint8(ax)
	goto c
m:
	if c&8191 != 0 {
		goto c
	}
	goto i
l:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[55]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		S = z
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = at
G:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-S<<13, au)
	if av == 0 {
		goto i
	}
	goto c
j:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = 246
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	goto a
o:
	if h&8191 != 0 {
		goto a
	}
	goto j
n:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[55]))
	C = aE + B*12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if aF&8 == aD {
		T = B
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = aG
H:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aI = base.I32_rem_u_s(h-T<<13, aH)
	if aI == 0 {
		goto j
	}
	goto a
p:
	g = V
	goto q
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	af = int64(uint64(n)>>43) & 255
	goto t
u:
	r = base.I32_trunc_sat_f64_s(x)
	if r != 0 {
		goto I
	}
	if i != 4 {
		goto g
	}
I:
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if i&-129 != 67 {
		goto J
	}
	if uint32(r) < uint32(X) {
		goto g
	}
J:
	if r < 1 {
		goto K
	}
	if !(uint32(r) < uint32(X)) {
	}
K:
	aP = 0
	F = *(*int32)(unsafe.Add(a, _consts[153]))
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if G != 16 {
		goto L
	}
	k = F << 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156]))) = i
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))) = x
	*(*int32)(unsafe.Add(a, _consts[153])) = (F + 1) & 15
	Fn1773(m, bb, aR)
	a = m.M
	goto d
g:
	goto d
L:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155]))) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156]))) = i
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[157]))) = x
	goto g
v:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+l0)+4))
	s = aV
	goto w
z:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ag = int64(uint64(o)>>43) & 255
	goto A
B:
	t = base.I32_trunc_sat_f64_s(y)
	if t != 0 {
		goto M
	}
	if j != 4 {
		goto h
	}
M:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	if j&-129 != 67 {
		goto N
	}
	if uint32(t) < uint32(Z) {
		goto h
	}
N:
	if t < 1 {
		goto O
	}
	if !(uint32(t) < uint32(Z)) {
	}
O:
	aX = 0
	J = *(*int32)(unsafe.Add(a, _consts[153]))
	K = *(*int32)(unsafe.Add(a, _consts[154]))
	if K != 16 {
		goto P
	}
	l = J << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))) = j
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = y
	*(*int32)(unsafe.Add(a, _consts[153])) = (J + 1) & 15
	Fn1773(m, bc, aZ)
	a = m.M
	goto e
h:
	goto e
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = K + 1
	L = (J + K) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155]))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156]))) = j
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[157]))) = y
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = u << 1
	goto E
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, w, n, aK, U, V, o, h, W, aL, d, i, aM, aN, aO, x int32
	var aP, X, y, p, aQ, aR, Y, aS, aT, aU, aV, Z, aa, z, q, aW int32
	var aX, aY, ab, aZ, e, j, a0, a1, a2, A, a3, ac, B, r, a4, a5 int32
	var ad, a6, a7, a8, a9, b, ba, C, D, k, bb, bc, bd, E, be, bf int32
	var bg, bh, bi, s, ae, f, af, bj, bk, c, bl, l, bm, F, bn, bo int32
	var bp, G, bq, br, ag, bs, bt, bu, bv, bw, bx, g, by, H, bz, bA int32
	var bB, I, bC, bD, ah, bE, bF, bG, bH, bI, ai, aj, ak, bJ, al, bK int32
	var am, an, bL, bM, bN, J, bO, bP int32
	var K, L, ao, ap, aq, t, N, bQ, bR, ar, O, bS, bT, as, at, P int64
	var au, Q, av, aw, u, ax, ay, az, bU, bV, bW, aA, R, bX, bY, aB int64
	var aC, S, aD, T, aE, aF, v, aG, aH, aI, bZ, b0, b1 int64
	_, _, _, _, _, _, _, _ = aN, aS, aV, a1, a6, a9, bu, bP
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aJ + l0
	n = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if !(uint32(n) < uint32(l1)) {
		aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
		return aK
	}
	K = base.I64_extend_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	L = base.I64_extend_i32_u(n)
m:
	ao = int64(uint64(L) >> 1)
	ap = 4
	if uint64(ap) < uint64(ao) {
		goto n
	}
	aq = ap
o:
	t = aq + L
	if uint64(t) < uint64(K) {
		L = t
		goto m
	}
	if uint64(t) < 16777217 {
		N = t
		goto p
	}
	if 16777217 <= uint32(l1) {
		goto q
	}
	N = K
p:
	if uint32(U) < uint32(n) {
		goto r
	}
	V = n
s:
	o = base.I32_wrap_i64(N)
	h = o << 3
	if uint64(N) < 1025 {
		goto t
	}
	W = 250
	aL = m.G0
	d = aL - 32
	m.G0 = d
	i = h
d:
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	if aM != 0 {
		goto u
	}
	Fn1762(m)
	a = m.M
	goto d
n:
	aq = ao
	goto o
q:
	bN = m.G0
	J = bN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J))) = K
	bO = *(*int32)(unsafe.Add(a, _consts[59]))
	bP = Fn1732(m, bO, 33562071, J)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = U
	goto s
c:
	ba = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	k = V << 3
	if k == ba {
		goto v
	}
	base.MemoryCopy(m, C+b, C+D, k)
v:
	bb = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(b) <= uint32(bb+-1) {
		f = h
		goto w
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[54]))
	E = int32(uint32(b) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+E))))
	switch be + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		s = bc
	}
e:
	if uint32(h) < uint32(s) {
		goto z
	}
	ae = h
A:
	f = ae
w:
	if uint32(f) <= uint32(k) {
		goto f
	}
	af = f - k
	if af == 0 {
		goto f
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bk+b+k, bj, af)
f:
	if D == l0+16 {
		goto B
	}
	c = D
C:
	bl = 0
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l == bl {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	F = int32(uint32(b) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+F))))
	switch bn + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		g = l
	}
b:
	if uint32(c) < uint32(g) {
		goto a
	}
	if c < 1 {
		goto a
	}
	if g == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[54]))
	H = int32(uint32(c) >> 13)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+H))))
	switch bz + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
a:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bI + l0
	if uint32(f) < 134217736 {
		goto H
	}
	aj = o
I:
	if uint32(h) < uint32(f) {
		goto J
	}
	ak = o
K:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b
	bJ = 0
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == bJ {
		goto g
	}
	if uint32(l0) < uint32(al) {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[20]))
	am = int32(uint32(l0) >> 5)
	an = bK + am&134217472 + am&224
	b0 = *(*int64)(unsafe.Add(a, uint32(an)))
	b1 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(b1^-1) == 0 {
		goto g
	}
L:
	bL = *(*int32)(unsafe.Add(a, _consts[19]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l0)>>9)))) = uint8(bM)
g:
	return b
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[56]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[2]))))
	z = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(aW) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = q + aa
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = 250
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(aY)
	b = q
	goto c
N:
	b = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bU = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bU) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = Fn1732(m, aU, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = p + X
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(W)
	Y = p
	goto h
u:
	aN = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[60]))
	bR = *(*int64)(unsafe.Add(a, _consts[61]))
	ar = bQ + bR
	O = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bS = *(*int64)(unsafe.Add(a, _consts[63]))
	if bS < 51 {
		Q = O
		goto Q
	}
	bT = *(*int64)(unsafe.Add(a, _consts[64]))
	as = bT << 1
	at = 134217728
	if as < at {
		goto R
	}
	P = at
S:
	if O < P {
		goto T
	}
	au = O
U:
	Q = au
Q:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aw) < uint64(av) {
		goto V
	}
	u = 0
W:
	ax = 1048576
	if uint64(ax) < uint64(u) {
		goto X
	}
	ay = ax
Y:
	if uint64(u) < uint64(Q) {
		goto Z
	}
	az = Q
aa:
	if ar < az {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, ar)
	a = m.M
ab:
	if uint32(i) < 8193 {
		goto ac
	}
	aO = Fn1782(m, i, W)
	a = m.M
	Y = aO
	goto h
R:
	P = as
	goto S
T:
	au = P
	goto U
V:
	u = int64(uint64(av-aw) >> 2)
	goto W
X:
	ay = u
	goto Y
Z:
	az = ay
	goto aa
ac:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[56]))))
	aP = Fn1780(m, x)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(aQ) <= uint32(p) {
		i = X
		goto d
	}
	goto P
M:
	ab = 250
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	j = aa
i:
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a0 != 0 {
		goto ad
	}
	Fn1762(m)
	a = m.M
	goto i
ae:
	b = ad
	goto c
af:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bZ) >> 20)
	a8 = *(*int32)(unsafe.Add(a, _consts[59]))
	a9 = Fn1732(m, a8, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = r + ac
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(ab)
	ad = r
	goto j
ad:
	a1 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[60]))
	bW = *(*int64)(unsafe.Add(a, _consts[61]))
	aA = bV + bW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bX = *(*int64)(unsafe.Add(a, _consts[63]))
	if bX < 51 {
		T = R
		goto ah
	}
	bY = *(*int64)(unsafe.Add(a, _consts[64]))
	aB = bY << 1
	aC = 134217728
	if aB < aC {
		goto ai
	}
	S = aC
aj:
	if R < S {
		goto ak
	}
	aD = R
al:
	T = aD
ah:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(aF) < uint64(aE) {
		goto am
	}
	v = 0
an:
	aG = 1048576
	if uint64(aG) < uint64(v) {
		goto ao
	}
	aH = aG
ap:
	if uint64(v) < uint64(T) {
		goto aq
	}
	aI = T
ar:
	if aA < aI {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn1781(m, aA)
	a = m.M
as:
	if uint32(j) < 8193 {
		goto at
	}
	a2 = Fn1782(m, j, ab)
	a = m.M
	ad = a2
	goto j
ai:
	S = aB
	goto aj
ak:
	aD = S
	goto al
am:
	v = int64(uint64(aE-aF) >> 2)
	goto an
ao:
	aH = v
	goto ap
aq:
	aI = aH
	goto ar
at:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	a3 = Fn1780(m, A)
	a = m.M
	if a3 == 0 {
		goto af
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[2]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(a4) <= uint32(r) {
		j = ac
		goto i
	}
	goto ag
y:
	bh = *(*int32)(unsafe.Add(a, _consts[55]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E*12)+8))
	s = bi << 13
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, _consts[55]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+E*12))))
	s = bg
	goto e
z:
	ae = s
	goto A
B:
	c = 0
	goto C
k:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = 250
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(b)>>4)))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	g = bx
	goto b
E:
	if b&8191 != 0 {
		g = l
		goto b
	}
	goto k
D:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[55]))
	G = bp + F*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bq&8 == bo {
		ag = F
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ag = br
au:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bt = base.I32_rem_u_s(b-ag<<13, bs)
	if bt == 0 {
		goto k
	}
	g = l
	goto b
l:
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = 254
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(c)>>4)))) = uint8(bH)
	goto a
G:
	if c&8191 != 0 {
		goto a
	}
	goto l
F:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[55]))
	I = bB + H*12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bC&8 == bA {
		ah = H
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ah = bD
av:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bF = base.I32_rem_u_s(c-ah<<13, bE)
	if bF == 0 {
		goto l
	}
	goto a
H:
	aj = int32(uint32(f) >> 3)
	goto I
J:
	ak = aj
	goto K
}
func Fn1854(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var S, b, T, c, j, p, U, z, i, q, r, V, k, s, A, f int32
	var t, l, B, W, C, D, X, Y, Z, E, F, G, d, g, e, H int32
	var I, aa, J, u, ab, K, v, L, ac, ad, N, w, x, ae, O, y int32
	var af, n, P int32
	var h float64
	var o, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	h = l1
	c = l0
e:
	if base.F64_lt(h, float64(9.007199254740992e+15)) == 0 {
		goto b
	}
	if base.F64_ne(h, base.F64_trunc(h)) != 0 {
		goto b
	}
	o = base.I64_trunc_sat_f64_u(h)
	j = 0
	p = 1
f:
	Q = 10
	R = base.I64_div_u_s(o, Q)
	U = base.I32_wrap_i64(o-R*Q) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+j))) = uint8(U)
	z = 1
	i = j + z
	if 9 < uint64(o) {
		o = R
		j = i
		p = p + z
		goto f
	}
	if i&3 == 0 {
		s = c
		A = i
		goto g
	}
	q = 0
	r = b + 15
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(V)
	k = q + 1
	if p&3 != k {
		q = k
		r = r + -1
		goto h
	}
	s = c + k
	A = i - k
g:
	if uint32(j) < 3 {
		G = s
		goto i
	}
	f = s
	t = A
j:
	l = b + 12 + t
	B = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+B))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	C = 1
	D = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	E = f + 4
	F = t + -4
	if F != 0 {
		f = E
		t = F
		goto j
	}
	G = E
i:
	P = G - l0
k:
	m.G0 = b + 48
	return P
d:
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	h = base.F64_neg(l1)
	c = l0 + 1
	goto e
b:
	d = Fn1853(m, h, b+16, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = g + 1
	if 20 < g {
		goto c
	}
	if e < d {
		goto c
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, c, b+16, d)
l:
	H = e - d
	if H == 0 {
		goto m
	}
	base.MemoryFill(m, c+d, int32(48), H)
m:
	n = c + e
a:
	P = n - l0
	goto k
c:
	if 20 < uint32(g) {
		goto n
	}
	if e == 0 {
		goto o
	}
	base.MemoryCopy(m, c, b+16, e)
o:
	I = c + e
	aa = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aa)
	J = I + 1
	u = d - e
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, J, b+16+e, u)
p:
	n = J + u
	goto a
n:
	if uint32(g) < 4294967290 {
		goto q
	}
	ab = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ab)
	K = c + 2
	v = g ^ -1
	if v == 0 {
		goto r
	}
	base.MemoryFill(m, K, int32(48), v)
r:
	L = K + v
	if d == 0 {
		goto s
	}
	base.MemoryCopy(m, L, b+16, d)
s:
	n = L + d
	goto a
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	if 2 <= d {
		goto t
	}
	x = c + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = m.G0
	O = 16
	y = ae - O
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	af = Fn1734(m, x, 33561698, b)
	a = m.M
	m.G0 = y + O
	n = x + af
	goto a
t:
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ad)
	N = c + 2
	w = d + -1
	if w == 0 {
		goto v
	}
	base.MemoryCopy(m, N, b+16|1, w)
v:
	x = N + w
	goto u
}
func Fn1863(m *base.Module, l0 int32, l1 int32) int32 {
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
		L = Fn1850(m, f+16, f)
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
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, I, d, J, K, L, N, O, P, q, b, g, Q, r, s, h int32
	var R, S, T, i, t, j, u, v, w, k, e, U, l, V, W, X int32
	var x, y, Y, z, A, Z, aa, ab, B, ac, ad, n, ae, af, ag, o int32
	var ah, ai, C, aj, ak, al int32
	var am, D, E, F, G, H, p, an, ao, ap int64
	var c float64
	_, _ = I, Q
	f = int32(*(*uint16)(unsafe.Add(a, _consts[158])))
	I = 24
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	J = *(*int32)(unsafe.Add(a, _consts[160]))
	if uint32(J) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = d + f
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = -2
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(d)>>4)))) = uint8(L)
	if f == 0 {
		q = d
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, O+d, N, f)
	b = d
h:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = am
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto j
	}
	G = F
k:
	k = g
	p = G
d:
	e = k + b
	U = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(V+b)+33)) = uint8(l)
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(W+b)+40)) = an
	if b == l {
		goto a
	}
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x == X {
		goto a
	}
	y = int32(uint32(b) >> 4)
	if uint32(b) < uint32(x) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = int32(uint32(b) >> 5)
	A = Y + z&134217472 + z&224
	ao = *(*int64)(unsafe.Add(a, uint32(A)))
	ap = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(ap^-1) == 0 {
		goto m
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(b)>>9)))) = uint8(aa)
m:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	B = ab + y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch ac + -246 {
	case 0, 2:
		goto a
	default:
	}
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	return b
c:
	b = q
	goto h
g:
	P = Fn1760(m, f, 0)
	a = m.M
	q = P
	goto c
b:
	k = g
	p = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	w = g
q:
	k = w
	p = base.I64_extend_i32_u(v) | -2212217395085312
	goto d
j:
	G = 9221120237041090560
	goto k
e:
	Q = 0
	r = 4
	s = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(R) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = h + s
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(r)
	i = h
s:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = i + t
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = i
	w = t
	goto q
r:
	T = Fn1760(m, s, r)
	a = m.M
	i = T
	goto s
t:
	u = 1
	goto u
f:
	al = 248
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(al)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
	o = ag + n*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah&8 == af {
		C = n
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = ai
v:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ak = base.I32_rem_u_s(b-C<<13, aj)
	if ak == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, c, aJ, aK, b, aL, aM, H, d, aN, I, aO, J, K, aP, L int32
	var N, aQ, aR, aS, O, aT, aU, q, aV, aW, aX, r, aY, aZ, P, a0 int32
	var a1, a2, a3, e, Q, a4, a5, a6, n, j, R, h, S, k, T, i int32
	var s, o, l, a7, U, a8, a9, ba, t, u, v, V, w, bb, W, X int32
	var bc, Y, Z, aa, ab, bd, be, bf, x, ac, ad, ae, f, bg, af, ag int32
	var bh, ah, ai, bi, bj, bk, aj, bl, bm, y, bn, bo, bp, z, bq, br int32
	var ak, bs, bt, bu, bv, bw, bx, al, am, by, an, ao, bz, bA, bB, ap int32
	var aq, bC, A, bD, bE, bF, B, bG, bH, ar, bI, bJ, bK, C, as, at int32
	var au, g, bL, av, aw, bM, ax, ay, bN, bO, bP, az, bQ, bR, D, bS int32
	var bT, bU, E, bV, bW, aA, bX, bY, bZ, b0, b1, b2, aB, aC, b3, aD int32
	var aE, b4, b5, b6, aF, aG, b7, F, b8, b9, ca, G, cb, cc, aH, cd int32
	var ce, cf, cg, p, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA int64
	var cB float64
	_, _, _, _ = a3, a4, bd, ci
	aI = m.G0
	c = aI - 48
	m.G0 = c
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cj != 32 {
		goto m
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = base.I32_trunc_sat_f64_u(cB)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK+b)+34)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aM+b)+32)))
	if H == aJ {
		goto n
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	d = Fn1870(m, l1, c+32, base.B2i32(H == 2))
	a = m.M
	aN = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = *(*int64)(unsafe.Add(a, uint32(I+b)))
	*(*int64)(unsafe.Add(a, uint32(d+I)+16)) = cm
	if d == aN {
		goto c
	}
	aO = 0
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	if J == aO {
		goto c
	}
	K = int32(uint32(d) >> 4)
	if uint32(d) < uint32(J) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, _consts[20]))
	L = int32(uint32(d) >> 5)
	N = aP + L&134217472 + L&224
	cn = *(*int64)(unsafe.Add(a, uint32(N)))
	co = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cn&(int64(1)<<(uint(base.I64_extend_i32_u(K))%64))&(co^-1) == 0 {
		goto p
	}
o:
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(d)>>9)))) = uint8(aR)
p:
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	O = aS + K
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch aT + -246 {
	case 0, 2:
		goto c
	default:
	}
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	q = int32(uint32(d) >> 13)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+q))))
	switch aV + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	if d == 0 {
		goto f
	}
	a3 = 0
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	Q = *(*int32)(unsafe.Add(a, _consts[115]))
	if e == Q {
		goto s
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[114]))
	a6 = *(*int32)(unsafe.Add(a, _consts[113]))
	Y = e
	Z = Q
	aa = a5
	ab = a6
t:
	*(*int32)(unsafe.Add(a, uint32(ab+(Z+-1)&(Y+aa)<<2))) = d
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = be + 1
f:
	m.G0 = c + 48
	return
m:
	cg = m.G0
	p = cg - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561592
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561770
	ch = *(*int32)(unsafe.Add(a, _consts[59]))
	ci = Fn1732(m, ch, 33561788, p)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cq
	bf = 0
	x = Fn1870(m, l1, c+16, bf)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = ac + b
	ae = 12
	f = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = x
d:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bw+b+ae))) = x
	if b == bv {
		goto b
	}
	bx = 0
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == bx {
		goto b
	}
	am = int32(uint32(b) >> 4)
	if uint32(b) < uint32(al) {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, _consts[20]))
	an = int32(uint32(b) >> 5)
	ao = by + an&134217472 + an&224
	ct = *(*int64)(unsafe.Add(a, uint32(ao)))
	cu = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if ct&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(cu^-1) == 0 {
		goto w
	}
v:
	bz = *(*int32)(unsafe.Add(a, _consts[19]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(b)>>9)))) = uint8(bA)
w:
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = bB + am
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == 32 {
		goto b
	}
	if aq == 246 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[54]))
	A = int32(uint32(b) >> 13)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+A))))
	switch bD + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	C = Fn1870(m, l1, c, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = as + b
	au = 20
	g = *(*int32)(unsafe.Add(a, uint32(at+au)))
	if g != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = C
e:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b1+b+au))) = C
	if b == b0 {
		goto a
	}
	b2 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	if aB == b2 {
		goto a
	}
	aC = int32(uint32(b) >> 4)
	if uint32(b) < uint32(aB) {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	aD = int32(uint32(b) >> 5)
	aE = b3 + aD&134217472 + aD&224
	cz = *(*int64)(unsafe.Add(a, uint32(aE)))
	cA = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(aC))%64))&(cA^-1) == 0 {
		goto B
	}
A:
	b4 = *(*int32)(unsafe.Add(a, _consts[19]))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(b)>>9)))) = uint8(b5)
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = b6 + aC
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 32 {
		goto a
	}
	if aG == 246 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[54]))
	F = int32(uint32(b) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+F))))
	switch b8 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
a:
	goto f
g:
	a2 = 248
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a2)
	goto c
r:
	if d&8191 != 0 {
		goto c
	}
	goto g
q:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[55]))
	r = aX + q*12
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aY&8 == aW {
		P = q
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = aZ
E:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	a1 = base.I32_rem_u_s(d-P<<13, a0)
	if a1 == 0 {
		goto g
	}
	goto c
F:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if e != 0 {
		goto G
	}
	n = 64
H:
	j = Fn383(m, n<<2)
	a = m.M
	if j == 0 {
		goto F
	}
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	if e == R {
		goto h
	}
	S = e & 3
	k = e + -1
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(e) < 4 {
		u = R
		goto I
	}
	i = j
	s = 0
J:
	o = T + s
	l = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(h+o&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	U = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(h+(o+1)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h+(o+l)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h+(o+3)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ba
	t = s + U
	if e&-4 != t {
		i = i + 16
		s = t
		goto J
	}
	if S == 0 {
		goto h
	}
	u = t
I:
	v = u + T
	V = S
	w = j + u<<2
K:
	bb = *(*int32)(unsafe.Add(a, uint32(h+v&k<<2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	W = V + -1
	if W != 0 {
		v = v + 1
		V = W
		w = w + 4
		goto K
	}
h:
	Fn385(m, h)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = n
	*(*int32)(unsafe.Add(a, _consts[113])) = j
	*(*int32)(unsafe.Add(a, _consts[114])) = X
	bc = *(*int32)(unsafe.Add(a, _consts[112]))
	Y = bc
	Z = n
	aa = X
	ab = j
	goto t
G:
	n = e << 1
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(ac+f)+24)) = x
	bg = 0
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af == bg {
		goto d
	}
	ag = int32(uint32(f) >> 4)
	if uint32(f) < uint32(af) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = int32(uint32(f) >> 5)
	ai = bh + ah&134217472 + ah&224
	cr = *(*int64)(unsafe.Add(a, uint32(ai)))
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if cr&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(cs^-1) == 0 {
		goto M
	}
L:
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(f)>>9)))) = uint8(bj)
M:
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = bk + ag
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch bl + -246 {
	case 0, 2:
		goto d
	default:
	}
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	y = int32(uint32(f) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+y))))
	switch bn + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto d
	}
i:
	bu = 248
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bu)
	goto d
O:
	if f&8191 != 0 {
		goto d
	}
	goto i
N:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[55]))
	z = bp + y*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bq&8 == bo {
		ak = y
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = br
P:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bt = base.I32_rem_u_s(f-ak<<13, bs)
	if bt == 0 {
		goto i
	}
	goto d
j:
	bK = 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bK)
	goto b
y:
	if b&8191 != 0 {
		goto b
	}
	goto j
x:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[55]))
	B = bF + A*12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bG&8 == bE {
		ar = A
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = bH
Q:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bJ = base.I32_rem_u_s(b-ar<<13, bI)
	if bJ == 0 {
		goto j
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(as+g)+24)) = C
	bL = 0
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	if av == bL {
		goto e
	}
	aw = int32(uint32(g) >> 4)
	if uint32(g) < uint32(av) {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = int32(uint32(g) >> 5)
	ay = bM + ax&134217472 + ax&224
	cx = *(*int64)(unsafe.Add(a, uint32(ay)))
	cy = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if cx&(int64(1)<<(uint(base.I64_extend_i32_u(aw))%64))&(cy^-1) == 0 {
		goto S
	}
R:
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(g)>>9)))) = uint8(bO)
S:
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	az = bP + aw
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch bQ + -246 {
	case 0, 2:
		goto e
	default:
	}
	bR = *(*int32)(unsafe.Add(a, _consts[54]))
	D = int32(uint32(g) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+D))))
	switch bS + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto e
	}
k:
	bZ = 248
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bZ)
	goto e
U:
	if g&8191 != 0 {
		goto e
	}
	goto k
T:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[55]))
	E = bU + D*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bV&8 == bT {
		aA = D
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = bW
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bY = base.I32_rem_u_s(g-aA<<13, bX)
	if bY == 0 {
		goto k
	}
	goto e
l:
	cf = 32
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cf)
	goto a
D:
	if b&8191 != 0 {
		goto a
	}
	goto l
C:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[55]))
	G = ca + F*12
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if cb&8 == b9 {
		aH = F
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = cc
W:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ce = base.I32_rem_u_s(b-aH<<13, cd)
	if ce == 0 {
		goto l
	}
	goto a
	goto a
}
func Fn1897(m *base.Module, l0 float64) float64 {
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
			t = Fn1896(m, l0, g)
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
func Fn1900(m *base.Module, l0 float64) float64 {
	h := m.M
	var b, n, i, j int64
	var o, a, p, d, q, r, s, e, f, k, x, t, u, y, z, A float64
	var c, v, l float64
	var g, w int32
	b = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(b+-4606619468846596096) {
		goto c
	}
	if b != 4607182418800017408 {
		goto d
	}
	return float64(0)
b:
	j = i + -4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[161])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[162])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[163])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[164])))
	c = base.F64_mul(y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), z), A))
	v = base.F64_add(u, c)
	l = base.F64_mul(c, c)
	return base.F64_add(v, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(5.497923018708371e-14)), base.F64_add(c, base.F64_sub(u, v))), base.F64_mul(l, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(c, l), base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(l, base.F64_add(base.F64_mul(c, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
a:
	return k
d:
	a = base.F64_add(l0, float64(-1))
	p = base.F64_mul(a, float64(1.34217728e+08))
	d = base.F64_sub(base.F64_add(a, p), p)
	q = float64(-0.5)
	r = base.F64_mul(base.F64_mul(d, d), q)
	s = base.F64_add(a, r)
	e = base.F64_mul(a, a)
	f = base.F64_mul(a, e)
	k = base.F64_add(s, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(e, float64(0.19999999999320328))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(e, float64(-0.12499997863982555))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(e, float64(0.09181994006195467))), base.F64_mul(f, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(r, base.F64_sub(a, s)), base.F64_mul(base.F64_add(a, d), base.F64_mul(base.F64_sub(a, d), q)))))
	goto a
c:
	if 9232379236109516800 <= uint64(b+-9218868437227405312) {
		i = b
		goto b
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		return math.Float64frombits(uint64(0xfff0000000000000))
	}
	if b == 9218868437227405312 {
		return l0
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
	if b < 0 {
		k = o
		goto a
	}
	n = 9218868437227405312
	if b&n == n {
		k = o
		goto a
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto b
}
