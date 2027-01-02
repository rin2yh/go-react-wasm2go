package p289

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p288"
	"math"
	"unsafe"
)

func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, k, c, e, K, f, i, L, l, n, o, N, O int32
	var P, p, g, Q, h, j, R, q, r, s, S, T, t, U, V, W int32
	var X, Y int32
	var d, Z, aa, ab, ac, u, v, ad, ae, w, af, ag, ah, ai, aj, ak int64
	var x, al, y, am, an, z, A, ao, B, C, D, E, ap, aq, ar, as int64
	var at, au, av, aw int64
	var ax, ay, F, G, az, aA, aB float64
	H = m.G0
	b = H - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + L
	n = i & 65535
	o = n << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ay = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ay
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn9881(m, b+272, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(w+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+272))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
b:
	t = c + l1
	aB = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	A = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn10157(m, b+288, b+96, 376, 3623064)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn8763(m, b+240, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = 4688720964165304320
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn9218(m, b+304, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9881(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ax)
	goto i
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn9162(m, b+288, b+208, 309776, 3622848)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = 0
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto n
	}
	g = p
o:
	if g == 0 {
		h = p
		goto p
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + R
	r = j & 65535
	s = r << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aA = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aA
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	if base.I32_wrap_i64(x) == 0 {
		goto m
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn9166(m, b+320, b+128, 263464, b+112, 3622992, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	if w == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	P = Fn10003(m, b+160)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
n:
	g = base.I32_trunc_sat_f64_u(az)
	goto o
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Fn9162(m, b+288, b+144, 245536, 3622920)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, q, g, Q, R, S, T, U, w, x, r, h, V int32
	var W, X, Y, d, y, Z, i, aa, ab, z, A, s, j, ac, ad, ae int32
	var af, e, B, ag, k, t, C, ah, l, n, D, ai, aj, ak, E, F int32
	var u, o, al, am, an, ao, f, G, ap, p, aq int32
	var c, H, I, ar, as, at, au, av, aw, ax, ay, az, aA, J, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, v, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, K, aV, aW, aX, aY, aZ, L int64
	var a0, a1, a2 float64
	N = m.G0
	b = N - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = q + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a0
	H = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn9876(m, b+448, b+320, b+304, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if R != 72 {
		goto d
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	S = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(a2))+12))
	if S == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn10157(m, b+416, b+160, 435512, 5893080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	r = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(V) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = h + x
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(h)>>4)))) = uint8(X)
	d = h
g:
	y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Z + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10109(m, d, 0, b+144)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn10109(m, d, 1, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2544
	return
a:
	return
d:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn10157(m, b+400, b+256, 435512, 6314712)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[7]))))
	u = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(al) <= uint32(o) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = o + F
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(o)>>4)))) = uint8(an)
	f = o
i:
	G = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ap + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn10109(m, f, 0, b+240)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn10109(m, f, 1, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
e:
	ab = 2
	z = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[7]))))
	s = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(ac) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = j + A
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(j)>>4)))) = uint8(ae)
	e = j
k:
	B = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ag + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	t = 0
	Fn10109(m, e, t, b+64)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	C = 1
	Fn10109(m, e, C, b+48)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(e)
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	l = Fn10049(m, ah, 72)
	a = m.M
	n = q + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + D
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn10109(m, l, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn8742(m, b+384, b+D, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	Y = Fn10019(m, x, 72)
	a = m.M
	d = Y
	goto g
j:
	af = Fn10019(m, A, 72)
	a = m.M
	e = af
	goto k
h:
	ao = Fn10019(m, F, 72)
	a = m.M
	f = ao
	goto i
}
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var p, b, q, r, s, t, d, u, v, w, x, y, z, A, B, C int32
	var D, E int32
	var c, F, G, j, e, H, k, I, f, J, K, L, N, g, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, l, ab, h, ac, ad int64
	var ae, af, i, ag, ah, ai, aj, ak, al, am, an, ao, ap, n int64
	var o, aq, ar, as float64
	p = m.G0
	b = p - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if s != 6 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = G
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = j
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = j
e:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	o = *(*float64)(unsafe.Add(a, uint32(d)+72))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if u != 0 {
		goto d
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn10157(m, b+496, b+160, 509640, 4473312)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn10157(m, b+448, b+144, 483120, 4473384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9870(m, b+432, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+416, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2592
	return
a:
	return
d:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	Fn10157(m, b+512, b+320, 509640, 4473456)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = as
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn10157(m, b+464, b+304, 483128, 4473528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	ac = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9870(m, b+448, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn9933(m, b+336, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto b
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, h, f, i, j, u, v, k, w, x, y, z int32
	var A, B, C, D, E, F, G int32
	var c, l, g, H, I, J, K, L, N, O, P, d, Q, R, S, T int64
	var U, V, W, X, n, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, e, aq, ar, as, at, au, av int64
	var aw, ax, o, p float64
	q = m.G0
	b = q - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, t, 1)
	a = m.M
	i = h + f
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aw
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(ax)
	if g != 7 {
		goto i
	}
	if j == 0 {
		goto e
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = Fn10113(m, u+7365, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(v)
	k = base.I32_wrap_i64(g)
	if k == 81 {
		goto j
	}
	if k != 72 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+j)+12))
	if w == 0 {
		goto l
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, b+384, b+160, 97256, 4762752)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn9870(m, b+400, b+144, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
m:
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
f:
	m.G0 = b + 2480
	return
a:
	return
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn9106(m, b+400, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn10157(m, b+368, b+48, 97256, 6272304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
j:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Fn8778(m, b+336, b+304)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(n+-1) {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
	goto b
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn8733(m, b+400, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn10157(m, b+384, b+272, 97256, 4762824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
n:
	if n == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	A = Fn10003(m, b+288)
	a = m.M
	if A == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, f, E int32
	var F, G int32
	var c, g, H, I, h, i, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, j, k, l, Y, Z, n, aa, d, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var o, p, ap, e, q, aq float64
	r = m.G0
	b = r - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn10157(m, b+400, b+256, 97528, 2670504)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	x = Fn10129(m, b+240, 102208, 10)
	a = m.M
	if x != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	y = Fn10129(m, b+224, 108488, 15)
	a = m.M
	if y != 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	z = Fn10129(m, b+208, 98296, 11)
	a = m.M
	if z == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+384, b+192, 98312, 2670576)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	B = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if B == 0 {
		goto f
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	f = D + l1
	aq = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+352, b+160, 6328, 2670648)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9876(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
k:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2464
	return
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if g == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	u = Fn10003(m, b+272)
	a = m.M
	if u != 0 {
		goto h
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	ap = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0))
	goto j
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		Y = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, D, d, c, E, F, G, h, H, I, J, K, L int32
	var N, O, P, Q int32
	var e, k, l, n, o, f, p, q, R, S, r, s, t, T, U, i int64
	var V, u, W, X, Y, v, w, g, x, y, j, Z, z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj float64
	A = m.G0
	b = A - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 6)
	a = m.M
	c = D + d
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	ae = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = ae
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	n = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn9121(m, b+320, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = af
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+368, b+144, 268120, 4287192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+368))
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ag
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	t = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9900(m, b+352, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto i
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto c
	}
i:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn10113(m, h+3950, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(H)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn9892(m, b+320, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9121(m, l0, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ai
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	K = Fn10113(m, h+3953, d)
	a = m.M
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(K)
	Fn10056(m, d)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto k
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto d
	}
k:
	N = Fn10113(m, h+3954, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(N)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9892(m, b+320, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 97192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, g, j, f, d, B, C, D, k, E, l, F, G int32
	var H, n, I, J, K, o, e, p, L, N, O int32
	var c, q, r, s, P, Q, R, S, T, t, U, u, h, V, W, X int64
	var Y, v, Z, w, i, aa, ab, ac, ad, x, ae, af, ag, ah, ai, aj int64
	var ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av float64
	y = m.G0
	b = y - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	f = Fn10114(m, l1, j)
	a = m.M
	d = g + f
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ao
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	ap = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn10056(m, f)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn1204(m, b+272, B, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = g + D
	ar = *(*float64)(unsafe.Add(a, uint32(k)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	t = int64(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn10157(m, b+368, b+176, 485176, 4382376)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	F = Fn10113(m, l+4344, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(F)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Fn9870(m, b+272, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = g + H
	at = *(*float64)(unsafe.Add(a, uint32(n)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = at
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn10157(m, b+320, b+112, 485176, 4383600)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn10113(m, l+4345, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(J)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9870(m, b+272, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	o = 3
	Fn9120(m, b+288, o)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = g + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aq
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = as
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = au
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if p != 0 {
		goto f
	}
	L = Fn10115(m, 504464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(L)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn9394(m, b+272, b+48, 2306760, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2448
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto g
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto i
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, f, E, F, G, H int32
	var I, J, K int32
	var c, L, N, d, O, P, Q, R, S, i, T, U, j, V, W, n int64
	var X, g, Y, Z, aa, ab, o, ac, ad, p, ae, af, ag, ah, ai, h int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var e, q, at, k, l, r, au, s, t, av float64
	u = m.G0
	b = u - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+368)) < 131073 {
		goto e
	}
	Fn8678(m, b+368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if x != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn10157(m, b+2416, b+256, 130592, 2921640)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	if 1 < uint64(d+-1) {
		goto i
	}
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 1 {
		goto c
	}
	k = e
	i = d
f:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l5))) = k
h:
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn10157(m, b+2416, b+208, 130528, 2921784)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = l
	if 1 < uint64(j+-1) {
		goto j
	}
	r = float64(0)
	if base.F64_gt(l, r)|base.F64_lt(l, r) != 1 {
		goto d
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2432
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn10157(m, b+352, b+224, 111688, 2921712)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	at = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = at
	i = S
	goto f
i:
	if d == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	z = Fn10003(m, b+240)
	a = m.M
	if z != 0 {
		k = e
		i = d
		goto f
	}
	goto c
d:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	f = D + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	au = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn10157(m, b+336, b+176, 104176, 2921856)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9870(m, b+304, b+160, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(o+-1) {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto g
	}
	goto b
j:
	if j == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	C = Fn10003(m, b+192)
	a = m.M
	if C != 0 {
		goto b
	}
	goto d
g:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	av = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn10157(m, b+2416, b+96, 188632, 2921928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn10157(m, b+320, b+80, 368, 2922000)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9870(m, l5, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	if o == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	G = Fn10003(m, b+112)
	a = m.M
	if G == 0 {
		goto b
	}
	goto g
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto l
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, n, e, h, L, i, k, N, o, p, q, O, P int32
	var Q, R, r, S, f, j, T, c, s, U, V, W, X, Y, Z, aa int32
	var ab int32
	var d, ac, ad, ae, af, t, u, ag, ah, v, ai, aj, w, ak, al, am int64
	var an, ao, ap, aq, x, ar, as, at, au, av, aw, ax, ay, y, z, A int64
	var B, az, l, C, D, aA, aB, aC, aD int64
	var aE, aF, E, F, aG, aH, G, H, g float64
	I = m.G0
	b = I - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto k
	}
	h = n
l:
	if h == 0 {
		i = n
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = L
m:
	if i == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[13])))
	if int32(uint32(k)>>16) != i {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	o = e + N
	p = k & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	aF = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aF
n:
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9881(m, b+240, b+184, b+168)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(v+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+240))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
p:
	m.G0 = b + 2400
	return
a:
	return
k:
	h = base.I32_trunc_sat_f64_u(aE)
	goto l
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn9162(m, b+256, b+200, 217728, 4170480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
e:
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	r = e + R
	aG = *(*float64)(unsafe.Add(a, uint32(r)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aG
	w = int64(*(*uint8)(unsafe.Add(a, uint32(r)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn10157(m, b+304, b+136, 6328, 4170552)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	f = b + 224
	j = b + 120
	T = m.G0
	c = T - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto q
	}
	if s != 33 {
		goto r
	}
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Fn8721(m, c+32, c+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(x+-1) {
		goto s
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+224))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if v == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Q = Fn10003(m, b+152)
	a = m.M
	if Q == 0 {
		goto f
	}
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(aH))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+288, 4)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn10157(m, b+272, b+88, 376, 4170624)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn9306(m, b+256, b+72, b+56)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto u
	}
	B = A
v:
	l = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
s:
	if x == 0 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	X = Fn10003(m, b+104)
	a = m.M
	if X == 0 {
		goto i
	}
	goto h
b:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
t:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	az = Fn9997(m, g)
	a = m.M
	l = az
	goto j
u:
	B = 9221120237041090560
	goto v
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, p, q, r, c, f, s, d, V, g int32
	var k, W, t, u, v, X, Y, w, h, Z, i, l, aa, x, y, z int32
	var ab, ac, ad, A, e, ae, j, n, af, B, C, D, E, ag, ah, ai int32
	var F, aj, ak, o, al, am, an, ao, ap, aq, ar, as, at, G, au, av int64
	var aw, H, ax, ay, az, aA, aB, aC int64
	var I, J, K, L, aD, N, O, aE, aF float64
	P = m.G0
	b = P - 2224
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto j
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 751040)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	c = U
l:
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 0
	s = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+s))) = f
	if base.I32_wrap_i64(o) == f {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	L = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = K
	if o == 7 {
		goto n
	}
	d = 0
o:
	if d == 0 {
		g = f
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = V
p:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + W
	u = k & 65535
	v = u << 3
	*(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8)) = L
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(X)
	Fn10056(m, d)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	w = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto r
	}
	h = w
s:
	if h == 0 {
		i = w
		goto t
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Z
t:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[16])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + aa
	y = l & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+l&65528)+8)) = 0
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(ab)
u:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(G+-1) {
		goto v
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 2224
	return
j:
	if F == 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	S = Fn10003(m, b+112)
	a = m.M
	if S == 0 {
		goto e
	}
	goto d
k:
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_u(q)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q+r))) = p
	c = r
	goto l
m:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(K)
	goto o
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9166(m, b+2208, b+96, 439728, b+80, 5558280, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(aD)
	goto s
g:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9166(m, b+2208, b+64, 444304, b+48, 5558352, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto u
h:
	A = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto w
	}
	e = A
x:
	if e == 0 {
		j = A
		goto y
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	j = ae
y:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + af
	C = n & 65535
	D = 3
	E = C << (uint(D) % 32)
	aF = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(B+E+n&65528)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < uint32(D) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
v:
	if G == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto h
w:
	e = base.I32_trunc_sat_f64_u(aE)
	goto x
i:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9166(m, b+2208, b+16, 459608, b, 5558424, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, i, d, t, u, j, e, k, v, w, x, y, z int32
	var A, B int32
	var c, C, D, E, f, l, F, n, G, H, o, I, J, K, p, L int64
	var N, O, P, Q, R, S, g, T, U, V, W, X, Y, h, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as float64
	q = m.G0
	b = q - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	al = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = al
	am = *(*float64)(unsafe.Add(a, uint32(d)+2840))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = am
	an = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = an
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	l = 4694462201568690176
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	Fn9329(m, b+496, b+288, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ap = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ap
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	Fn10157(m, b+480, b+256, 723536, 5490240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	j = 2
	Fn9120(m, b+480, j)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = i + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aq
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if k != 0 {
		goto c
	}
	v = Fn10115(m, 723568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(v)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn9394(m, b+336, b+240, 2478840, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	as = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = as
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	Fn10157(m, b+448, b+208, 721384, 5490312)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9870(m, b+432, b+192, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn9876(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2608
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto d
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto f
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, d, u, v, w, x, y, z, e, A, B, C int32
	var f, D, E, F, G int32
	var c, g, H, h, I, J, K, L, N, i, j, O, P, k, Q, R int64
	var S, T, U, V, l, W, X, Y, n, o, p, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at float64
	q = m.G0
	b = q - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ao = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	Fn10157(m, b+368, b+240, 211608, 2924736)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4845873199050653695
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if I != h {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ge(ap, float64(9.007199254740991e+15)) != 0 {
		goto d
	}
g:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ar
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn10157(m, b+336, b+128, 211608, 2924880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9067(m, b+352, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if base.I32_wrap_i64(n) != 4 {
		goto h
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn9085(m, b+304, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f = base.B2i32(Z == 1)
i:
	if n != 1 {
		goto e
	}
	if f == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	at = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_add(as, at)
j:
	if e&255 == 0 {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn9166(m, b+2448, b+48, 211608, b+32, 2924952, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2464
	return
a:
	return
k:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	aq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	if i == 0 {
		goto m
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn9166(m, b+336, b+192, 211608, b+176, 2924808, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto n
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	v = Fn10149(m, b+224, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 1 < uint32(v) {
		goto g
	}
	goto d
m:
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4607182418800017408
	f = 1
	goto i
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn9558(m, b+288, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto b
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, s, t, u, v, w, x, y int32
	var z, e, A, B, C, D, E, F int32
	var c, G, H, g, I, J, K, L, N, O, P, d, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, h, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, i, j float64
	k = m.G0
	b = k - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
d:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = p + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	au = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	Fn10157(m, b+384, b+272, 185856, 2927904)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	Fn10157(m, b+368, b+256, 111656, 2927976)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	Fn10157(m, b+352, b+240, 111688, 2928048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+336, b+224, 130528, 2928120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9933(m, b+320, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if v == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn9166(m, b+288, b+128, 111656, b+112, 2928192, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if x == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn9166(m, b+432, b+96, 111688, b+80, 2928264, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(h+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = float64(0)
	e = base.F64_gt(i, j) | base.F64_lt(i, j)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(e)
	A = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if A == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9166(m, b+400, b+48, 130528, b+32, 2928336, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2496
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
g:
	if base.B2i32(h == 0) != 0 {
		e = 0
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	z = Fn10003(m, b+64)
	a = m.M
	e = z
	goto c
i:
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto j
}
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, f, i, e, d, B, j, C, D, E, F, G, k int32
	var l, H, I, J, n, K, L int32
	var c, o, p, q, N, O, P, Q, R, r, s, t, S, T, U, u int64
	var v, w, V, W, X, g, Y, Z, aa, ab, ac, ad, x, h, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av float64
	y = m.G0
	b = y - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 3
	e = Fn10114(m, l1, i)
	a = m.M
	d = f + e
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ar
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(i) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	as = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = as
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	at = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = at
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = f + B
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	au = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = au
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn10157(m, b+432, b+272, 721928, 5514720)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn10157(m, b+416, b+256, 722080, 5514792)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9120(m, b+400, 2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = Fn10113(m, E+5944, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(F)
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn9217(m, b+352, b+240, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+l))) = k
	u = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn9432(m, b+352, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9876(m, b+464, b+144, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	n = f + J
	av = *(*float64)(unsafe.Add(a, uint32(n)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = av
	x = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn9876(m, b+352, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2528
	return
a:
	return
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn2174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, n, c, d, e, S, f, k, T, o, p, q, U int32
	var V, r, g, W, h, l, X, s, t, u, Y, Z, aa, ab, ac, ad int32
	var i, v, ae, af, ag, w, x, y, z, ah, ai, A, aj, ak, al, B int64
	var C, am, an, D, ao, ap, E, F, G, aq, H, ar, as, j, at, au int64
	var I, av, J, aw, K, L, ax, N, O float64
	P = m.G0
	b = P - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = I
	if v == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = S
j:
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(k)>>16) != f {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + T
	p = k & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	av = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
k:
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	y = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn9870(m, l0, b+176, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = J
	r = 0
	if A == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = W
n:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + X
	t = l & 65535
	u = t << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	aw = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aw
o:
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn9881(m, b+256, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(D+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto c
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9881(m, b+288, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	m.G0 = b + 2400
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(I)
	goto i
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	Fn9162(m, b+288, b+192, 306056, 3607296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(J)
	goto m
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn9162(m, b+288, b+128, 267952, 3607368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
c:
	ax = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	E = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9906(m, b+240, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(H+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+240))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
	goto g
p:
	if D == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aa = Fn10003(m, b+80)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto c
q:
	if H == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	ac = Fn10003(m, b+32)
	a = m.M
	if ac != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, e, q, g, r, j, s, f, k int32
	var t, O, P, u, Q, R, h, l, S, v, w, x, T, U, V, W int32
	var y, z int32
	var c, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d, ai, n, A int64
	var aj, ak, o, al, am, an, B, C, ao, ap, aq, ar, i, as, at, au int64
	var av, aw, ax, ay, D int64
	var az, aA, aB, E, aC, p, aD, F float64
	G = m.G0
	b = G - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn10157(m, b+304, b+192, 217416, 3722496)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn9881(m, b+320, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn9551(m, b+224, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	N = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(b)+304))
	q = base.I32_trunc_sat_f64_u(az)
	g = e + q
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r < 1 {
		goto h
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto i
	}
	j = 0
j:
	s = e + j
	f = N
	k = e
	t = r
k:
	if uint32(t) <= uint32(f) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(f) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+P)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	p = base.F64_reinterpret_i64(d)
	o = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = p
	if j != 0 {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+3722568+h<<2&28)))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+12))
	v = e + S
	w = l & 65535
	x = w << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	aD = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aD
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9870(m, b+224, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if i == 0 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if i != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto g
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn10157(m, b+240, b+48, 431248, 3722640)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	y = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < z {
		f = y
		k = k + 8
		t = z
		goto k
	}
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2384
	return
a:
	return
i:
	j = base.I32_trunc_sat_f64_u(aA)
	goto j
b:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(q)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn9424(m, b+224, b+128, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = aC
	o = ak
	goto d
l:
	if d&4398046511104 == 0 {
		goto p
	}
	u = b + 224
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+224))
	E = aB
	n = ai
q:
	if base.I32_wrap_i64(n) != 0 {
		p = E
		o = n
		goto d
	}
	goto b
p:
	E = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	n = int64(uint64(d)>>43) & 255
	goto q
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	h = R
	goto n
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn9162(m, b+224, b+112, 433120, 3722568)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2842(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var B, a, C, D, e, E, h, f, F, G, H, I, i, j, J, K int32
	var L, N, O, P int32
	var c, k, l, n, o, p, d, q, r, s, g, Q, t, R, S, T int64
	var U, V, u, W, X, v, Y, Z, w, aa, ab, ac, ad, ae, af, x int64
	var ag, ah, ai int64
	var aj, ak, al, y, z, A float64
	B = m.G0
	a = B - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(C-(a+480)) < 131073 {
		goto c
	}
	Fn8678(m, a+480)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	e = Fn10114(m, 0, 2)
	b = m.M
	k = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	Fn9121(m, a+416, a+256, a+240, a+224)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+416))
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	f = e + h
	o = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(o)
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = aj
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto f
	}
	Fn10056(m, e)
	b = m.M
f:
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	r = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	Fn9121(m, a+464, a+208, a+192, a+176)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ak
	s = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto g
	}
	Fn10056(m, e)
	b = m.M
g:
	g = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto h
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+448))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto d
	}
h:
	G = *(*int32)(unsafe.Add(b, _consts[11]))
	H = Fn10113(m, G+7668, e)
	b = m.M
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(H)
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = t
	Fn9892(m, a+416, a+160, a+144)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	j = Fn10106(m, i, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h+j))) = i
	U = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	Fn8778(m, a+304, a+128)
	b = m.M
	u = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if 1 < uint64(u+-1) {
		goto i
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+304))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
e:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	Fn9539(m, a+448, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	A = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = A
	x = 72
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	Fn9212(m, a+416, a+16, a)
	b = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(b, uint32(l0))) = A
		m.G0 = a + 2528
		return
	}
a:
	return
d:
	Fn10017(m, 42, 97192)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = v
	Y = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	w = 4691882197534113792
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn9303(m, a+432, a+96, a+80, 614003005)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	Fn9881(m, a+448, a+64, a+48)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
i:
	if u == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	J = Fn10003(m, a+112)
	b = m.M
	if J == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, h, C, D, E, F, G, H, i, f, j, I int32
	var J, K, k, c, L, l, N, O, n, d, P, Q, o, R, S int32
	var g, T, U, V, W, X, p, q, Y, r, s, Z, aa, t, ab, ac int64
	var ad, ae, af, u, v, ag, ah, ai, aj, w, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, x, av, y, aw float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = e + l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn2993(m, b+288, l1, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+288))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn2994(m, b+288, l1, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))))
	as = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn3499(m, b+288, l1, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn3499(m, b+288, l1, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	i = 2
	Fn9120(m, b+288, i)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = e + base.I32_trunc_sat_f64_u(x)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = au
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = at
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if j != 0 {
		goto c
	}
	I = Fn10115(m, 844456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(I)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+192, b+80, 2540904, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn2991(m, b+192, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+192))
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	k = 7
	Fn9120(m, b+272, k)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = e + base.I32_trunc_sat_f64_u(y)
	L = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = x
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = av
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if l != 0 {
		goto e
	}
	N = Fn10115(m, 844488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(N)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9394(m, b+192, b+48, 2540976, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = 5
	Fn9120(m, b+256, n)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = e + base.I32_trunc_sat_f64_u(aw)
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(P)
	Q = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if o != 0 {
		goto g
	}
	R = Fn10115(m, 844560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(R)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn9394(m, b+192, b+16, 2541048, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto h
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, A, f, B, l, C, D, n, E, g, F, o, G, H int32
	var p, I, J, K, L, N int32
	var c, O, P, Q, R, S, h, q, T, U, d, r, s, V, W, t int64
	var X, Y, i, Z, aa, ab, ac, ad, j, u, ae, af, e, v, w, ag int64
	var ah, x, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, k float64
	y = m.G0
	a = y - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+368)) < 131073 {
		goto e
	}
	Fn8678(m, a+368)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	O = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	f = base.I32_wrap_i64(O)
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
	P = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	Fn9115(m, a+352, a+240)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	Fn10116(m, a+224)
	b = m.M
	aw = *(*float64)(unsafe.Add(b, uint32(a)+352))
	l = base.I32_trunc_sat_f64_u(aw)
	h = *(*int64)(unsafe.Add(b, uint32(a)+360))
	q = h & 4294967295
	if q != 0 {
		goto j
	}
	if l == 0 {
		d = h
		goto b
	}
j:
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	Fn9207(m, a+336, a+208)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = base.B2i32(q == 0) | base.B2i32(l != 0)
	t = h
k:
	if t != 0 {
		goto l
	}
	if n == 0 {
		goto m
	}
l:
	Fn10117(m)
	b = m.M
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Y
	Fn9116(m, a+272, a+160)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
m:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	g = base.I32_wrap_i64(Z)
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
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	Fn9115(m, a+320, a+144)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	Fn10116(m, a+128)
	b = m.M
	ax = *(*float64)(unsafe.Add(b, uint32(a)+320))
	o = base.I32_trunc_sat_f64_u(ax)
	j = *(*int64)(unsafe.Add(b, uint32(a)+328))
	u = j & 4294967295
	if u != 0 {
		goto n
	}
	if o == 0 {
		e = j
		goto c
	}
n:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = af
	Fn9207(m, a+304, a+112)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = base.B2i32(u == 0) | base.B2i32(o != 0)
	x = j
o:
	if x != 0 {
		goto p
	}
	if p == 0 {
		goto q
	}
p:
	Fn10117(m)
	b = m.M
	ai = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aj
	Fn9116(m, a+272, a+64)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
q:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if ak != 1 {
		goto f
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if al != 1 {
		goto f
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+336))
	az = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.F64_lt(ay, az) == 0 {
		goto g
	}
r:
	k = float64(-1)
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2416
	return
a:
	return
b:
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	V = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = r
	Fn9878(m, a+336, a+192, a+176)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	t = d
	goto k
c:
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = w
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn9878(m, a+304, a+96, a+80)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	x = e
	goto o
g:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if aq != 1 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if ar != 1 {
		goto i
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+304))
	aB = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_lt(aA, aB) == 0 {
		goto d
	}
s:
	k = float64(1)
	goto h
f:
	am = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	J = Fn10149(m, a+48, a+32)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto r
	}
	goto g
d:
	k = float64(0)
	goto h
i:
	as = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = av
	L = Fn10149(m, a+16, a)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto s
	}
	goto d
	goto d
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, f, c, g, A, B, C, D, k, E, F, G int32
	var e, l, H, I, J, n, o, K, L int32
	var d, N, O, P, Q, R, S, p, T, U, q, V, W, X, Y, Z int64
	var aa, ab, ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am, an, r int64
	var s, ao, ap, aq, ar, as, at, au int64
	var t, u, v, av, i, j, aw float64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+320)) < 131073 {
		goto f
	}
	Fn8678(m, b+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if g == z {
		goto d
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if g != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn10157(m, b+288, b+224, 97528, 4202016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9889(m, b+240, b+208, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(p+-1) {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+240))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn10157(m, b+2384, b+112, 97528, 4202160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	j = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = j
	if h != 1 {
		goto j
	}
	if e != 1 {
		goto b
	}
	if base.F64_eq(i, j) != 0 {
		goto e
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + D
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	av = *(*float64)(unsafe.Add(a, uint32(k)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn10157(m, b+272, b+160, 211104, 4202088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto c
i:
	if p == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	C = Fn10003(m, b+176)
	a = m.M
	if C == 0 {
		goto d
	}
	goto g
l:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = f + n
	s = int64(*(*uint8)(unsafe.Add(a, uint32(o)+112)))
	aw = *(*float64)(unsafe.Add(a, uint32(o)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn10157(m, b+256, b+32, 211112, 4202232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
j:
	l = base.I32_wrap_i64(h)
	if l&-129 != 67 {
		goto n
	}
	if e&127 == 67 {
		goto o
	}
n:
	if l != e {
		goto b
	}
	if e != 4 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	H = Fn10146(m, b+96, b+80)
	a = m.M
	if H == 0 {
		goto e
	}
	goto b
p:
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(j) {
		goto e
	}
	goto b
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	I = Fn10130(m, b+64, b+48)
	a = m.M
	if I == 0 {
		goto b
	}
	goto e
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto c
}
func Fn3854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, h, d, A, B, e, C int32
	var i, D, E, F int32
	var c, G, H, I, J, K, L, N, O, j, P, Q, k, l, R, S int64
	var n, T, U, V, W, X, Y, f, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, o, ai, aj, ak, g, al, am, an, ao, ap, aq int64
	var ar, p, q, as, at, au, av float64
	r = m.G0
	b = r - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	Fn10157(m, b+464, b+288, 183536, 5263440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+448, b+272, 593888, 5263512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn9900(m, b+480, b+256, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn10157(m, b+368, b+224, 692312, 5263584)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9886(m, b+352, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(n+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	as = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = as
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	at = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = at
	Fn9120(m, b+416, 2)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9876(m, b+400, b+160, b+144, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+368, b+96, 183536, 5263656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn9120(m, b+384, 2)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = h + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = au
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	if i != 0 {
		goto g
	}
	D = Fn10115(m, 692424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(D)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9394(m, b+368, b+80, 2454504, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	m.G0 = b + 2544
	return
a:
	return
b:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
f:
	if n == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	z = Fn10003(m, b+176)
	a = m.M
	if z == 0 {
		goto d
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto h
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var y, a, z, A, B, C, D, h, E, i, j, F, G, H, I, J int32
	var K, L, N int32
	var c, k, O, P, l, n, Q, R, o, S, T, p, U, e, q, V int64
	var r, s, t, W, X, Y, Z, f, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao int64
	var ap, aq, u, v, d, w, g, x, ar, as, at float64
	y = m.G0
	a = y - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	Fn9878(m, a+416, a+256, a+240)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if base.I32_wrap_i64(l) != 4 {
		goto d
	}
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	Q = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	o = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	Fn9070(m, a+400, 3, a+208, a+192)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+400))
	v = ap
e:
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_mul(v, float64(255))
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	U = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	Fn9419(m, a+304, a+176)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(j & 255 * 65793)
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	q = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	V = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	Fn9422(m, a+304, a+160, a+144)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	Fn9902(m, a+368, a+128)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = 4693252601339183104
	t = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if base.I32_wrap_i64(t) != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 1
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	ar = *(*float64)(unsafe.Add(b, uint32(a)+368))
	I = *(*int32)(unsafe.Add(b, uint32(H+base.I32_trunc_sat_f64_u(ar))))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(I)
i:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	aa = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	Fn9531(m, a+384, a+96, a+80, a+64)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 1 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if ae != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 1
	as = *(*float64)(unsafe.Add(b, uint32(a)+384))
	at = *(*float64)(unsafe.Add(b, uint32(a)+368))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_add(as, at)
j:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if N == 0 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = am
	Fn10004(m, l0, a+16, a)
	b = m.M
l:
	m.G0 = a + 2480
	return
a:
	return
d:
	if l == 1 {
		h = a + 416
		goto m
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = T
	Fn9067(m, a+384, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = a + 384
m:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 1
	aq = *(*float64)(unsafe.Add(b, uint32(h)))
	u = base.F64_div(aq, float64(100))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = u
	v = u
	goto e
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		i = 0
		goto n
	}
	w = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto o
	}
	x = g
p:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
n:
	j = i
	goto g
o:
	x = base.F64_add(g, w)
	goto p
h:
	W = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = X
	Fn9872(m, a+304, a+112)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	goto i
c:
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ai
	Fn9558(m, a+352, a+48, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	an = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ao
	goto l
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, f, F, G int32
	var H, I int32
	var c, g, d, J, K, h, L, N, i, j, O, P, Q, R, S, T int64
	var U, V, W, X, k, Y, Z, aa, ab, ac, ad, l, n, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var o, p, q, r, e, s float64
	t = m.G0
	b = t - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	g = 4691759464548663296
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	Fn9329(m, b+384, b+272, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	Fn8778(m, b+288, b+240)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(h+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+288))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn8800(m, b+368, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(k+-1) {
		goto j
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+368))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2480
	return
a:
	return
e:
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	Fn10157(m, b+336, b+208, 97168, 4203960)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9870(m, b+368, b+192, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
h:
	if h == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	x = Fn10003(m, b+224)
	a = m.M
	if x == 0 {
		goto f
	}
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C != 1 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ab
m:
	e = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	f = E + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+136))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = s
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = n
	if l != n {
		goto n
	}
	if base.F64_lt(e, s) == 0 {
		goto b
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto p
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
j:
	if k == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	B = Fn10003(m, b+112)
	a = m.M
	if B == 0 {
		goto b
	}
	goto g
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn9062(m, b+2464, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	F = Fn10149(m, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto b
	}
	goto o
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto c
k:
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
}
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, g, q, r, h, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E int32
	var c, F, G, f, H, I, J, K, L, N, O, P, d, Q, R, S int64
	var T, U, V, W, X, i, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, e, aq, ar, as, at, au, av int64
	var aw, j, k float64
	l = m.G0
	a = l - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+464)) < 131073 {
		goto d
	}
	Fn8678(m, a+464)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = G
	Fn10157(m, a+448, a+320, 710344, 5599896)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if f == 0 {
		goto e
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+448))
	g = base.I32_trunc_sat_f64_u(aw)
	if f != 7 {
		goto h
	}
	if g == 0 {
		goto e
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[11]))
	r = Fn10113(m, q+6263, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(r)
	h = base.I32_wrap_i64(f)
	if h == 81 {
		goto i
	}
	if h != 72 {
		goto j
	}
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	u = *(*int32)(unsafe.Add(b, uint32(t+g)+12))
	if u == s {
		goto k
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	Fn10157(m, a+400, a+160, 97256, 5599968)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Fn9870(m, a+416, a+144, a+128, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
f:
	m.G0 = a + 2512
	return
a:
	return
g:
	au = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e
	aq = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	Fn9106(m, a+416, a+208, a+192, a+176)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	Fn10157(m, a+384, a+48, 97256, 6305928)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ap
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
i:
	W = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = X
	Fn8778(m, a+352, a+304)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(i+-1) {
		goto m
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+352))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
	goto b
k:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	Fn8733(m, a+416, a+96, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
c:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ab
	Fn10157(m, a+400, a+272, 97256, 5600040)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ah
	Fn9870(m, a+416, a+256, a+240, a+224)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
m:
	if i == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	y = Fn10003(m, a+288)
	b = m.M
	if y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, h, p, q, C, D, E, i, j, k, F, G, r int32
	var d, H, I, J, s, K, L, N, O, P int32
	var f, Q, R, S, t, u, T, U, V, W, X, Y, e, Z, l, v int64
	var aa, ab, n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, g, as, at, au, av, w int64
	var aw, ax, ay, x, c, az, y, aA, o float64
	z = m.G0
	b = z - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aw)
	C = *(*int32)(unsafe.Add(a, uint32(p+q)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(C)
	i = p
	j = q
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	k = i + j
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = float64(-1)
k:
	c = base.F64_add(x, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = c
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = u
	if t != u {
		goto l
	}
	if base.F64_lt(c, ay) != 0 {
		goto e
	}
m:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2368
	return
a:
	return
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	Fn9872(m, b+272, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = E
	j = base.I32_trunc_sat_f64_u(ax)
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	if h != 72 {
		goto n
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_u(c)
o:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(H) <= uint32(d) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(I) <= uint32(d) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+J+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	o = base.F64_reinterpret_i64(e)
	n = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = o
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9870(m, b+2352, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = c
	goto k
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	F = Fn10149(m, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto m
	}
	goto e
n:
	if h&-129 != 67 {
		goto q
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9060(m, b+2352, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto r
	}
	r = 0
s:
	d = r
	goto o
r:
	r = -1
	goto s
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9878(m, b+240, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(j)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9424(m, b+2352, b+48, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	o = aA
	n = ab
	goto h
p:
	if e&4398046511104 == 0 {
		goto t
	}
	s = b + 2352
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	az = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	y = az
	l = Z
u:
	if base.I32_wrap_i64(l) != 0 {
		o = y
		n = l
		goto h
	}
	goto b
t:
	y = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = int64(uint64(e)>>43) & 255
	goto u
q:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn9878(m, b+2352, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	goto c
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, c, e, d, k, l, G, H, I, n, J, K, L int32
	var N, O, f, P, Q, o, R, S, T, g, h, p, U, V int32
	var q, r, W, i, s, t, X, Y, u, v, Z, w, x, j, y, z int64
	var A, aa, ab, B, ac, ad, ae, af, ag, C, ah, ai, aj, ak, al, am int64
	var an, ao, ap int64
	var aq, ar, as, at, au float64
	D = m.G0
	b = D - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = c + e
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c + k
	aq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	Fn10157(m, b+368, b+224, 129072, 2729616)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	s = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ar
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + I
	as = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = as
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10157(m, b+336, b+160, 129072, 2729688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	y = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn9870(m, b+336, b+144, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = at
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = Fn10113(m, L+451, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(N)
	O = Fn10115(m, 152856)
	a = m.M
	Fn9120(m, b+336, 2)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = c + base.I32_trunc_sat_f64_u(au)
	P = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(O)
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if o != 0 {
		goto e
	}
	R = Fn10115(m, 152888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(R)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9394(m, b+336, b+96, 2133024, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = Fn10049(m, T, 72)
	a = m.M
	h = c + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn10109(m, g, p, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(g)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9309(m, b+352, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto f
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto h
}
func Fn5133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, o, c, d, S, e, j, T, p, q, r, U, V int32
	var s, f, W, g, k, X, t, u, v, Y, Z, w, h, aa, i, l int32
	var ab, x, y, z, ac, A, ad, ae int32
	var B, af, ag, ah, ai, C, D, E, aj, ak, al, am, F, an, G, H int64
	var ao, ap, aq, ar, as, at, au, n, I, J, K, L, av, aw, ax, N int64
	var ay, az, O, aA, aB, aC, aD float64
	P = m.G0
	b = P - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 7 {
		goto h
	}
	d = o
i:
	if d == 0 {
		e = o
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = S
j:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + T
	q = j & 65535
	r = q << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	az = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn10157(m, b+208, b+128, 441560, 4005744)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if E != 1 {
		goto l
	}
	if base.F64_eq(O, float64(32)) != 0 {
		goto e
	}
b:
	w = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto m
	}
	h = w
n:
	if h == 0 {
		i = w
		goto o
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
o:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + ab
	y = l & 65535
	z = y << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	A = x + z + l&65528 + 8
	n = ar
p:
	aD = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	I = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn9876(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
		m.G0 = b + 2304
		return
	}
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ay)
	goto i
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn9162(m, b+208, b+144, 441472, 4005672)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto r
	}
	f = s
s:
	if f == 0 {
		g = s
		goto t
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
t:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + X
	u = k & 65535
	v = u << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	aB = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aB
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	if base.I32_wrap_i64(F) == 0 {
		goto q
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9166(m, b+208, b+96, 441560, b+80, 4005888, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if base.I32_wrap_i64(E) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(O) != 32 {
		goto b
	}
	goto e
r:
	f = base.I32_trunc_sat_f64_u(aA)
	goto s
g:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9162(m, b+208, b+112, 441472, 4005816)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
m:
	h = base.I32_trunc_sat_f64_u(aC)
	goto n
f:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn9162(m, b+208, b+64, 441968, 4005960)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	A = b + 208
	n = au
	goto p
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, k, c, e, z, f, i, A, l, n, o, B, C int32
	var D, E, F, G, p, g, H, h, j, I, q, r, s, J, K, L int32
	var N int32
	var d, O, P, Q, R, S, T, t, u, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, v int64
	var aE, aF, aG, aH float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = z
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[39])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + A
	n = i & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	aF = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn9933(m, b+272, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn10157(m, b+352, b+160, 139696, 6027576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	E = Fn10129(m, b+144, 98552, 18)
	a = m.M
	if E != 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn10157(m, b+336, b+128, 139696, 6027648)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	G = Fn10129(m, b+112, 98512, 12)
	a = m.M
	if G == 0 {
		goto k
	}
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	p = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = H
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[40])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + I
	r = j & 65535
	s = r << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	aH = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aH
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn10157(m, b+304, b+80, 597000, 6027792)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn10157(m, b+288, b+64, 596928, 6027864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2416
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aE)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn9162(m, b+272, b+256, 872040, 6027504)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
l:
	g = base.I32_trunc_sat_f64_u(aG)
	goto m
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9162(m, b+272, b+96, 872248, 6027720)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, k, c, e, z, f, i, A, l, n, o, B, C int32
	var D, E, F, G, p, g, H, h, j, I, q, r, s, J, K, L int32
	var N int32
	var d, O, P, Q, R, S, T, t, u, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, v int64
	var aE, aF, aG, aH float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = z
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + A
	n = i & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	aF = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn9933(m, b+272, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn10157(m, b+352, b+160, 139696, 6101736)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	E = Fn10129(m, b+144, 98552, 18)
	a = m.M
	if E != 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn10157(m, b+336, b+128, 139696, 6101808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	G = Fn10129(m, b+112, 98512, 12)
	a = m.M
	if G == 0 {
		goto k
	}
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	p = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = H
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + I
	r = j & 65535
	s = r << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	aH = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aH
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn10157(m, b+304, b+80, 597000, 6101952)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn10157(m, b+288, b+64, 596928, 6102024)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2416
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aE)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn9162(m, b+272, b+256, 872040, 6101664)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
l:
	g = base.I32_trunc_sat_f64_u(aG)
	goto m
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9162(m, b+272, b+96, 872248, 6101880)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, l, n, J, K, L, o, p, N, O, q, h, i, c, r int32
	var P, Q, s, R, t, S, u, v, w, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, x, y, j, z, A, aj, k int32
	var ak, al, am int32
	var d, e, f, B, an, ao, ap, aq, C, ar, as, at, au, av, aw, D int64
	var ax, ay, az, aA, aB, E, F, aC, aD, aE, aF, g, aG, aH, aI, aJ int64
	var aK int64
	var G, H, aL, aM float64
	_, _, _, _, _ = L, O, P, ad, al
	I = m.G0
	b = I - 2432
	m.G0 = b
	l = -1
	n = 0
i:
	if l == 1 {
		w = n
		goto c
	}
	if 33030144 <= uint32(b+368) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	if o < N {
		t = p
		goto e
	}
	O = 0
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	if q <= h {
		r = h
		goto j
	}
	i = h
k:
	if i != 0 {
		goto l
	}
	c = 8
m:
	if c < q {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	r = c
j:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	s = Fn8674(m, Q, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = s
	if s != 0 {
		goto n
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 2432
	return
o:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = am + -1
	goto f
a:
	ai = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if w != 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	B = 4694346821567250432
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	Fn9329(m, b+320, b+200, b+184)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn9603(m, b+336, b+168, b+152)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(C+-1) {
		goto s
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+336))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn8889(m, b+352, b+40, b+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
t:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn5611(m, l0, l1, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
e:
	S = *(*int32)(unsafe.Add(a, _consts[45]))
	u = S + t*164 + -164
	v = b + 236
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto c
n:
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	t = R
	goto e
l:
	c = i << 1
	goto m
u:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ae + -1
	aE = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn5612(m, l0, l1, b+216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if W != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aL))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Y)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 4607182418800017408
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ax != D {
		goto x
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(aM, float64(1)) == 0 {
		goto b
	}
y:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9878(m, b+352, b+72, b+56)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
s:
	if C == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto b
	}
	goto g
v:
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn9872(m, b+272, b+120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	goto w
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aa = Fn10149(m, b+104, b+88)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 1 {
		goto b
	}
	goto y
p:
	x = int32(aK)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 236
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A == 0 {
		goto h
	}
	if z == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == z {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn66(m, j, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l = k
	n = y
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = A
	goto A
}
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, C, D, h, f, E, F, i, G, H, I, J int32
	var K, L, j, k, d, N, l, O, P, n, g, Q, R, o, S, T int32
	var c int32
	var e, U, V, W, X, p, Y, Z, q, aa, ab, ac, ad, ae, af, ag int64
	var r, ah, ai, aj, s, ak, al, am, t, an, ao, ap, aq, ar int64
	var u, v, as, w, x, at, au, av float64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn10157(m, b+288, b+176, 183536, 5013456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Fn5789(m, b+2352, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(p+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn10157(m, b+272, b+96, 183536, 5013528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn5790(m, b+2352, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(r+-1) {
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
g:
	Fn9120(m, b+256, 2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = n + base.I32_trunc_sat_f64_u(av)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693975942551306240
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(R)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	if o != 0 {
		goto j
	}
	S = Fn10115(m, 666920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(S)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn9394(m, b+2352, b+16, 2423112, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = b + 256
b:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2368
	return
a:
	return
d:
	Fn9120(m, b+272, 2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = h + base.I32_trunc_sat_f64_u(as)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693974362003341312
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if i != 0 {
		goto k
	}
	G = Fn10115(m, 666744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(G)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn9394(m, b+2352, b+128, 2422824, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = b + 272
	goto b
h:
	if p == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	D = Fn10003(m, b+144)
	a = m.M
	if D == 0 {
		goto e
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	c = b + 272
	goto b
f:
	Fn5601(m, b+256, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 2
	Fn9120(m, b+240, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = k + base.I32_trunc_sat_f64_u(at)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693974705600724992
	au = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aj)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	if l != 0 {
		goto l
	}
	O = Fn10115(m, 666880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(O)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9394(m, b+2352, b+48, 2423040, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = b + 240
	goto b
i:
	if r == 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	K = Fn10003(m, b+64)
	a = m.M
	if K == 0 {
		goto g
	}
	goto f
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	c = b + 240
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	c = b + 256
	goto b
}
func Fn6027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, A, B, C, D, E, F int32
	var d, n, G, H, I, e, J, K, L, N, O, P, Q, f, g, o int64
	var R, S, T, U, p, V, W, X, h, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, i, ah, q, ai, aj, ak, al, am, r int64
	var an, j, k, l, ao, s, ap, t, aq, ar float64
	u = m.G0
	b = u - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	an = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	Fn9900(m, b+288, b+272, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if e == 0 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto d
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn10157(m, b+352, b+240, 221328, 4853256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn9870(m, b+288, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if f == 0 {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if f != 7 {
		g = f
		l = k
		goto e
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		g = f
		l = k
		goto e
	}
h:
	g = e
	l = j
e:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ao = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	Fn9901(m, b+288, b+176, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2432
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ap = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9900(m, b+288, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if h == 0 {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if h != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto f
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn10157(m, b+336, b+96, 221328, 4853328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn9870(m, b+368, b+80, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	i = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto k
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9901(m, b+288, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	goto j
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, e, c, t, u, v, k, f, w, l, x, y, z int32
	var g, A, n, B, C, D int32
	var d, E, F, G, H, I, J, K, L, N, O, P, Q, h, R, S int64
	var T, U, V, W, o, X, Y, Z, i, aa, ab, ac, ad, ae, af, ag int64
	var p, ah, ai, aj, j, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw float64
	q = m.G0
	b = q - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	aq = *(*float64)(unsafe.Add(a, uint32(c)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aq
	ar = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ar
	Fn9120(m, b+576, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	G = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	Fn9876(m, b+560, b+320, b+304, b+288, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	as = *(*float64)(unsafe.Add(a, uint32(c)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = as
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	at = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = at
	Fn9120(m, b+512, 2)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	Fn10157(m, b+496, b+256, 594824, 5455176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	R = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn9876(m, b+480, b+240, b+224, b+208, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 2
	Fn9120(m, b+464, k)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = e + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if l != 0 {
		goto c
	}
	x = Fn10115(m, 712480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(x)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn9394(m, b+384, b+176, 2470992, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9876(m, b+384, b+144, b+128, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn9120(m, b+448, 2)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = e + base.I32_trunc_sat_f64_u(aw)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = av
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if n != 0 {
		goto e
	}
	B = Fn10115(m, 712504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn9394(m, b+384, b+80, 2471064, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto f
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, v, h, T, i, l int32
	var U, w, x, y, V, W, X, Y int32
	var z, Z, aa, ab, ac, ad, ae, A, B, C, D, af, ag, ah, ai, aj int64
	var ak, E, F, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, G int64
	var aD, aE, aF, aG, aH, aI float64
	H = m.G0
	b = H - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	C = 4683252130767699968
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	Fn9870(m, b+208, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[54])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aG
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9881(m, b+208, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[55])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aI
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn10157(m, b+224, b+48, 141216, 3952104)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2320
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn9162(m, b+208, b+176, 444072, 3951888)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+208, b+112, 444040, 3951960)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9162(m, b+208, b+64, 443768, 3952032)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn6957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, f, i, e, d, B, j, C, D, E, F, G, k int32
	var l, H, I, J, n, K, L int32
	var c, o, p, q, N, O, P, Q, R, r, s, t, S, T, U, u int64
	var v, w, V, W, X, g, Y, Z, aa, ab, ac, ad, x, h, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av float64
	y = m.G0
	b = y - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 3
	e = Fn10114(m, l1, i)
	a = m.M
	d = f + e
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ar
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(i) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	as = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = as
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	at = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = at
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = f + B
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	au = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = au
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn10157(m, b+432, b+272, 721928, 5516304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn10157(m, b+416, b+256, 722080, 5516376)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9120(m, b+400, 2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = Fn10113(m, E+5946, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(F)
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn9217(m, b+352, b+240, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+l))) = k
	u = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn9432(m, b+352, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9876(m, b+464, b+144, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	n = f + J
	av = *(*float64)(unsafe.Add(a, uint32(n)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = av
	x = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn9876(m, b+352, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2528
	return
a:
	return
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn7127(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, c, v, w, x, y, z, A, B, C, D, E int32
	var F, G int32
	var f, H, g, I, d, J, K, L, N, O, P, h, Q, i, R, S int64
	var T, U, V, W, j, k, l, X, Y, Z, aa, ab, ac, ad, n, ae int64
	var o, p, e, af, ag, ah, ai, q int64
	var aj, ak, al, am, an, ao float64
	_ = x
	r = m.G0
	a = r - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+544)) < 131073 {
		goto b
	}
	Fn8678(m, a+544)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	c = u + l1
	H = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aj = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = H
	ak = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ak
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = I
	Fn10157(m, a+480, a+272, 127160, 5443800)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, _consts[11]))
	x = Fn10113(m, w+7278, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	J = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	L = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Fn7122(m, a+528, a+256, y, a+240, a+224, a+208, a+192)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = al
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	Q = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	Fn10157(m, a+512, a+176, 435984, 5443872)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	am = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	R = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	Fn10157(m, a+448, a+160, 131160, 5443944)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if S&4294967167 != 67 {
		goto d
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = U
c:
	j = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 4676634170280116224
	Fn10143(m, a+416, 3, a+320)
	b = m.M
	X = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ac
	Fn9870(m, a+368, a+128, a+112, a+96)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	an = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ad
	ao = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ao
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	Fn10157(m, a+368, a+80, 131176, 5444016)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	af = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	ah = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn7122(m, a+368, a+64, F, a+48, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G == 0 {
		q = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(b, uint32(l0))) = q
		m.G0 = a + 2592
		return
	}
a:
	return
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = W
	Fn9072(m, a+368, a+144)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, q, d, N, r, i, O, j, l, P, s, t, u int32
	var Q, v, f, k, R, c, w, S, T, U, V, W, X, Y, Z, aa int32
	var e, ab, ac, x, ad, ae, af, ag, n, ah, ai, aj, ak, al, am, y int64
	var an, ao, ap, aq, ar, as, at, au, z, A, B, av, o, C, D, E int64
	var aw, p, F, G, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, g, h, aH, H, I float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+288)) < 131073 {
		goto d
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	r = d + N
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(r)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	aF = *(*float64)(unsafe.Add(a, uint32(r)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ac == 7 {
		goto k
	}
	i = q
l:
	if i == 0 {
		j = q
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = O
m:
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(l)>>16) != j {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	s = d + P
	t = l & 65535
	u = t << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	v = s + u + l&65528 + 8
	n = ad
n:
	h = *(*float64)(unsafe.Add(a, uint32(v)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	f = b + 192
	k = b + 144
	R = m.G0
	c = R - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w == 6 {
		goto o
	}
	if w != 33 {
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(y+-1) {
		goto q
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+192))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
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
k:
	i = base.I32_trunc_sat_f64_u(aG)
	goto l
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn9162(m, b+208, b+160, 149184, 4231392)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	v = b + 208
	n = ag
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aH))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+256, 3)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn10157(m, b+240, b+112, 376, 4231464)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9306(m, b+208, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	o = B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	C = n + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto v
	}
	E = D
w:
	p = E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9895(m, b+224, b+64, b+48, b+32, 2, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto x
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn10004(m, l0, b+16, b)
	a = m.M
y:
	m.G0 = b + 2336
	return
q:
	if y == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	V = Fn10003(m, b+128)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
b:
	o = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	av = Fn9997(m, g)
	a = m.M
	o = av
	goto i
s:
	B = 9221120237041090560
	goto t
c:
	p = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	aw = Fn9997(m, h)
	a = m.M
	p = aw
	goto j
v:
	E = 9221120237041090560
	goto w
x:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto y
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, i, k, l, g, C, D, n, E, F, e, h, G int32
	var c, o, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var d, V, p, W, X, Y, Z, aa, ab, ac, ad, ae, q, af, ag, ah int64
	var ai, aj, ak, al, am, r, s, t, u, an, j, v, w, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, f, aD, x, y float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	aC = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn9120(m, b+336, 2)
	a = m.M
	f = *(*float64)(unsafe.Add(a, uint32(b)+336))
	l = base.I32_trunc_sat_f64_u(f)
	g = i + l
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694448182795436032
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if n != 0 {
		goto h
	}
	E = Fn10115(m, 721904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(E)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn9394(m, b+272, b+232, 2476536, b+216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	e = b + 256
	h = b + 200
	G = m.G0
	c = G - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	Fn8721(m, c+32, c+16)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(q+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(aD))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+320, 4)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn10157(m, b+304, b+168, 376, 5484984)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9306(m, b+272, b+152, b+136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	j = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9895(m, b+384, b+120, b+104, b+88, 1, b+248)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn10157(m, b+368, b+72, 721928, 5485056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if Q == 0 {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn9166(m, b+352, b+56, 721656, b+40, 5485128, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2448
	return
l:
	if q == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	K = Fn10003(m, b+184)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	an = Fn9997(m, f)
	a = m.M
	j = an
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto r
}
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, h, N, O, P, Q, i, d int32
	var e, R, f, g, S, j, k, l, T, U int32
	var c, n, o, V, W, p, X, Y, q, r, Z, aa, s, ab, ac, t int64
	var ad, ae, af, u, v, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, w, x, y, z, as, at int64
	var A, B, C, D, au, av, aw float64
	E = m.G0
	b = E - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+448)) < 131073 {
		goto e
	}
	Fn8678(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	n = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	Fn9906(m, b+384, b+256, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(p+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+384))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	h = L + l1
	au = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+416, b+160, 376, 3146496)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn8763(m, b+320, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	v = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9218(m, b+400, b+128, b+112, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	m.G0 = b + 2496
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = R
l:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[60])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + S
	k = g & 65535
	l = k << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aw = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aw
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
b:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	r = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	Fn9906(m, b+352, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(s+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+352))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto c
	}
	goto d
h:
	if p == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	I = Fn10003(m, b+224)
	a = m.M
	if I != 0 {
		goto c
	}
	goto b
m:
	if s == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	K = Fn10003(m, b+176)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
j:
	e = base.I32_trunc_sat_f64_u(av)
	goto k
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9162(m, b+288, b+48, 269720, 3146568)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, q, c, e, O, f, k, P, r, s, t, Q, R int32
	var u, g, S, h, l, T, v, w, x, U, V, n, y, i, W, j int32
	var o, X, z, A, B, Y, Z int32
	var d, aa, ab, ac, ad, ae, C, af, ag, ah, ai, aj, ak, al, D, E int64
	var am, an, ao, ap, F, aq, ar, as, at, G, H, au, av, aw, ax, ay int64
	var az int64
	var aA, aB, aC, aD, I, p, J, aE, aF float64
	K = m.G0
	b = K - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
j:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + P
	s = k & 65535
	t = s << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	aB = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aB
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto l
	}
	g = u
m:
	if g == 0 {
		h = u
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
n:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + T
	w = l & 65535
	x = w << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	aD = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aD
o:
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+240))
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if F != 1 {
		goto p
	}
	n = base.F64_eq(I, float64(123))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	J = float64(0)
	if base.F64_gt(p, J)|base.F64_lt(p, J) != 0 {
		goto q
	}
	y = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto r
	}
	i = y
s:
	if i == 0 {
		j = y
		goto t
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = W
t:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + X
	A = o & 65535
	B = A << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	aF = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aF
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	m.G0 = b + 2320
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aA)
	goto i
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn9162(m, b+192, b+176, 264848, 3382656)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aC)
	goto m
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn9162(m, b+192, b+128, 264936, 3382728)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
p:
	if base.I32_wrap_i64(F) != 1 {
		n = 0
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(I) == 123)
	goto e
r:
	i = base.I32_trunc_sat_f64_u(aE)
	goto s
f:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn9162(m, b+192, b+64, 293528, 3382800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, k, c, e, K, f, i, L, l, n, o, N, O int32
	var P, p, g, Q, h, j, R, q, r, s, S, T, t, U, V, W int32
	var X, Y int32
	var d, Z, aa, ab, ac, u, v, ad, ae, w, af, ag, ah, ai, aj, ak int64
	var x, al, y, am, an, z, A, ao, B, C, D, E, ap, aq, ar, as int64
	var at, au, av, aw int64
	var ax, ay, F, G, az, aA, aB float64
	H = m.G0
	b = H - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[64])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + L
	n = i & 65535
	o = n << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ay = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ay
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn9881(m, b+272, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(w+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+272))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
b:
	t = c + l1
	aB = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	A = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn10157(m, b+288, b+96, 376, 3622776)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn8763(m, b+240, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = 4687625163389272064
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn9218(m, b+304, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9881(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ax)
	goto i
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn9162(m, b+288, b+208, 309776, 3622560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = 0
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto n
	}
	g = p
o:
	if g == 0 {
		h = p
		goto p
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[65])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + R
	r = j & 65535
	s = r << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aA = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aA
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	if base.I32_wrap_i64(x) == 0 {
		goto m
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn9166(m, b+320, b+128, 263464, b+112, 3622704, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	if w == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	P = Fn10003(m, b+160)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
n:
	g = base.I32_trunc_sat_f64_u(az)
	goto o
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Fn9162(m, b+288, b+144, 245536, 3622632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, h, i, N, d, j, O float64
	var k, P, e, l, n, o, f, p, q, Q, R, r, s, S, T, U int64
	var V, W, X, t, u, Y, Z, v, w, aa, g, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	x = m.G0
	b = x - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Fn10157(m, b+432, b+288, 6328, 2664096)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	o = 4682089397221326848
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	p = 4682087747953885184
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+464, b+192, 97528, 2664168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	G = Fn10129(m, b+176, 107024, 12)
	a = m.M
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto h
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2528
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	if q == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	D = Fn10003(m, b+208)
	a = m.M
	if D != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(v == 0) == 0 {
		goto j
	}
	d = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	j = float64(0)
	if base.F64_gt(d, j)|base.F64_lt(d, j) != 0 {
		goto l
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+416, b+160, 6328, 2664240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	d = base.F64_convert_i32_u(base.B2i32(v == 7) & base.B2i32(base.I32_trunc_sat_f64_u(N) == 0))
	goto k
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn8082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, q, c, e, L, f, k, N, r, s, t, O, P int32
	var u, g, Q, h, l, R, v, w, x, S, T, U, V, y, i, W int32
	var j, n, X, z, A, B, Y, Z, aa int32
	var d, ab, ac, ad, ae, C, D, af, ag, ah, ai, aj, ak, al, am, E int64
	var F, an, ao, ap, aq, ar, as, at, au, av, aw, o, p, G, H, ax int64
	var ay, az, aA int64
	var aB, aC, aD, aE, aF, aG float64
	I = m.G0
	b = I - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto g
	}
	e = q
h:
	if e == 0 {
		f = q
		goto i
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[66])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + N
	s = k & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	aC = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aC
j:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9881(m, b+288, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	u = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto k
	}
	g = u
l:
	if g == 0 {
		h = u
		goto m
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[67])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + R
	w = l & 65535
	x = w << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	aE = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aE
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9881(m, b+240, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if U == 0 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9166(m, b+224, b+96, 127912, b+80, 3179688, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto p
	}
	i = y
q:
	if i == 0 {
		j = y
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = W
r:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[68])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + X
	A = n & 65535
	B = A << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	aG = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	G = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aB)
	goto h
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+224, b+192, 244960, 3179544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aD)
	goto l
d:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9162(m, b+224, b+144, 277016, 3179616)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = base.I32_trunc_sat_f64_u(aF)
	goto q
e:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn9162(m, b+224, b+64, 245008, 3179760)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, d, h, e, J, l, K, L, n, N, O, o, P int32
	var Q, R, S, p, T, U, V, W, X, Y, Z, q, r, s, c, t int32
	var u, aa, ab int32
	var f, v, w, x, ac, y, z, ad, ae, A, af, ag, ah, ai, aj, ak int64
	var al, B, am, C, an, D, E, ao, ap, aq, ar, g, as, i, at, F int64
	var au, av, aw int64
	var ax, ay, az, aA, aB, aC, j, aD, k, aE, aF float64
	G = m.G0
	b = G - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 1)
	a = m.M
	e = d + h
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	l = d + J
	ax = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ax
	v = 4684135863238524928
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9900(m, b+336, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ay
	y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto d
	}
	Fn10056(m, h)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + L
	az = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = az
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+304, b+160, 619616, 4636752)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + O
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	aA = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aA
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = Fn10113(m, P+7478, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(Q)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	p = d + S
	aB = *(*float64)(unsafe.Add(a, uint32(p)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aB
	B = int64(*(*uint8)(unsafe.Add(a, uint32(p)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn10157(m, b+240, b+80, 111736, 4636824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Fn3499(m, b+288, V, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn10157(m, b+272, b+48, 214592, 4636896)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn10157(m, b+240, b+32, 128032, 4636968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		i = g
		k = j
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		i = g
		k = j
		goto c
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	r = d + q
	as = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))))
	aD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	i = as
	k = aD
c:
	s = 5
	Fn9120(m, l0, s)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aC
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693569879163273216
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aF
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if u != 0 {
		goto f
	}
	aa = Fn10115(m, 619648)
	a = m.M
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aa)
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9394(m, b+240, b+16, 2376384, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	m.G0 = b + 2400
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto g
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K int32
	var c, d, L, N, O, e, P, Q, R, S, T, f, g, U, V, W int64
	var X, h, i, Y, Z, aa, ab, ac, ad, ae, af, j, k, l, ag, ah int64
	var n, o, ai, aj int64
	var p, ak, q, al, am, an float64
	r = m.G0
	b = r - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 33 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	if v != 0 {
		p = float64(87872)
		goto f
	}
	w = Fn9374(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(w)
f:
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	Fn9164(m, b+368, b+224, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ne(ak, float64(0)) != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	if z != 0 {
		q = float64(87808)
		goto g
	}
	A = Fn9358(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(A)
g:
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = q
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn9164(m, b+368, b+192, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	am = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(am, float64(0)) != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto j
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2448
	return
a:
	return
k:
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	G = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9034(m, b+368, b+240, 12, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto l
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	g = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9034(m, b+368, b+256, 11, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(al, float64(0)) != 0 {
		goto k
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4659096959817089024
	goto b
i:
	aa = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn10157(m, b+384, b+160, 102760, 5512560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9164(m, b+368, b+144, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	an = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(an, float64(0)) != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 4685522897156964352
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681419794640011264
	goto b
m:
	if j == 0 {
		goto o
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685522897156964352
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689017419987943424
	goto b
}
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, O, P, Q, i, j, n, o, R, S, p, q, d, T, r int32
	var U, V, f, h, W, c, s, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var e, k, ag, ah, ai, aj, ak, t, u, v, w, x, al, am, an, ao int64
	var ap, aq, ar, as, at, y, au, av, aw, ax, ay, az, aA, aB, z, A int64
	var B, C, aC, l, D, E, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var F, aL, G, H, I, J, g, aM, K, L float64
	N = m.G0
	b = N - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	Q = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, Q, 1)
	a = m.M
	n = i + j
	F = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = F
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(k)
	o = base.I32_wrap_i64(k)
	if 2 < uint32(o) {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = ai
	H = aL
i:
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn10113(m, R+6810, j)
	a = m.M
	I = base.F64_convert_i32_u(S)
	v = 6
	w = u
	J = H
j:
	p = 3
	Fn9120(m, b+304, p)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	q = base.I32_trunc_sat_f64_u(g)
	d = i + q
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(w)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683232889314213888
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = I
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	if r != 0 {
		goto k
	}
	U = Fn10115(m, 731776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(U)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9394(m, b+224, b+184, 2485968, b+168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	f = b + 208
	h = b + 152
	W = m.G0
	c = W - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if s == 6 {
		goto m
	}
	if s != 33 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	Fn8721(m, c+32, c+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(y+-1) {
		goto o
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+208))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn10056(m, j)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	if o == 6 {
		I = F
		v = k
		w = t
		J = G
		goto j
	}
	u = t
	H = G
	goto i
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aM))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+272, b+120, 376, 5504496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	A = z + -1
	if 3 < uint64(A) {
		goto b
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	B = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(B) {
		goto q
	}
	C = B
r:
	l = C
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto s
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
t:
	m.G0 = b + 2384
	return
o:
	if y == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aa = Fn10003(m, b+136)
	a = m.M
	if aa == 0 {
		goto f
	}
	goto e
b:
	l = z<<43 | base.I64_extend_i32_u(q) | -2251799813685248
	goto g
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	aC = Fn9997(m, g)
	a = m.M
	l = aC
	goto g
q:
	C = 9221120237041090560
	goto r
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto t
}
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, h, d, A, B, e, C int32
	var i, D, E, F int32
	var c, G, H, I, J, K, L, N, O, j, P, Q, k, l, R, S int64
	var n, T, U, V, W, X, Y, f, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, o, ai, aj, ak, g, al, am, an, ao, ap, aq int64
	var ar, p, q, as, at, au, av float64
	r = m.G0
	b = r - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	Fn10157(m, b+464, b+288, 183536, 5263152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+448, b+272, 593888, 5263224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn9900(m, b+480, b+256, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn10157(m, b+368, b+224, 692312, 5263296)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9886(m, b+352, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(n+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	as = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = as
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	at = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = at
	Fn9120(m, b+416, 2)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9876(m, b+400, b+160, b+144, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+368, b+96, 183536, 5263368)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn9120(m, b+384, 2)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = h + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = au
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	if i != 0 {
		goto g
	}
	D = Fn10115(m, 692400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(D)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9394(m, b+368, b+80, 2454432, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	m.G0 = b + 2544
	return
a:
	return
b:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
f:
	if n == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	z = Fn10003(m, b+176)
	a = m.M
	if z == 0 {
		goto d
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto h
}
func Fn8557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I int32
	var e, h, J, K, L, N, O, f, P, Q, R, S, i, T, U, j int64
	var V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, k, c, l, n, o, p, aq, ar int64
	var as, q, r, at float64
	s = m.G0
	b = s - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	as = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = as
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	Fn10157(m, b+544, b+320, 107536, 2928912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	Fn10157(m, b+512, b+304, 111656, 2928984)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	P = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn9870(m, b+464, b+288, b+272, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(i+-1) {
		goto d
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
e:
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	n = 4686536371999866880
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	Fn9118(m, b+432, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn10015(m, b+160)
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
b:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	at = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn10157(m, b+528, b+144, 185856, 2929056)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn10157(m, b+496, b+128, 111656, 2929128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn9876(m, b+480, b+112, b+96, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9166(m, b+336, b+48, 111656, b+32, 2929200, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2624
	return
d:
	if i == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	z = Fn10003(m, b+240)
	a = m.M
	if z != 0 {
		goto e
	}
	goto b
f:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto h
}
func Fn8768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, A, B, Y, Z, C, D, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, E, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var F, s, i, G, H, ay, az, I, J, aA, aB, aC, f, aD, aE int64
	var aF, b, aG, aH, aI, aJ, aK, t, K, aL, L, j, aM, aN, o, g int32
	var N, aO, u, O, v, P, e, aP, c, aQ, Q, aR, R, k, w, aS int32
	var aT, aU, aV, S, l, T, aW, p, q, x, U, V, W, X, y, aX int32
	var aY, aZ, a0 int32
	var a1, a2, z, a3, a4, r, d, a5, h float64
	n = 0
	aF = m.G0
	b = aF - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG != 32 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 6 {
		goto m
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI == 6 {
		goto n
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l3))) = B
n:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn9172(m, b+240, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aK != 6 {
		goto e
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(a1) != 87832 {
		goto e
	}
	t = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	L = Fn10049(m, aL, 32)
	a = m.M
	j = K + L
	C = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = C
	D = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(j))) = D
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = C
	*(*uint8)(unsafe.Add(a, uint32(j)+34)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 32
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(L)
	o = t
	g = K
o:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	N = 128
	aO = 0
	u = Fn9480(m, b+N, b+112, aO)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	O = 1
	v = Fn9480(m, b+96, b+80, O)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(g+u)+33)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(g+v)+33)) = uint8(o)
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	P = b + 208
	e = b + 64
	aP = m.G0
	c = aP - N
	m.G0 = c
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = E
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(e)))
	Q = aQ + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(Q)+34)) = uint8(O)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+32)))
	switch aR {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	Fn9170(m, c+112, c+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	Fn9479(m, c+96, v, c)
	a = m.M
f:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(P))) = F
	m.G0 = c + 128
	if o == 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if 80 < k {
		goto s
	}
	if k == 67 {
		goto g
	}
	if k != 72 {
		goto h
	}
	z = float64(0)
	s = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	w = g + base.I32_trunc_sat_f64_u(a3)
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS == 0 {
		h = z
		f = s
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aT == 0 {
		h = z
		f = s
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+aU)))
	if i == 0 {
		h = z
		f = s
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto t
	}
	h = base.F64_reinterpret_i64(i)
	f = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
u:
	m.G0 = b + 256
	return
l:
	Fn10017(m, 42, 54368)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn8769(m, b+224, b+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 1
	g = aN
	goto o
q:
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ar
	Fn9170(m, c+112, c+80)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = at
	Fn9479(m, c+96, u, c+64)
	a = m.M
	goto f
p:
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = an
	R = c + 96
	Fn9039(m, R, c+48, u)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	Fn8917(m, R, c+32, v)
	a = m.M
	goto f
r:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto u
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	h = a5
	f = aC
	goto a
h:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9290(m, b+208, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto d
v:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = g + base.I32_trunc_sat_f64_u(a4)
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != -1 {
		y = T
		goto i
	}
	r = float64(0)
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g+(aW-p)+-4)))
	if q < 0 {
		d = r
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < x {
		goto w
	}
	if q < p {
		d = r
		goto c
	}
	U = q - p
	if 0 <= U {
		V = U
		goto j
	}
	d = r
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	y = base.I32_trunc_sat_f64_s(d)
i:
	if y != 0 {
		goto x
	}
	h = float64(0)
	f = 0
	goto a
t:
	if i&4398046511104 == 0 {
		goto y
	}
	S = b + 208
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	goto d
g:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9060(m, b+208, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto d
s:
	if k == 81 {
		goto v
	}
	if k != 195 {
		goto h
	}
	goto g
y:
	h = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	f = int64(uint64(i)>>43) & 255
	goto a
j:
	d = base.F64_convert_i32_u(V)
	goto c
w:
	if q < x+p {
		d = r
		goto c
	}
	V = x
	goto j
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto z
	}
	W = 2147483647
A:
	if base.F64_ne(d, d) != 0 {
		goto B
	}
	X = W
C:
	y = X
	goto i
z:
	W = -2147483648
	goto A
B:
	X = 0
	goto C
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX)+4)))
	h = base.F64_convert_i32_u(aY)
	f = 1
	goto a
}
func Fn9119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, n, E, F, f, g, G, e, o, h, p, H, I, J, i int32
	var q, K, L, N, r, j, O, P, c, Q, R int32
	var k, l, d, S, T, U, V, W, X, s, t, Y, Z, aa, ab, ac int64
	var ad, u, v, ae, af, w, ag, ah, ai, aj, x, ak, al, am, an, ao int64
	var ap, aq, ar int64
	var as, at, au, av, y, z, aw, A, B, C float64
	D = m.G0
	b = D - 272
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto m
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(as)
	if k != 7 {
		goto e
	}
	if n != 0 {
		goto e
	}
m:
	E = Fn9404(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(E)
f:
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(au)
	if base.B2i32(s != 6)|base.B2i32(e != 87800) != 1 {
		goto g
	}
	o = 0
	if base.B2i32(s != 0)|base.B2i32(e != o) == o {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h&-129 == 67 {
		goto c
	}
	if h < 6 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(av) != p) == p {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		c = l2
		goto a
	}
	if e != 87800 {
		goto h
	}
	c = l2
a:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 272
	return
g:
	Fn10017(m, 42, 63392)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 4816)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = base.I32_wrap_i64(k)
	if f < 6 {
		goto j
	}
	if base.B2i32(n == 0)&base.B2i32(f == 7) != 0 {
		goto j
	}
	if f|128 != 195 {
		goto f
	}
j:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto i
	}
	if l != 7 {
		goto o
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto i
	}
o:
	g = base.I32_wrap_i64(l)
	if uint32(g+-1) < 2 {
		goto k
	}
	if g == 195 {
		goto k
	}
	if g != 67 {
		goto p
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn8968(m, b+224, b+192, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = X
	goto f
b:
	return
p:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	goto q
c:
	Fn9120(m, b+240, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 7
	aw = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aw))
	u = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn9303(m, b+224, b+144, b+128, 132808088)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = A
	i = base.I32_wrap_i64(w)
	if i&-129 == 67 {
		goto l
	}
	if i < 6 {
		goto l
	}
	q = 0
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(A) == q) == q {
		goto r
	}
l:
	K = Fn9357(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
r:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9306(m, b+224, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto s
	}
	r = b + 256
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		c = r
		goto a
	}
	if e != 87800 {
		goto d
	}
	c = r
	goto a
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9117(m, b+256, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = l2
	goto a
n:
	if t == 0 {
		c = l2
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	H = Fn10003(m, b+32)
	a = m.M
	if H == 0 {
		c = l2
		goto a
	}
	if e == 87800 {
		c = l2
		goto a
	}
	goto h
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9117(m, b+224, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = b + 256
	goto a
s:
	j = b + 256
	if x == 0 {
		c = j
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	O = Fn10003(m, b+80)
	a = m.M
	if O == 0 {
		c = j
		goto a
	}
	if e == 87800 {
		c = j
		goto a
	}
	goto d
	goto d
}
func Fn9224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, j, r, C, O, P, aq, Q, s, ar, t, u, R, k int32
	var S, T, l, D, as, E, F, at, U, V, W, i, X, G, au, av int32
	var aw, Y, ax, ay, az, aA, aB, aC, Z, aa, aD, ab, H, aE, ac, ad int32
	var aF, ae, v, aG, w, x, af, n, ag, ah, o, I, aH, J, K, aI int32
	var ai, aj, aJ, aK, aL int32
	var p, g, aM, y, aN, z, e, L, aO, aP, ak, aQ, q, aR, A, aS float64
	var B, f, aT, d float64
	var aU, al, aV, aW, aX, aY, aZ, N, h, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, am, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, c, an int64
	ao = m.G0
	b = ao - 208
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 1 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < j {
		goto y
	}
	if j == 67 {
		goto i
	}
	if j != 72 {
		goto j
	}
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto k
	}
	i = base.I32_trunc_sat_f64_u(p)
z:
	if 2147483646 < uint32(i) {
		goto l
	}
	if base.F64_ne(p, base.F64_convert_i32_u(i)) != 0 {
		goto l
	}
	L = float64(0)
	N = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = X + base.I32_trunc_sat_f64_u(aO)
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(au) <= uint32(i) {
		d = L
		c = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(av) <= uint32(i) {
		d = L
		c = N
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = *(*int64)(unsafe.Add(a, uint32(X+aw+i<<3)))
	if h == 0 {
		d = L
		c = N
		goto a
	}
	if 18444492273895866367 < uint64(h) {
		goto A
	}
	d = base.F64_reinterpret_i64(h)
	c = 1
a:
	if c == 0 {
		goto f
	}
	if c != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto m
	}
f:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
B:
	m.G0 = b + 208
	return
n:
	Fn10017(m, 42, 25984)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if base.I32_wrap_i64(c) != 6 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto B
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = aT
	c = bm
	goto a
x:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	Fn9290(m, b+192, b+160, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
j:
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn9290(m, b+192, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto c
C:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto o
	}
	H = base.I32_trunc_sat_f64_u(q)
D:
	if base.F64_ne(q, base.F64_convert_i32_u(H)) != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(aR))))
	if ac != -1 {
		aj = ac
		goto E
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	ad = b + 128
	A = float64(0)
	aF = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(ad)))
	v = ae + base.I32_trunc_sat_f64_u(aS)
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(ae+(aG-w)+-4)))
	if x < aF {
		f = A
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < af {
		K = af
		goto p
	}
	bd = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	n = base.I32_wrap_i64(bd)
	if 83 <= n {
		goto F
	}
	o = 1
g:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		f = A
		goto d
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(o)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto q
	}
	J = base.I32_trunc_sat_f64_s(B)
H:
	if J < 0 {
		f = A
		goto d
	}
	K = J
p:
	f = base.F64_convert_i32_u(K)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ai = base.I32_trunc_sat_f64_s(f)
I:
	aj = ai
E:
	if uint32(aj) <= uint32(H) {
		goto f
	}
	goto n
s:
	if (base.F64_lt(g, float64(0))|base.F64_ge(g, base.F64_convert_i32_s(V))^-1)&base.F64_eq(base.F64_trunc(ak), g) != 0 {
		goto J
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn9290(m, b+176, b+80, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = aQ
	c = ba
	goto a
t:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ak = aP
	goto s
K:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	Fn9062(m, b+192, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto t
k:
	if base.F64_gt(p, float64(0)) != 0 {
		goto L
	}
	W = 0
M:
	i = W
	goto z
i:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(aM)
	O = *(*int32)(unsafe.Add(a, uint32(r+C)))
	if O != -1 {
		V = O
		goto N
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	P = b + 112
	y = float64(0)
	aq = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(P)))
	s = Q + base.I32_trunc_sat_f64_u(aN)
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(Q+(ar-t)+-4)))
	if u < aq {
		e = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < R {
		F = R
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(P)+8))
	k = base.I32_wrap_i64(aX)
	if 83 <= k {
		goto O
	}
	l = 1
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < D {
		goto P
	}
	if u < t {
		e = y
		goto e
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(l)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto v
	}
	E = base.I32_trunc_sat_f64_s(z)
Q:
	if E < 0 {
		e = y
		goto e
	}
	F = E
u:
	e = base.F64_convert_i32_u(F)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	U = base.I32_trunc_sat_f64_s(e)
R:
	V = U
N:
	if al == 1 {
		ak = g
		goto s
	}
	if base.I32_wrap_i64(al) != 1 {
		goto K
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	goto t
y:
	if j == 81 {
		goto C
	}
	if j != 195 {
		goto j
	}
	goto i
O:
	if !(85 <= uint32(k)) {
		l = 2
		goto h
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto h
	}
	if k == 90 {
		goto S
	}
	S = 8
T:
	if k == 89 {
		goto U
	}
	T = S
V:
	l = T
	goto h
S:
	S = 4
	goto T
U:
	T = 2
	goto V
v:
	as = Fn10005(m, z)
	a = m.M
	E = as
	goto Q
P:
	if D*l+t <= u {
		F = D
		goto u
	}
	e = y
	goto e
w:
	at = Fn10005(m, e)
	a = m.M
	U = at
	goto R
L:
	W = -1
	goto M
l:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn9290(m, b+192, b+48, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto c
A:
	if h&4398046511104 != 0 {
		Y = b + 192
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	c = int64(uint64(h)>>43) & 255
	goto a
b:
	return
J:
	am = 195
	if aU == am {
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(base.F64_add(g, base.F64_convert_i32_u(C))))+4)))
		d = base.F64_convert_i32_u(aA<<3 + 704)
		c = am
		goto a
	}
	aB = 1
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	Z = Fn10049(m, aC, 67)
	a = m.M
	aa = r + Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(g, g), base.F64_convert_i32_u(C))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(aD)
	d = base.F64_convert_i32_u(Z)
	c = 67
	goto a
o:
	if base.F64_gt(q, float64(0)) != 0 {
		goto W
	}
	ab = 0
X:
	H = ab
	goto D
W:
	ab = -1
	goto X
F:
	if !(85 <= uint32(n)) {
		o = 2
		goto g
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto g
	}
	if n == 90 {
		goto Y
	}
	ag = 8
Z:
	if n == 89 {
		goto aa
	}
	ah = ag
ab:
	o = ah
	goto g
Y:
	ag = 4
	goto Z
aa:
	ah = 2
	goto ab
q:
	aH = Fn10005(m, B)
	a = m.M
	J = aH
	goto H
G:
	if I*o+w <= x {
		K = I
		goto p
	}
	f = A
	goto d
r:
	aI = Fn10005(m, f)
	a = m.M
	ai = aI
	goto I
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, e, j, d, q, O, P, Q, R, r, S, T, s, U, V int32
	var k, W, X, Y, Z, aa, ab, ac, l, f, t, n, ad, u, v, w int32
	var ae, af, x, ag, ah, ai, aj, ak, al int32
	var g, y, z, A, am, an, ao, ap, aq, ar, as, h, at, B, au, C int64
	var av, aw, D, ax, ay, az, aA, c, aB, aC, E, aD, F, aE, o, aF int64
	var aG, aH, aI, aJ, aK int64
	var aL, G, aM, aN, p, aO, H, I, J, aP, K, i, aQ, aR, L float64
	N = m.G0
	b = N - 192
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aL)
	if g != 7 {
		goto k
	}
	if e == 0 {
		goto d
	}
k:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = base.I32_wrap_i64(y)
	if j < 6 {
		goto e
	}
	if j&-129 == 67 {
		goto e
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
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	q = base.I32_wrap_i64(A)
	if q == 7 {
		goto f
	}
	if q != 33 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn9297(m, b+160, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = ap
	p = aM
m:
	if base.I32_wrap_i64(h) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	B = h
	H = p
n:
	if j != base.I32_wrap_i64(B) {
		goto o
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto b
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	s = base.I32_wrap_i64(C)
	if s == 7 {
		goto h
	}
	if s != 33 {
		goto p
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn8776(m, b+176, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = float64(0)
	k = base.F64_gt(I, J) | base.F64_lt(I, J) ^ 1
i:
	K = base.F64_convert_i32_u(k)
r:
	if base.F64_ne(K, float64(0)) != 0 {
		goto s
	}
t:
	aa = Fn9364(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 7 {
		goto u
	}
	if aa == e {
		goto v
	}
u:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y
	i = G
w:
	l = base.I32_trunc_sat_f64_u(i)
	if c != 7 {
		goto x
	}
	if l == 0 {
		goto c
	}
x:
	if c != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	n = 1
z:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9295(m, b+176, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	if base.I32_wrap_i64(E) == 7 {
		goto A
	}
	x = n
B:
	Fn9435(m, b+128, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = aE
	L = aR
C:
	if o != 0 {
		c = o
		i = L
		goto w
	}
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9306(m, b+176, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 192
	return
d:
	Fn10017(m, 42, 3592)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 3632)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 3680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 3736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9435(m, b+144, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+144))
	B = at
	H = aO
	goto n
f:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = R + base.I32_trunc_sat_f64_u(aN)
	as = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = as
	p = base.F64_convert_i32_s(S)
	goto m
l:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9295(m, b+176, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Q != 7 {
		goto g
	}
	goto f
a:
	return
h:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(aP))+4)))
	K = base.F64_convert_i32_u(Z & 1)
	goto r
p:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9295(m, b+160, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if X != 7 {
		goto t
	}
	goto h
q:
	if base.B2i32(D == 0) != 0 {
		k = 1
		goto i
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	V = Fn10003(m, b+64)
	a = m.M
	k = base.B2i32(V == 0)
	goto i
D:
	Fn10017(m, 42, 3784)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = ac + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if F == 0 {
		x = v
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	o = F
	L = base.F64_convert_i32_s(ae)
	goto C
y:
	f = base.I32_wrap_i64(c)
	if f != d {
		goto E
	}
	if l == e {
		goto D
	}
E:
	if f == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	t = 7
	if f == t {
		u = l
		v = t
		goto j
	}
	n = f
	goto z
A:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = base.I32_trunc_sat_f64_u(aQ)
	v = n
	goto j
}
func Fn9436(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, w, ar, as, l, at, K, n, L, N, O, au, d, h, av int32
	var aw, ax, x, ay, P, y, o, az, aA, Q, aB, aC, aD, aE, R, S int32
	var z, p, aF, aG, aH, T, aI, e, i, aJ, aK, aL, A, aM, U, B int32
	var q, aN, aO, V, aP, aQ, aR, aS, r, W, X, C, D, Y, aT, Z int32
	var aU, aV, E, aa, aW, aX, aY, aZ, a0, ab, ac, ad int32
	var s, a1, a2, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, bc, bd, af int64
	var be, bf, bg, bh, bi, bj, t, bk, bl, bm, bn int64
	var bo, ag, ah, bp, F, bq, br, f, G, ai, aj, j, bs, bt, g, H float64
	var ak, al, k, u, am, I, v, an, J, c, ao, ap float64
	_, _, _, _, _, _ = aw, aB, aE, aK, aP, aS
	aq = m.G0
	b = aq - 144
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto l
	}
	if w == 67 {
		goto m
	}
	if w != 0 {
		goto f
	}
	Fn10017(m, 42, 6920)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(F))))
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(aa)
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX != 1 {
		goto o
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = bq
p:
	G = float64(0)
	if base.F64_gt(f, G)|base.F64_lt(f, G) != 1 {
		j = G
		goto c
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	j = f
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ != 1 {
		goto r
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = bs
s:
	H = float64(0)
	if base.F64_gt(g, H)|base.F64_lt(g, H) != 1 {
		k = H
		goto d
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	k = g
d:
	u = base.F64_convert_i32_s(aa)
	am = float64(0)
	if base.F64_lt(j, am) != 0 {
		goto u
	}
	I = j
v:
	if base.F64_gt(I, u) != 0 {
		goto w
	}
	v = I
x:
	an = float64(0)
	if base.F64_lt(k, an) != 0 {
		goto y
	}
	J = k
z:
	if base.F64_gt(J, u) != 0 {
		goto A
	}
	c = J
B:
	if base.F64_gt(v, c) != 0 {
		goto C
	}
	ao = c
	ap = v
D:
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9567(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
E:
	Fn10017(m, 42, 6920)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aU
	F = bp
	goto b
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1&4294967167 != 67 {
		goto F
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
G:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at != 195 {
		E = l
		F = ag
		goto b
	}
	K = l + base.I32_trunc_sat_f64_u(ag)
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = n << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto H
	}
	O = 67
	au = m.G0
	d = au - 32
	m.G0 = d
	h = N
g:
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	if av != 0 {
		goto I
	}
	Fn10023(m)
	a = m.M
	goto g
l:
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto E
	}
	goto f
a:
	return
F:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	Fn9072(m, b+128, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto G
e:
	W = l + r
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	if n == 0 {
		goto J
	}
	X = 4
	C = W + X
	D = K + X
	Y = n
K:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aT)
	Z = Y + -1
	if Z != 0 {
		C = C + 2
		D = D + 1
		Y = Z
		goto K
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	ah = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ah
	E = l
	F = ah
	goto b
H:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[81]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[7]))))
	z = R * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aF) <= uint32(p) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = p + S
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = 67
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(p)>>4)))) = uint8(aH)
	r = p
	goto e
M:
	r = Q
	goto e
N:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bb = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bb) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[84]))
	aE = Fn9991(m, aD, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = o + P
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(o)>>4)))) = uint8(O)
	Q = o
	goto h
I:
	aw = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[85]))
	a9 = *(*int64)(unsafe.Add(a, _consts[86]))
	ae = a8 + a9
	ba = Fn10050(m)
	a = m.M
	if ae < ba {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn10051(m, ae)
	a = m.M
P:
	if !(uint32(h) < 8193) {
		ax = Fn10052(m, h, O)
		a = m.M
		Q = ax
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[81]))))
	ay = Fn10048(m, x)
	a = m.M
	if ay == 0 {
		goto N
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	y = x * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(az) <= uint32(o) {
		h = P
		goto g
	}
	goto O
L:
	T = 67
	aI = m.G0
	e = aI - 32
	m.G0 = e
	i = S
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aJ != 0 {
		goto Q
	}
	Fn10023(m)
	a = m.M
	goto i
R:
	r = V
	goto e
S:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	bf = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bf) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[84]))
	aS = Fn9991(m, aR, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = q + U
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(q)>>4)))) = uint8(T)
	V = q
	goto j
Q:
	aK = 0
	bc = *(*int64)(unsafe.Add(a, _consts[85]))
	bd = *(*int64)(unsafe.Add(a, _consts[86]))
	af = bc + bd
	be = Fn10050(m)
	a = m.M
	if af < be {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn10051(m, af)
	a = m.M
U:
	if !(uint32(i) < 8193) {
		aL = Fn10052(m, i, T)
		a = m.M
		V = aL
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[81]))))
	aM = Fn10048(m, A)
	a = m.M
	if aM == 0 {
		goto S
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[7]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	if uint32(aN) <= uint32(q) {
		i = U
		goto i
	}
	goto T
o:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	Fn9062(m, b+128, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = br
	goto p
q:
	ai = float64(0)
	aj = base.F64_trunc(f)
	if base.F64_eq(aj, ai) != 0 {
		j = ai
		goto c
	}
	j = aj
	goto c
r:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	Fn9062(m, b+128, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = bt
	goto s
t:
	ak = float64(0)
	al = base.F64_trunc(g)
	if base.F64_eq(al, ak) != 0 {
		k = ak
		goto d
	}
	k = al
	goto d
C:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ad = base.I32_trunc_sat_f64_s(c)
V:
	ao = v
	ap = base.F64_convert_i32_s(ad)
	goto D
u:
	I = am
	goto v
w:
	v = u
	goto x
y:
	J = an
	goto z
A:
	c = u
	goto B
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto W
	}
	ab = 2147483647
X:
	if base.F64_ne(c, c) != 0 {
		goto Y
	}
	ac = ab
Z:
	ad = ac
	goto V
W:
	ab = -2147483648
	goto X
Y:
	ac = 0
	goto Z
}
func Fn9751(m *base.Module, l0 int32) {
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
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(D-(a+512)) < 131073 {
		goto b
	}
	Fn8678(m, a+512)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	p = 4698006580380041216
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	q = 4697488263726759936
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
	Fn9732(m, a+496, a+240, a+224, a+208)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 4698010737908383744
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	s = 67
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	t = 4697488263726759936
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
	Fn9732(m, a+496, a+192, a+176, a+160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 4698044582250676224
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	w = 4697488263726759936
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
	Fn9732(m, a+496, a+144, a+128, a+112)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = 4698046437676548096
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = x
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i
	y = 4697488263726759936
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
	Fn9732(m, a+496, a+96, a+80, a+64)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = 4698048911577710592
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	A = 4697488229367021568
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	Y = *(*float64)(unsafe.Add(b, uint32(a)+496))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+504))
	Fn9644(m, a+496, a+48, a+32)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+496))
	R = *(*int64)(unsafe.Add(b, uint32(a)+504))
	l = 5
	Fn9120(m, l0, l)
	b = m.M
	n = *(*int32)(unsafe.Add(b, _consts[0]))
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
	o = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[87])))
	if o != 0 {
		goto c
	}
	K = Fn10115(m, 1233784)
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
	Fn9394(m, a+496, a+16, 6332352, a)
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
