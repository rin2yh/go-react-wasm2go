package p271

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p270"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, l, I, J, K, L, N int32
	var O, n, o, P, g, Q, p, R, S int32
	var c, q, T, U, h, V, W, X, Y, Z, aa, ab, r, ac, ad, ae int64
	var af, ag, i, ah, ai, aj, ak, al, am, an, ao, ap, d, aq, ar, as int64
	var at, s, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var t, aI, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS int64
	var aT, aU, j, aV, aW, aX, e, aY, aZ, a0, a1, f, v, k, w, x float64
	var y, a2 float64
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = q
	j = float64(0)
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9936(m, b+368, b+320, b+304, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if ab != 1 {
		goto e
	}
	if U != 1 {
		goto e
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	aV = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_add(aV, aU)
	i = r
j:
	if h&4294967167 != 67 {
		goto k
	}
	if i&4294967167 != 67 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn10122(m, b+336, b+208, b+192)
	a = m.M
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = ap
	e = aX
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = e
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	if T != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aT))))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(G)
	l = 1
o:
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if av != 1 {
		goto f
	}
	if l == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	aY = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(aY, aZ)
p:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9890(m, l4, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn9067(m, b+400, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if L != 4 {
		goto q
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Fn9010(m, b+336, 1, float64(0), a0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn9010(m, b+384, 1, a1, float64(1))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
r:
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(t+-1) {
		goto s
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+384))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		h = d
		j = e
		goto d
	}
g:
	if d&-129 != 67 {
		goto t
	}
	g = -32
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if Q != base.I32_trunc_sat_f64_u(e) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = 0
v:
	p = g + 4
	if p != 0 {
		g = p
		goto u
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn9937(m, b+336, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	if d != 1 {
		goto h
	}
	if u != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(e, a2)
i:
	m.G0 = b + 2496
	return
a:
	return
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9558(m, b+352, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	i = ag
	goto j
b:
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn9559(m, b+336, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
k:
	if h != 1 {
		goto b
	}
	if i != 1 {
		goto b
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = 1
	e = base.F64_add(j, aW)
	goto m
n:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn9872(m, b+336, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	l = base.B2i32(s == 1)
	goto o
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn9558(m, b+416, b+160, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
q:
	f = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(o ^ -1)
	goto r
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		n = 0
		goto y
	}
	v = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), v)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto z
	}
	w = k
A:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
y:
	o = n
	goto x
z:
	w = base.F64_add(k, v)
	goto A
s:
	if t == 0 {
		goto g
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	P = Fn10003(m, b+64)
	a = m.M
	if P != 0 {
		h = d
		j = e
		goto d
	}
	goto g
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9558(m, l0, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, d, e, I, f, i, J, o, p, q, K, L int32
	var r, g, N, h, j, O, s, t, u, P, Q, v, R, S, T, U int32
	var V, W, X, Y int32
	var c, Z, aa, ab, ac, ad, ae, k, l, w, x, af, ag, ah, ai, aj int64
	var ak, y, z, al, am, A, an, ao, B, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C int64
	var aZ, a0, a1, a2, a3, D, E float64
	F = m.G0
	b = F - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab == 7 {
		goto g
	}
	e = n
h:
	if e == 0 {
		f = n
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
i:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + J
	p = i & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	a0 = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	w = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Fn9870(m, b+416, b+352, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah == 7 {
		goto k
	}
	g = r
l:
	if g == 0 {
		h = r
		goto m
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = N
m:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + O
	t = j & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	a2 = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	Fn9881(m, b+416, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	a3 = *(*float64)(unsafe.Add(a, uint32(v)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	if A != 6 {
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn8778(m, b+384, b+176)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(B+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9870(m, b+464, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
r:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn226(m, b+416, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
t:
	m.G0 = b + 2576
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aZ)
	goto h
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	Fn9162(m, b+416, b+368, 444072, 3850296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(a1)
	goto l
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	Fn9162(m, b+416, b+304, 444040, 3850368)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
o:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn10157(m, b+432, b+256, 96720, 6220536)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn9876(m, b+480, b+240, b+224, b+208, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn10157(m, b+448, b+144, 96720, 3850440)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9876(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
p:
	if B == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	R = Fn10003(m, b+160)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
s:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto t
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, d, g, h, O, P, Q, R, j, e, S, f, i int32
	var T, k, l, n, U, V, W, X, Y, Z, aa, o, p, ab, ac, ad int32
	var ae, af int32
	var c, q, r, s, ag, ah, t, ai, aj, u, v, ak, al, w, am, an int64
	var ao, ap, aq, ar, as, at, x, y, z, au, av, aw, ax, ay, A, az int64
	var aA, aB, aC, aD, aE, B, aF, aG, aH, C, D, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR int64
	var aS, E, F, G, H, aT, aU, I, J, aV float64
	K = m.G0
	b = K - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+528)) < 131073 {
		goto f
	}
	Fn8678(m, b+528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = d + g
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = aS
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	s = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Fn9906(m, b+432, b+320, b+304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(t+-1) {
		goto i
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+432))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	j = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto j
	}
	e = j
k:
	if e == 0 {
		f = j
		goto l
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = S
l:
	if f == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(i)>>16) != f {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + T
	l = i & 65535
	n = l << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	aU = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aU
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = Fn10113(m, V+2440, g)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(W)
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn9870(m, b+512, b+208, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(A+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	p = d + o
	aV = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aV
	B = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	Fn10157(m, b+464, b+112, 376, 3618456)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn8763(m, b+352, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = 4688602216909504512
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn9218(m, b+448, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2576
		return
	}
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	v = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Fn9906(m, b+400, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(w+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
	goto b
i:
	if t == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	P = Fn10003(m, b+288)
	a = m.M
	if P != 0 {
		goto d
	}
	goto c
p:
	if w == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	R = Fn10003(m, b+240)
	a = m.M
	if R == 0 {
		goto b
	}
	goto d
j:
	e = base.I32_trunc_sat_f64_u(aT)
	goto k
g:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn9162(m, b+368, b+224, 308248, 3618240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn9166(m, b+496, b+144, 127936, b+128, 3618384, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	if A == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Y = Fn10003(m, b+160)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E, F, k, h, G, H, I, J, n, e, K, o, L, N int32
	var O, f, i, P, d, p, Q, R, S, T, U, V, W, X, Y, Z int32
	var c, q, aa, ab, ac, ad, ae, r, s, af, ag, t, ah, ai, aj, ak int64
	var u, v, al, am, an, j, ao, ap, aq, ar, as, at, w, au, av, aw int64
	var ax, ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, y, z, A, aI int64
	var l, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, g, a0, B, C float64
	D = m.G0
	b = D - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	h = k + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
	aV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	Fn9870(m, b+576, b+344, b+328, b+312)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn10157(m, b+560, b+296, 721672, 5486280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if r == 0 {
		goto i
	}
	if r != 7 {
		goto d
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto d
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if I == 0 {
		goto j
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	Fn9166(m, b+528, b+280, 721672, b+264, 5486352, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	aX = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	aY = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	n = 3
	Fn9120(m, b+496, n)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = k + base.I32_trunc_sat_f64_u(aZ)
	K = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ak)
	u = 4694448182795436032
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	if o != 0 {
		goto k
	}
	L = Fn10115(m, 722296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(L)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn9394(m, b+400, b+248, 2476968, b+232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn9876(m, b+400, b+216, b+200, b+184, b+168)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	f = b + 368
	i = b + 152
	P = m.G0
	d = P - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto m
	}
	if p != 33 {
		goto n
	}
	aw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	Fn8721(m, d+32, d+16)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	Fn8779(m, f, d)
	a = m.M
e:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(x+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+368))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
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
j:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(a0))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(S)>>4) & 1)
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+480, 4)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+464, b+120, 376, 5486424)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9306(m, b+400, b+104, b+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto q
	}
	A = z
r:
	l = A
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn9895(m, b+512, b+72, b+56, b+40, 1, b+360)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto s
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn10004(m, l0, b+24, b+8)
	a = m.M
t:
	m.G0 = b + 2640
	return
o:
	if x == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	T = Fn10003(m, b+136)
	a = m.M
	if T == 0 {
		goto g
	}
	goto f
b:
	l = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	aI = Fn9997(m, g)
	a = m.M
	l = aI
	goto h
q:
	A = 9221120237041090560
	goto r
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto t
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, d, h, D, E, F, G, k, e, l, H, I, J int32
	var n, f, o, K, L, N, i, j, p, q, O, P, r, g, s, Q int32
	var R, S int32
	var c, t, u, T, U, V, W, X, Y, Z, aa, ab, ac, ad, v, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, w, ap, aq, ar, as, at int64
	var x, au, av, aw, ax, ay, az, aA, aB, aC, aD, y, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 float64
	A = m.G0
	b = A - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = d + l1
	aN = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aN
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))))
	aO = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn9876(m, b+496, b+320, b+304, b+288, b+272)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if E != 72 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aP))+12))
	if F == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn10157(m, b+464, b+160, 111680, 5901360)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = 2
	Fn9120(m, b+448, k)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = d + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ac)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aR
	aT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aT
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if l != 0 {
		goto f
	}
	H = Fn10115(m, 868088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(H)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn9394(m, b+384, b+144, 2580720, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2592
	return
a:
	return
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	Fn10157(m, b+384, b+256, 111680, 6314856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aX = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aX
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	aY = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = 2
	Fn9120(m, b+432, r)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = d + base.I32_trunc_sat_f64_u(aZ)
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a0
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aY
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if s != 0 {
		goto h
	}
	Q = Fn10115(m, 909304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(Q)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9394(m, b+384, b+240, 5901432, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9870(m, b+384, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
e:
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = 2
	Fn9120(m, b+480, n)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = d + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aV
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aU
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if o != 0 {
		goto j
	}
	K = Fn10115(m, 868120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(K)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9394(m, b+464, b+64, 2580792, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	i = Fn10049(m, N, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	p = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn10109(m, i, q, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(i)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn9301(m, b+464, b+p, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto i
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, e, c, d, H, j, I, J, K, k, L, f, N int32
	var O, P, l, Q, R, S, T, n, U, V, W, X, Y, Z, aa int32
	var o, p, q, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, r, g, s, t, ap, aq, ar, as, at, au, av, aw, ax, ay, u int64
	var h, v, w, az, aA, aB, aC, aD, aE, aF, aG, x, y, z, i, A int64
	var B, aH, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ, aR, D int64
	var aS, aT, aU, aV, aW, aX float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aS
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + H
	aT = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aT
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	Fn10157(m, b+560, b+400, 127168, 5629632)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn9876(m, b+544, b+384, b+368, b+352, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + K
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	aU = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aU
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn10157(m, b+544, b+320, 721928, 5629704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	N = Fn10113(m, f+6361, c)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	s = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9933(m, b+544, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + P
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	aV = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aV
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	Fn10157(m, b+544, b+224, 721928, 5629992)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	R = Fn10113(m, f+6362, c)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	v = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9933(m, b+544, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + T
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	aW = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aW
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn10157(m, b+448, b+128, 721928, 5630280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	V = Fn10113(m, f+6363, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	A = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(V)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9933(m, b+448, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn10157(m, b+448, b+32, 721928, 5630568)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	aX = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aX
	Y = Fn10113(m, f+6364, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Y)
	if base.I32_wrap_i64(C) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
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
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9166(m, b+544, b+16, 244040, b, 5632584, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2640
	return
}
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, c, k, I, J, K, L, N, O, l, e, P, f int32
	var i, Q, n, o, p, R, S, q, g, T, h, j, U, r, s, t int32
	var V, W, X, Y int32
	var d, u, Z, aa, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, w, x, aJ, aK, aL, aM, aN, aO, y int64
	var z, aP, aQ, A, B, aR, aS, aT, aU, aV, aW, C int64
	var aX, D, E, aY, aZ, a0, a1 float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	k = c + l1
	aX = *(*float64)(unsafe.Add(a, uint32(k)+104))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aX
	if u != 6 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn8778(m, b+384, b+272)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(v+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn9870(m, b+432, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
j:
	l = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		f = l
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
m:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + Q
	o = i & 65535
	p = o << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aZ = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aZ
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn9881(m, b+368, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aL == 7 {
		goto o
	}
	g = q
p:
	if g == 0 {
		h = q
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
q:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + U
	s = j & 65535
	t = s << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	a1 = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a1
r:
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn10157(m, b+368, b+48, 127048, 3961608)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn9870(m, b+368, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto s
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
t:
	m.G0 = b + 2544
	return
a:
	return
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	Fn10157(m, b+400, b+352, 96720, 6225144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9876(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10157(m, b+416, b+240, 96720, 3961392)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn9876(m, b+432, b+224, b+208, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
h:
	if v == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	I = Fn10003(m, b+256)
	a = m.M
	if I == 0 {
		goto d
	}
	goto c
k:
	e = base.I32_trunc_sat_f64_u(aY)
	goto l
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn9162(m, b+368, b+112, 444040, 3961464)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(a0)
	goto p
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9162(m, b+368, b+64, 443768, 3961536)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
s:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto t
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, c, k, I, J, K, L, N, O, l, e, P, f int32
	var i, Q, n, o, p, R, S, q, g, T, h, j, U, r, s, t int32
	var V, W, X, Y int32
	var d, u, Z, aa, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, w, x, aJ, aK, aL, aM, aN, aO, y int64
	var z, aP, aQ, A, B, aR, aS, aT, aU, aV, aW, C int64
	var aX, D, E, aY, aZ, a0, a1 float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	k = c + l1
	aX = *(*float64)(unsafe.Add(a, uint32(k)+104))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aX
	if u != 6 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn8778(m, b+384, b+272)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(v+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn9870(m, b+432, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
j:
	l = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		f = l
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
m:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[24])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + Q
	o = i & 65535
	p = o << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aZ = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aZ
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn9881(m, b+368, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aL == 7 {
		goto o
	}
	g = q
p:
	if g == 0 {
		h = q
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
q:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + U
	s = j & 65535
	t = s << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	a1 = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a1
r:
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn10157(m, b+368, b+48, 127048, 3961968)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn9870(m, b+368, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto s
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
t:
	m.G0 = b + 2544
	return
a:
	return
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	Fn10157(m, b+400, b+352, 96720, 6225216)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9876(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10157(m, b+416, b+240, 96720, 3961752)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn9876(m, b+432, b+224, b+208, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
h:
	if v == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	I = Fn10003(m, b+256)
	a = m.M
	if I == 0 {
		goto d
	}
	goto c
k:
	e = base.I32_trunc_sat_f64_u(aY)
	goto l
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn9162(m, b+368, b+112, 444040, 3961824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(a0)
	goto p
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9162(m, b+368, b+64, 443768, 3961896)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
s:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto t
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, h, g, e, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W int32
	var c, i, X, Y, Z, aa, j, ab, ac, f, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, k, am, an, ao, ap, aq, ar, l, n, as, at, au, av int64
	var aw, ax, o, p, ay, az, aA, aB, aC, aD, aE, aF, aG, q, r, s int64
	var d, aH, aI, aJ, aK, aL, aM, aN, t int64
	var aO, aP, u, v, w, x, y, aQ float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+528)) < 131073 {
		goto e
	}
	Fn8678(m, b+528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, C, 2)
	a = m.M
	e = h + g
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aO
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Fn10157(m, b+512, b+368, 128816, 3861816)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if F != 72 {
		goto g
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	G = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aP))))
	v = base.F64_convert_i32_u(G)
h:
	if base.F64_ne(v, float64(1)) != 0 {
		goto d
	}
c:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	Fn10157(m, b+480, b+224, 241168, 3862032)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn10157(m, b+432, b+160, 444040, 3862104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	Fn9881(m, b+432, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+432, b+112, 444960, 3862176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn10157(m, b+432, b+96, 128816, 3862248)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn10113(m, U+3098, g)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(V)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9924(m, b+432, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2576
		return
	}
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	Fn10157(m, b+496, b+336, 443848, 3861888)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if f == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if f != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto b
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	Fn10157(m, b+464, b+320, 445416, 3861960)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn9876(m, b+416, b+304, b+288, b+272, b+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(k+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+416))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
	goto b
k:
	if base.I32_wrap_i64(j) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(u) == 1 {
		goto c
	}
	goto d
g:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	Fn9872(m, b+432, b+352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+432))
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if j != 1 {
		goto k
	}
	v = u
	goto h
j:
	if k == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	L = Fn10003(m, b+240)
	a = m.M
	if L == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, u, c, e, X, f, n, Y, v, w, x, Z, aa int32
	var y, g, ab, h, o, ac, z, A, B, ad, C, ae, af, ag, D, i int32
	var ah, j, p, ai, E, F, G, aj, ak, al, H, am, an, ao, I, ap int32
	var aq, q int32
	var d, ar, as, at, au, J, K, av, aw, ax, ay, az, aA, L, aB, aC int64
	var aD, aE, aF, aG, N, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, P int64
	var aQ, aR, aS, aT, aU, k, aV, aW int64
	var aX, aY, aZ, a0, r, a1, Q, R, a2, a3, a4, s, a5, l, t, S float64
	var T float64
	_ = ap
	U = m.G0
	b = U - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto l
	}
	e = u
m:
	if e == 0 {
		f = u
		goto n
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = X
n:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(n)>>16) != f {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + Y
	w = n & 65535
	x = w << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	aY = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aY
o:
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn9881(m, b+256, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax == 7 {
		goto p
	}
	g = y
q:
	if g == 0 {
		h = y
		goto r
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
r:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ac
	A = o & 65535
	B = A << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	a0 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = a0
s:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	if base.I32_wrap_i64(L) != 195 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if aC != 1 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ge(r, float64(0)) == 0 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+240))
	C = c + base.I32_trunc_sat_f64_u(a1)
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(r, base.F64_convert_i32_s(ae)) == 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(r))+4)))
	R = base.F64_convert_i32_u(af)
t:
	if base.F64_eq(R, float64(60)) != 0 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
u:
	m.G0 = b + 2320
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(aX)
	goto m
e:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn9162(m, b+192, b+160, 264744, 3245568)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(aZ)
	goto q
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	Fn9162(m, b+192, b+112, 45304, 3245640)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto s
g:
	D = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto v
	}
	i = D
w:
	if i == 0 {
		j = D
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
x:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ai
	F = p & 65535
	G = F << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	a3 = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = a3
y:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if aN != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(a4, float64(1))
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if al != 195 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if aQ != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	H = c + base.I32_trunc_sat_f64_u(a5)
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(s, base.F64_convert_i32_s(am)) == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(s))+4)))
	t = base.F64_convert_i32_u(an)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	I = base.F64_ne(t, float64(60))
	if I != 0 {
		goto C
	}
	S = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = S
	if I == 0 {
		goto j
	}
	q = base.F64_eq(t, float64(61))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(q ^ 1)
j:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto u
E:
	if base.I32_wrap_i64(N) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(Q) != 60 {
		goto h
	}
	goto g
b:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn9869(m, b+192, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if N != 1 {
		goto E
	}
	R = Q
	goto t
v:
	i = base.I32_trunc_sat_f64_u(a2)
	goto w
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn9162(m, b+192, b+64, 45304, 3245712)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto y
z:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9558(m, b+208, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto A
F:
	ap = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	aq = base.B2i32(base.I32_trunc_sat_f64_u(l) != 60)
	if base.I32_trunc_sat_f64_u(l) != 60 {
		goto H
	}
	T = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = T
	if aq == 0 {
		goto j
	}
G:
	if base.I32_wrap_i64(k) != 1 {
		q = 0
		goto k
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(l) == 61)
	goto k
c:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9869(m, b+192, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+192))
	k = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if k != 1 {
		goto F
	}
	t = l
	goto B
C:
	S = float64(1)
	goto D
H:
	T = float64(1)
	goto I
}
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, k, d, e, H, f, i, I, l, n, o, J, K int32
	var p, g, L, h, j, N, q, r, s, O, P, Q, R, S, T, U int32
	var V, W, t, X, Y, Z, aa int32
	var c, ab, ac, ad, ae, u, v, w, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay, az, aA, aB int64
	var aC, y, aD, aE, aF, z, A, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, B int64
	var aU, aV, aW, aX, aY, C, D, aZ float64
	E = m.G0
	b = E - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = H
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + I
	n = i & 65535
	o = n << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	aV = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aV
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	Fn10157(m, b+512, b+320, 263016, 3221880)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto l
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto e
	}
l:
	p = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto m
	}
	g = p
n:
	if g == 0 {
		h = p
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = L
o:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + N
	r = j & 65535
	s = r << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	aY = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aY
p:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn10157(m, b+480, b+288, 128016, 3222024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	Fn9889(m, b+384, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(x+-1) {
		goto q
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+384))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
g:
	t = d + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aZ
	y = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn10157(m, b+432, b+144, 376, 3222168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn8763(m, b+368, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	A = 4688571568022880256
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn9218(m, b+416, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9933(m, b+400, b+64, b+48, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
r:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2592
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aU)
	goto i
d:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	Fn9162(m, b+400, b+336, 245536, 3221808)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
s:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(aX)
	goto n
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	Fn9162(m, b+400, b+304, 262328, 3221952)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
b:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T == 0 {
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	Fn9166(m, b+400, b+176, 135176, b+160, 3222096, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
q:
	if x == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	S = Fn10003(m, b+192)
	a = m.M
	if S == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, u, c, d, Y, e, l, Z, v, w, x, aa, ab int32
	var y, f, ac, g, n, ad, z, A, B, ae, af, C, h, ag, i, o int32
	var ah, D, E, F, ai, aj, ak, al, am, G, j, an, k, p, ao, H int32
	var I, J, ap, aq, ar int32
	var K, as, at, au, av, aw, ax, q, r, L, N, ay, az, aA, aB, aC int64
	var aD, O, P, aE, aF, Q, aG, aH, aI, aJ, aK, aL, R, S, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, s, t, T, U, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8 float64
	V = m.G0
	b = V - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto i
	}
	d = u
j:
	if d == 0 {
		e = u
		goto k
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = Y
k:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + Z
	w = l & 65535
	x = w << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	a1 = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
l:
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	L = 4688380252999647232
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	Fn9870(m, b+304, b+240, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto m
	}
	f = y
n:
	if f == 0 {
		g = y
		goto o
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ac
o:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + ad
	A = n & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	a3 = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn9881(m, b+320, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto e
	}
	if Q != 7 {
		goto q
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto e
	}
q:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	C = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto r
	}
	h = C
s:
	if h == 0 {
		i = C
		goto t
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ag
t:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ah
	E = o & 65535
	F = E << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	a6 = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a6
u:
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn10157(m, b+336, b+128, 262944, 3373224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ak == 0 {
		goto v
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn9166(m, b+304, b+112, 268800, b+96, 3373296, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn9907(m, b+304, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto w
	}
	j = G
x:
	if j == 0 {
		k = G
		goto y
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = an
y:
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != k {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + ao
	I = p & 65535
	J = I << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	a8 = *(*float64)(unsafe.Add(a, uint32(H+J+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a8
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	T = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(a0)
	goto j
c:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	Fn9162(m, b+304, b+256, 265360, 3373008)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(a2)
	goto n
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9162(m, b+304, b+192, 244960, 3373080)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto p
v:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = base.I32_trunc_sat_f64_u(a5)
	goto s
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9162(m, b+304, b+144, 245536, 3373152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
w:
	j = base.I32_trunc_sat_f64_u(a7)
	goto x
g:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Fn9162(m, b+304, b+64, 245008, 3373368)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, e, G, H, I, J, K, L, N int32
	var c, h, O, P, i, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var j, k, g, l, n, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak int64
	var p, d, al, q, r, s, t, u, am, an, v, f, w, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, x, y, aG, aH, aI float64
	z = m.G0
	b = z - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if h == c {
		goto b
	}
	if h != 7 {
		goto f
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto b
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Fn10157(m, b+608, b+304, 723368, 5489736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto e
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(aD) != 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4683350537058385920
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Q&4294967167 != 67 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+528))
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if W&4294967167 != 67 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
j:
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
	Fn10143(m, b+592, 5, b+448)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = F + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	aF = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn9878(m, b+576, b+256, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(o+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+576))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto c
	}
l:
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	aH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	aI = *(*float64)(unsafe.Add(a, uint32(e)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aI
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn9924(m, b+544, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn10004(m, l0, b+112, b+96)
	a = m.M
n:
	m.G0 = b + 2672
	return
a:
	return
g:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	Fn9072(m, b+528, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn9072(m, b+528, b+272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
c:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if ag&4294967167 != 67 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
p:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	aG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4694460964618108928
	Fn10143(m, b+528, 3, b+400)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	s = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn9118(m, b+384, b+64, b+48, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn10015(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if o == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	H = Fn10003(m, b+224)
	a = m.M
	if H != 0 {
		goto l
	}
	goto c
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn9072(m, b+528, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto n
}
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, f, c, L, N, O, j, k, d, P, Q, l, R int32
	var S, n, e, o, T, U, V, W, X, Y, Z int32
	var p, q, aa, r, ab, s, t, ac, g, ad, ae, af, u, v, ag, ah int64
	var ai, aj, ak, w, x, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var h, y, z, aw, ax, ay, az, A, B, C, i, aA, aB, aC, aD, D int64
	var E, aE, aF int64
	var aG, F, aH, aI, aJ, aK, G, H, aL, aM, aN, aO, aP, aQ, aR float64
	I = m.G0
	b = I - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	aG = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aG
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	Fn10157(m, b+608, b+368, 487464, 5910576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = F
	r = 37
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	aH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	aI = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = F
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aJ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn9876(m, b+480, b+352, b+336, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto d
	}
	G = float64(0)
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if O == 7 {
		goto f
	}
	H = float64(1)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = H
	j = Fn10106(m, 0, 2)
	a = m.M
	k = 3
	Fn9120(m, b+512, k)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = f + base.I32_trunc_sat_f64_u(aL)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(P)
	Q = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if l != 0 {
		goto h
	}
	R = Fn10115(m, 871048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn9394(m, b+432, b+288, 2583528, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn10112(m, j, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	n = 4
	Fn9120(m, b+496, n)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = f + base.I32_trunc_sat_f64_u(aM)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 122161091
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695729045122318336
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if o != 0 {
		goto j
	}
	T = Fn10115(m, 871088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(T)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn9394(m, b+432, b+240, 2583600, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn9876(m, b+432, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aN
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	aO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aO
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn9876(m, b+592, b+144, b+128, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if A == 0 {
		goto l
	}
	if A != 7 {
		goto c
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto c
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	G = float64(1)
	goto e
f:
	H = G
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto k
c:
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aQ
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	aR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aR
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn9876(m, b+432, b+80, b+64, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9900(m, l0, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = b + 2688
	return
}
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, q, e, f, R, g, k, S, r, s, t, T int32
	var U, V, W, X, Y, Z, aa, u, h, i, ab, j, l, ac, v, w int32
	var x, ad, ae, af, y, z, A, ag, ah, ai, aj, ak int32
	var c, al, am, an, ao, B, C, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, n int64
	var aN, D, E, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, F int64
	var G, a0, a1, a2, a3, H int64
	var a4, a5, a6, a7, a8, d, I, o, J, K, p, L float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q != 0 {
		goto e
	}
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto f
	}
	f = q
g:
	if f == 0 {
		g = q
		goto h
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = R
h:
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(k)>>16) != g {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	r = e + S
	s = k & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	a5 = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a5
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	Fn10157(m, b+352, b+240, 245768, 3094656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aq
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn10157(m, b+304, b+224, 45288, 3094728)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	W = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if W == 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn9166(m, b+336, b+208, 128040, b+192, 3094800, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn10157(m, b+368, b+176, 128032, 3094872)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if Z == 0 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn9166(m, b+304, b+160, 128040, b+144, 3094944, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto l
	}
	i = u
m:
	if i == 0 {
		j = u
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = ab
n:
	if j == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[46])))
	if int32(uint32(l)>>16) != j {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	v = h + ac
	w = l & 65535
	x = w << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	a7 = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a7
o:
	n = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	if base.I32_wrap_i64(n) != 4 {
		goto p
	}
	D = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9070(m, b+304, 6, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	p = a8
q:
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 1 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn10157(m, b+304, b+64, 244576, 3095088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn10157(m, b+320, b+48, 45288, 3095160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9873(m, b+304, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
r:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2432
	return
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(a4)
	goto g
c:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Fn9162(m, b+304, b+256, 245536, 3094584)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = base.I32_trunc_sat_f64_u(a6)
	goto m
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn9162(m, b+304, b+128, 244056, 3095016)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	if n == 1 {
		y = b + 368
		goto s
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn9067(m, b+304, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = b + 304
s:
	d = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
u:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	K = base.F64_convert_i32_u(A & 128)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = K
	p = K
	goto q
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		z = 0
		goto v
	}
	I = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), I)), d)
	if base.F64_lt(o, float64(0)) != 0 {
		goto w
	}
	J = o
x:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
v:
	A = z
	goto u
w:
	J = base.F64_add(o, I)
	goto x
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, O, e, h, c, P, Q, R, i, S, T int32
	var U, j, k, V, W, X, Y, l, Z, aa, n, ab, ac, ad, ae int32
	var d, o, af, ag, p, q, ah, ai, aj, ak, r, al, am, s, t, an int64
	var ao, u, v, ap, aq, w, x, ar, as, y, z, at, au, A, B, C int64
	var av, f, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var D, E, aK, aL int64
	var F, G, aM, aN, g, H, aO float64
	I = m.G0
	b = I - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto e
	}
h:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	Fn10157(m, b+544, b+336, 97528, 2653008)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = h + base.I32_trunc_sat_f64_u(aM)
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	switch P + -12 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 4:
		goto k
	}
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2608
	return
d:
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto m
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if o == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	L = Fn10003(m, b+352)
	a = m.M
	if L != 0 {
		goto h
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(B == 0) == 0 {
		goto n
	}
	g = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	H = float64(0)
	if base.F64_gt(g, H)|base.F64_lt(g, H) != 0 {
		goto p
	}
	n = h + l1
	aO = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aO
	C = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn10157(m, b+512, b+160, 6328, 2653080)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9876(m, b+384, b+144, b+128, b+112, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
r:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	A = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	aa = Fn10130(m, b+288, b+272)
	a = m.M
	if aa == 0 {
		goto a
	}
	goto c
i:
	if e != 195 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = X
t:
	if l != 70 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	y = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	Z = Fn10130(m, b+320, b+304)
	a = m.M
	if Z != 0 {
		goto c
	}
	goto a
j:
	if e != 195 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = T
v:
	k = j & 65535
	if k == 87 {
		goto r
	}
	if k != 70 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	u = 4681495111186513920
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	V = Fn10130(m, b+256, b+240)
	a = m.M
	if V != 0 {
		goto c
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	w = 4681498409721397248
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	W = Fn10130(m, b+224, b+208)
	a = m.M
	if W == 0 {
		goto a
	}
	goto c
k:
	if e != 195 {
		goto w
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Q
x:
	if i != 68 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	s = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	S = Fn10130(m, b+192, b+176)
	a = m.M
	if S == 0 {
		goto a
	}
	goto c
w:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = R
	goto x
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = U
	goto v
s:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = Y
	goto t
n:
	aN = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aN) == 0))
	goto o
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, r, c, e, Y, f, n, Z, s, t, u, aa, v int32
	var g, ab, h, o, ac, w, x, y, ad, ae, af, ag, z, i, ah, j int32
	var p, ai, A, B, C, aj, D, k, ak, l, q, al, E, F, G, am int32
	var an, ao int32
	var d, ap, aq, ar, as, at, au, av, aw, ax, ay, H, I, az, aA, J int64
	var K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, L, N, O, P, Q, R, S, T, aT, aU, aV, aW, aX int64
	var aY, U int64
	var aZ, a0, a1, a2, a3, a4, a5, a6 float64
	V = m.G0
	b = V - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Y
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + Z
	t = n & 65535
	u = t << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	a0 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a0
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	v = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ac
	x = o & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	a2 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a2
o:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn10157(m, b+368, b+240, 245552, 3340896)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	Fn10157(m, b+352, b+224, 45288, 3340968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = 4688762058412392448
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn9933(m, b+336, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
r:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ai
	B = p & 65535
	C = B << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	a4 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a4
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	D = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == 7 {
		goto t
	}
	k = D
u:
	if k == 0 {
		l = D
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ak
v:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + al
	F = q & 65535
	G = F << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	a6 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a6
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn10157(m, b+336, b+96, 245552, 3341184)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	Q = 4688369395322322944
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn9924(m, b+336, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
		m.G0 = b + 2464
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aZ)
	goto i
c:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn9162(m, b+336, b+272, 267784, 3340752)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(a1)
	goto m
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Fn9162(m, b+336, b+256, 245536, 3340824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(a3)
	goto q
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn9162(m, b+336, b+128, 267784, 3341040)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(a5)
	goto u
f:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn9162(m, b+336, b+112, 245536, 3341112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, f, J, K, n, L, o, c, N, p int32
	var O, P, Q, q, R, r, d, S, s, T, U, V, i, j, t, u int32
	var W, X, l, v, Y, w, e, Z, x, aa, ab, ac int32
	var g, ad, ae, h, af, ag, y, ah, ai, aj, ak, z, al, am, an, ao int64
	var ap, aq, ar, as, at, A, au, av, aw, ax, ay, B, az, aA, aB, aC int64
	var aD, C, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var k, aP, aQ, aR, aS, aT, aU, aV, aW float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn10157(m, b+448, b+288, 3152, 5584920)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(h) == 5 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+448))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+432, b+272, 710344, 5584992)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	if base.I32_wrap_i64(y) != 72 {
		goto d
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	J = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aP))+12))
	if J == I {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn10157(m, b+368, b+160, 111680, 5585064)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	n = f + l1
	aR = *(*float64)(unsafe.Add(a, uint32(n)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+400, o)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = f + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(h)
	N = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681375814174900224
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if p != 0 {
		goto f
	}
	O = Fn10115(m, 753072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9394(m, b+368, b+144, 2498064, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9870(m, b+368, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2512
	return
a:
	return
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+416, b+256, 111680, 6303696)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + l1
	aV = *(*float64)(unsafe.Add(a, uint32(v)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+384, w)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = l + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(h)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681375814174900224
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if x != 0 {
		goto h
	}
	aa = Fn10115(m, 908032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9394(m, b+432, b+240, 5585136, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	q = f + l1
	aT = *(*float64)(unsafe.Add(a, uint32(q)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = 4
	Fn9120(m, b+416, r)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = f + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	S = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681375814174900224
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	if s != 0 {
		goto j
	}
	T = Fn10115(m, 753120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9394(m, b+432, b+64, 2498136, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	i = Fn10049(m, V, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, i, u, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9301(m, b+432, b+t, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto i
}
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, f, J, K, n, L, o, c, N, p int32
	var O, P, Q, q, R, r, d, S, s, T, U, V, i, j, t, u int32
	var W, X, l, v, Y, w, e, Z, x, aa, ab, ac int32
	var g, ad, ae, h, af, ag, y, ah, ai, aj, ak, z, al, am, an, ao int64
	var ap, aq, ar, as, at, A, au, av, aw, ax, ay, B, az, aA, aB, aC int64
	var aD, C, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var k, aP, aQ, aR, aS, aT, aU, aV, aW float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn10157(m, b+448, b+288, 3152, 5588304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(h) == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+448))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+432, b+272, 710344, 5588376)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	if base.I32_wrap_i64(y) != 72 {
		goto d
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	J = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aP))+12))
	if J == I {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn10157(m, b+368, b+160, 111680, 5588448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	n = f + l1
	aR = *(*float64)(unsafe.Add(a, uint32(n)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+400, o)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = f + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(h)
	N = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4683253230279327744
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	if p != 0 {
		goto f
	}
	O = Fn10115(m, 753480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9394(m, b+368, b+144, 2498640, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9870(m, b+368, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2512
	return
a:
	return
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+416, b+256, 111680, 6304056)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + l1
	aV = *(*float64)(unsafe.Add(a, uint32(v)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+384, w)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = l + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(h)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683253230279327744
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	if x != 0 {
		goto h
	}
	aa = Fn10115(m, 908224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9394(m, b+432, b+240, 5588520, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	q = f + l1
	aT = *(*float64)(unsafe.Add(a, uint32(q)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = 4
	Fn9120(m, b+416, r)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = f + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	S = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683253230279327744
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if s != 0 {
		goto j
	}
	T = Fn10115(m, 753528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9394(m, b+432, b+64, 2498712, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	i = Fn10049(m, V, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, i, u, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9301(m, b+432, b+t, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto i
}
func Fn4235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, r, c, e, ab, f, n, ac, s, t, u, ad, ae int32
	var v, g, af, h, o, ag, w, x, y, ah, ai, aj, z, i, ak, j int32
	var p, al, A, B, C, am, an, ao, D, k, ap, l, q, aq, E, F int32
	var G, ar, as int32
	var d, at, au, av, aw, H, I, ax, ay, az, aA, aB, aC, J, K, L int64
	var N, aD, aE, O, aF, aG, aH, aI, aJ, aK, P, Q, aL, aM, R, aN int64
	var aO, aP, aQ, aR, aS, S, T, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, U, V, a3, a4, W, X, a5, a6 float64
	Y = m.G0
	b = Y - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto k
	}
	e = r
l:
	if e == 0 {
		f = r
		goto m
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ab
m:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + ac
	t = n & 65535
	u = t << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	a0 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a0
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn9881(m, b+384, b+224, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto o
	}
	g = v
p:
	if g == 0 {
		h = v
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
q:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ag
	x = o & 65535
	y = x << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	a2 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a2
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = 4637933560005656576
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn9870(m, b+288, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(O+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+288))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto f
	}
b:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
t:
	m.G0 = b + 2448
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(aZ)
	goto l
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn9162(m, b+304, b+240, 305776, 3515928)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(a1)
	goto p
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn9162(m, b+304, b+192, 267832, 3516000)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
f:
	z = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto u
	}
	i = z
v:
	if i == 0 {
		j = z
		goto w
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ak
w:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + al
	B = p & 65535
	C = B << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	a4 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a4
x:
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn9881(m, b+256, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(R+-1) {
		goto y
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+256))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto b
	}
h:
	D = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == 7 {
		goto z
	}
	k = D
A:
	if k == 0 {
		l = D
		goto B
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ap
B:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[60])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + aq
	F = q & 65535
	G = F << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	a6 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a6
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
s:
	if O == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aj = Fn10003(m, b+128)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto f
u:
	i = base.I32_trunc_sat_f64_u(a3)
	goto v
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	Fn9162(m, b+304, b+112, 267976, 3516072)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto x
y:
	if R == 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	ao = Fn10003(m, b+64)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto h
z:
	k = base.I32_trunc_sat_f64_u(a5)
	goto A
i:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn9162(m, b+304, b+48, 305712, 3516144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, X, u, d, f, Y, g, n, Z, v, w int32
	var x, aa, ab, ac, y, e, h, ad, i, o, ae, z, A, B, af, ag int32
	var ah, c, C, j, ai, k, p, aj, D, E, F, ak, al, am int32
	var l, an, ao, ap, aq, ar, as, at, au, q, r, av, aw, ax, ay, G int64
	var az, aA, aB, aC, aD, aE, s, t, aF, aG, aH, aI, aJ, aK, H, aL int64
	var aM, aN, aO, aP, aQ, I, J, K, L, aR, aS, aT, aU, aV, aW, N int64
	var aX, aY, O, P, aZ, a0, Q, R, a1, a2 float64
	S = m.G0
	b = S - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4691538737589387264
i:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if W != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4613937818241073152
j:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	X = Fn10129(m, b+272, 461576, 5)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	if X == 0 {
		goto k
	}
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto l
	}
	f = u
m:
	if f == 0 {
		g = u
		goto n
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Y
n:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[61])))
	if int32(uint32(n)>>16) != g {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + Z
	w = n & 65535
	x = w << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	aY = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aY
o:
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn9870(m, b+320, b+240, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(G+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		c = d
		goto b
	}
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2448
	return
a:
	return
b:
	C = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto q
	}
	j = C
r:
	if j == 0 {
		k = C
		goto s
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ai
s:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[62])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + aj
	E = p & 65535
	F = E << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	a2 = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a2
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn10157(m, b+352, b+64, 434816, 4256592)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9876(m, b+336, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
k:
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto t
	}
	h = y
u:
	if h == 0 {
		i = y
		goto v
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = ad
v:
	if i == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[63])))
	if int32(uint32(o)>>16) != i {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	z = e + ae
	A = o & 65535
	B = A << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	a0 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a0
w:
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9876(m, b+304, b+160, b+144, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto x
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		c = e
		goto b
	}
	goto c
l:
	f = base.I32_trunc_sat_f64_u(aX)
	goto m
e:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn9162(m, b+336, b+256, 471112, 4256376)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	if G == 0 {
		c = d
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	ac = Fn10003(m, b+192)
	a = m.M
	if ac == 0 {
		c = d
		goto b
	}
	goto c
t:
	h = base.I32_trunc_sat_f64_u(aZ)
	goto u
h:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn9162(m, b+336, b+176, 471144, 4256448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
x:
	if H == 0 {
		c = e
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	ah = Fn10003(m, b+96)
	a = m.M
	if ah != 0 {
		goto c
	}
	c = e
	goto b
q:
	j = base.I32_trunc_sat_f64_u(a1)
	goto r
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn9162(m, b+336, b+80, 470560, 4256520)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, H, e, I, J, j, k, K, L, N, O, l, g int32
	var P, Q, d, R, S, T int32
	var c, n, U, V, W, X, Y, Z, aa, o, ab, ac, p, ad, ae, af int64
	var ag, h, ah, ai, aj, ak, al, q, r, am, an, ao, ap, aq, ar, as int64
	var at, au, av, i, aw, ax, ay, s, f, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL int64
	var aM, t, u, v, w, x, y, z, A, B, C, D, aN float64
	E = m.G0
	b = E - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+464)) < 131073 {
		goto g
	}
	Fn8678(m, b+464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	e = H + l1
	aM = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aM
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn9933(m, b+432, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(o+-1) {
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto c
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	if 1 < uint64(i+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+432))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto d
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2512
	return
a:
	return
c:
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if p != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	j = base.F64_eq(v, float64(10))
	if j != 0 {
		goto q
	}
	w = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = w
	if j != 0 {
		goto j
	}
e:
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	if 1 < uint64(h+-1) {
		goto s
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto k
	}
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	goto h
l:
	if o == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	J = Fn10003(m, b+256)
	a = m.M
	if J != 0 {
		goto h
	}
	goto c
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10157(m, b+400, b+240, 131160, 3786720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	L = Fn10129(m, b+224, 127616, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(L)
	goto e
p:
	if base.I32_wrap_i64(p) == 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	goto e
q:
	w = float64(1)
	goto r
t:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	k = base.I32_trunc_sat_f64_u(v)
	if k == 10 {
		goto u
	}
	x = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = x
	if k != 10 {
		goto e
	}
	goto j
u:
	x = float64(1)
	goto v
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+384, b+192, 127160, 3786792)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if r != 1 {
		goto w
	}
	d = base.B2i32(q == 1) & base.F64_eq(B, A)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(d)
	goto f
s:
	if h == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	N = Fn10003(m, b+208)
	a = m.M
	if N == 0 {
		goto f
	}
	goto k
w:
	l = base.I32_wrap_i64(q)
	g = base.I32_wrap_i64(r)
	if g&-129 != 67 {
		goto x
	}
	if l&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
		P = Fn10130(m, b+144, b+128)
		a = m.M
		d = P
		goto b
	}
x:
	if g != l {
		d = 0
		goto b
	}
	if g == 4 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
		at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
		Q = Fn10146(m, b+176, b+160)
		a = m.M
		d = base.B2i32(Q == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(A))
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	aN = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aN
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn9933(m, b+416, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
m:
	if i == 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	R = Fn10003(m, b+112)
	a = m.M
	if R != 0 {
		goto i
	}
	goto d
n:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto o
}
func Fn4755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, f, J, K, n, L, o, c, N, p int32
	var O, P, Q, q, R, r, d, S, s, T, U, V, i, j, t, u int32
	var W, X, l, v, Y, w, e, Z, x, aa, ab, ac int32
	var g, ad, ae, h, af, ag, y, ah, ai, aj, ak, z, al, am, an, ao int64
	var ap, aq, ar, as, at, A, au, av, aw, ax, ay, B, az, aA, aB, aC int64
	var aD, C, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var k, aP, aQ, aR, aS, aT, aU, aV, aW float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn10157(m, b+448, b+288, 3152, 5586000)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(h) == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+448))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+432, b+272, 710344, 5586072)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	if base.I32_wrap_i64(y) != 72 {
		goto d
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	J = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aP))+12))
	if J == I {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn10157(m, b+368, b+160, 111680, 5586144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	n = f + l1
	aR = *(*float64)(unsafe.Add(a, uint32(n)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+400, o)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = f + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(h)
	N = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4647925921678884864
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	if p != 0 {
		goto f
	}
	O = Fn10115(m, 753168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9394(m, b+368, b+144, 2498208, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9870(m, b+368, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2512
	return
a:
	return
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+416, b+256, 111680, 6303768)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + l1
	aV = *(*float64)(unsafe.Add(a, uint32(v)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+384, w)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = l + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(h)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4647925921678884864
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	if x != 0 {
		goto h
	}
	aa = Fn10115(m, 908080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9394(m, b+432, b+240, 5586216, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	q = f + l1
	aT = *(*float64)(unsafe.Add(a, uint32(q)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = 4
	Fn9120(m, b+416, r)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = f + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	S = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4647925921678884864
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if s != 0 {
		goto j
	}
	T = Fn10115(m, 753216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9394(m, b+432, b+64, 2498280, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	i = Fn10049(m, V, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, i, u, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9301(m, b+432, b+t, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto i
}
func Fn4772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, d, K, c, L, N, O, e, P, Q, R, f, g int32
	var S, T, U, h, i, V, W, X, Y, Z, j, aa, ab, ac, k, ad int32
	var ae, af, ag int32
	var ah float64
	var l, n, ai, aj, o, p, ak, al, q, r, am, an, s, t, ao, ap int64
	var u, v, aq, ar, w, x, as, at, y, z, au, av, A, B, aw, ax int64
	var C, D, ay, az, E, F, aA, aB, G int64
	H = m.G0
	b = H - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d|128 != 195 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = K + base.I32_trunc_sat_f64_u(ah)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch L + -3 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 6:
		goto i
	}
a:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
b:
	m.G0 = b + 2528
	return
d:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682142173779460096
	goto b
k:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	F = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	ag = Fn10130(m, b+80, b+64)
	a = m.M
	if ag != 0 {
		goto j
	}
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682148770849226752
	goto b
m:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	af = Fn10130(m, b+176, b+160)
	a = m.M
	if af == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682147121581785088
	goto b
n:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	ae = Fn10130(m, b+144, b+128)
	a = m.M
	if ae == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682145472314343424
	goto b
i:
	if d != 195 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ab
p:
	if k != 117 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	ad = Fn10130(m, b+304, b+288)
	a = m.M
	if ad == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682153718651551744
	goto b
f:
	if d != 195 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = Y
r:
	if j != 110 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = 4689017694865850368
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	aa = Fn10130(m, b+272, b+256)
	a = m.M
	if aa == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682155367918993408
	goto b
g:
	if d != 195 {
		goto s
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = T
t:
	i = h & 65535
	switch i + -110 {
	case 0:
		goto n
	case 1:
		goto m
	case 2, 3, 4:
		goto a
	case 5:
		goto u
	default:
	}
	if i != 98 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	r = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	V = Fn10130(m, b+112, b+96)
	a = m.M
	if V == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682143823046901760
	goto b
h:
	if d != 195 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = Q
w:
	g = f & 65535
	if g == 117 {
		goto k
	}
	if g != 98 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	S = Fn10130(m, b+48, b+32)
	a = m.M
	if S == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682140524512018432
	goto b
e:
	if d != 195 {
		goto x
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	e = N
y:
	if e != 97 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	n = 4683856037529255936
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	P = Fn10130(m, b+16, b)
	a = m.M
	if P == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682133927442251776
	goto b
x:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = O
	goto y
v:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = R
	goto w
s:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = U
	goto t
u:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	W = Fn10130(m, b+240, b+224)
	a = m.M
	if W != 0 {
		goto l
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	X = Fn10130(m, b+208, b+192)
	a = m.M
	if X == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682150420116668416
	goto b
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = Z
	goto r
o:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ac
	goto p
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, f, J, K, n, L, o, c, N, p int32
	var O, P, Q, q, R, r, d, S, s, T, U, V, j, k, t, u int32
	var W, X, l, v, Y, w, e, Z, x, aa, ab, ac int32
	var g, ad, ae, h, af, ag, y, ah, ai, aj, ak, z, al, am, an, ao int64
	var ap, aq, ar, as, at, A, au, av, aw, ax, ay, B, az, aA, aB, aC int64
	var aD, C, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var i, aP, aQ, aR, aS, aT, aU, aV, aW float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn10157(m, b+448, b+288, 3152, 5586792)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(h) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto b
	}
d:
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+432, b+272, 710344, 5586864)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	if base.I32_wrap_i64(y) != 72 {
		goto e
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	J = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aP))+12))
	if J == I {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn10157(m, b+368, b+160, 111680, 5586936)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	n = f + l1
	aR = *(*float64)(unsafe.Add(a, uint32(n)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+400, o)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = f + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(h)
	N = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4648066659167240192
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if p != 0 {
		goto g
	}
	O = Fn10115(m, 753288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9394(m, b+368, b+144, 2498352, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9870(m, b+368, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2512
	return
a:
	return
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+416, b+256, 111680, 6303840)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + l1
	aV = *(*float64)(unsafe.Add(a, uint32(v)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+384, w)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = l + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(h)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4648066659167240192
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if x != 0 {
		goto i
	}
	aa = Fn10115(m, 908128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9394(m, b+432, b+240, 5587008, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	q = f + l1
	aT = *(*float64)(unsafe.Add(a, uint32(q)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = 4
	Fn9120(m, b+416, r)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = f + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	S = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4648066659167240192
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	if s != 0 {
		goto k
	}
	T = Fn10115(m, 753336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9394(m, b+432, b+64, 2498424, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	j = Fn10049(m, V, 72)
	a = m.M
	k = f + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, j, u, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(j)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9301(m, b+432, b+t, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto h
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto l
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto j
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, f, g, C, D, h, e int32
	var E, i, F, G, H, I, J, j, d, k, l, K, L, N, O int32
	var c, P, Q, R, S, T, U, V, W, n, o, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, p, ah, q, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, r, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, s int64
	var aL, aM, aN, aO, aP, aQ float64
	t = m.G0
	b = t - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	Fn10157(m, b+592, b+352, 183536, 5037864)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	Fn10157(m, b+576, b+336, 111736, 5037936)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	Fn9900(m, b+608, b+320, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if n == 0 {
		goto d
	}
	if n != 7 {
		goto c
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	A = Fn10129(m, b+272, 666976, 5)
	a = m.M
	if A == 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	Fn10157(m, b+528, b+256, 593312, 5038080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	aM = *(*float64)(unsafe.Add(a, uint32(g)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn10157(m, b+496, b+240, 465008, 5038152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))))
	h = 3
	Fn9120(m, b+480, h)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = f + base.I32_trunc_sat_f64_u(aO)
	E = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693980271878340608
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aN
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	if i != 0 {
		goto g
	}
	F = Fn10115(m, 668712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn9394(m, b+384, b+224, 2426064, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn9870(m, b+464, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn10157(m, b+448, b+144, 593496, 5038224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn10157(m, b+384, b+128, 128032, 5038296)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	j = 3
	Fn9120(m, b+432, j)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = f + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(av)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693980959073107968
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	if l != 0 {
		goto i
	}
	K = Fn10115(m, 668752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn9394(m, b+384, b+112, 2426136, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	Fn9870(m, b+416, b+80, b+64, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9870(m, b+384, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2672
	return
a:
	return
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn10157(m, b+544, b+288, 139696, 5038008)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	goto e
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto j
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, c, j, L, N, O, P, Q, R, S, k, d, T int32
	var e, h, U, l, n, o, V, W, X, Y, p, f, Z, g, i, aa int32
	var q, r, s, ab, ac, ad, ae int32
	var af, t, u, ag, ah, ai, aj float64
	var v, ak, al, am, w, x, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, y, z, az, aA, A, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, B, C, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, D, E, aZ, a0, F, G, a1, a2, a3, a4, H int64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + l1
	af = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = af
	v = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn10157(m, b+464, b+352, 376, 3215112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	Fn8763(m, b+432, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = 4688568681804857344
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn9218(m, b+448, b+320, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	Fn9876(m, b+400, b+272, b+256, b+240, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	z = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	Fn9906(m, b+384, b+208, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(A+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+384))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2560
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn10157(m, b+496, b+160, 111736, 3215184)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	k = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto j
	}
	d = k
k:
	if d == 0 {
		e = k
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = T
l:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[74])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + U
	n = h & 65535
	o = n << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	ah = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ah
m:
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn9881(m, b+400, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	X = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if X == 0 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn9166(m, b+400, b+96, 127912, b+80, 3215328, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	p = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV == 7 {
		goto n
	}
	f = p
o:
	if f == 0 {
		g = p
		goto p
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Z
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[75])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + aa
	r = i & 65535
	s = r << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aj = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aj
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn10157(m, b+400, b+48, 111736, 3215472)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	if A == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	R = Fn10003(m, b+176)
	a = m.M
	if R == 0 {
		goto b
	}
	goto d
j:
	d = base.I32_trunc_sat_f64_u(ag)
	goto k
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn9162(m, b+400, b+144, 277704, 3215256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	f = base.I32_trunc_sat_f64_u(ai)
	goto o
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	Fn9162(m, b+400, b+64, 245744, 3215400)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, g, c, E, j, F, k, h, G, l, H, I, J int32
	var n, K, L, o, d, N, O, p, P, Q, R, S, T, U, V, W int32
	var q, f, X, r, Y, Z int32
	var e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, s, ak, al, am, an int64
	var ao, t, i, ap, aq, ar, as, at, au, u, av, aw, ax, ay, az, aA int64
	var aB, v, aC, w, x, aD, aE, y, aF, aG, aH int64
	var z, aI, aJ, aK, aL, A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = z
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	j = g + E
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1616)))
	aJ = *(*float64)(unsafe.Add(a, uint32(j)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	Fn9120(m, b+480, 2)
	a = m.M
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	aK = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn9876(m, b+464, b+272, b+256, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	k = 2
	Fn9120(m, b+464, k)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = g + base.I32_trunc_sat_f64_u(A)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	if l != 0 {
		goto c
	}
	H = Fn10115(m, 612736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(H)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn9394(m, b+352, b+208, 2369112, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = g + J
	an = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	aM = *(*float64)(unsafe.Add(a, uint32(n)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aM
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	Fn9120(m, b+432, 2)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aN
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9876(m, b+352, b+176, b+160, b+144, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+352))
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aP = *(*float64)(unsafe.Add(a, uint32(c)+56))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	o = 5
	Fn9120(m, b+400, o)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = g + base.I32_trunc_sat_f64_u(aQ)
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(N)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aP
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	if p != 0 {
		goto e
	}
	P = Fn10115(m, 612768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(P)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9394(m, b+352, b+112, 2369184, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn6915(m, b+352, R, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aR
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn10157(m, b+512, b+48, 111736, 4607664)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Fn3499(m, b+496, U, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	aT = *(*float64)(unsafe.Add(a, uint32(c)+56))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	q = 5
	Fn9120(m, l0, q)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = g + base.I32_trunc_sat_f64_u(aU)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aS
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aD)
	aV = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = aV
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aT
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	if r != 0 {
		goto g
	}
	Y = Fn10115(m, 612824)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Y)
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+352, b+16, 2369256, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	m.G0 = b + 2592
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto h
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, n, R, S, T, f, U, V, W, o, p, j int32
	var X, q, g, Y, Z, r, h, s, t, k, aa, ab, e, u, v, ac int32
	var ad, ae, w, x, y, z, A, af, B, C, ag, ah, ai, aj, ak, al int32
	var am int32
	var i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, D, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, E, aZ, a0, F, a1, G, a2, H int64
	var I, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, c, bg, d, bh, bi, J, l, K, L float64
	N = m.G0
	b = N - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(bd))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(R)
	f = n
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if as != 1 {
		goto d
	}
	if ar != 1 {
		goto d
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_le(bf, be) != 0 {
		goto e
	}
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9878(m, l0, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
i:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn9872(m, b+400, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	f = T
	goto j
m:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	c = *(*float64)(unsafe.Add(a, uint32(b)+416))
	W = *(*int32)(unsafe.Add(a, uint32(b)+424))
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+p))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(p)
	D = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if W != 1 {
		goto n
	}
	j = base.I32_wrap_i64(D)
	if j == 72 {
		goto o
	}
	if j == 81 {
		goto p
	}
	if j != 0 {
		goto q
	}
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	U = Fn10149(m, b+304, b+288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < U {
		goto l
	}
	goto e
b:
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if E == 1 {
		G = E
		goto r
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn9067(m, b+368, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	G = F & 4294967295
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	L = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_wrap_i64(G) != 4 {
		goto s
	}
	H = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9085(m, b+352, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn9070(m, b+368, 0, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
t:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = L
	goto k
n:
	if D == 0 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn9292(m, b+368, b+272, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn9292(m, b+368, b+128, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9062(m, b+368, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_u(c)
u:
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = f + base.I32_trunc_sat_f64_u(bh)
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != -1 {
		A = t
		goto v
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	k = b + 208
	aa = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(k)))
	v = u + base.I32_trunc_sat_f64_u(bi)
	ac = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ac-ad+u)))
	if ae&2147483647 == 2147483646 {
		z = aa
		goto w
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aM
	w = Fn9061(m, e)
	a = m.M
	x = 0
	if x < w {
		goto x
	}
	y = x
y:
	z = y
w:
	m.G0 = e + 16
	A = z
v:
	if uint32(A) <= uint32(h) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
A:
	*(*uint8)(unsafe.Add(a, uint32(f+af+h)+4)) = uint8(C)
	goto b
o:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn10112(m, base.I32_trunc_sat_f64_u(bg), g, b+144)
	a = m.M
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto C
	}
	q = 0
D:
	g = q
	goto B
C:
	q = -1
	goto D
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn9292(m, b+368, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto E
	}
	r = 0
F:
	h = r
	goto u
E:
	r = -1
	goto F
x:
	y = w
	goto y
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto G
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto H
	}
	K = l
I:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
G:
	C = B
	goto A
H:
	K = base.F64_add(l, J)
	goto I
s:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(L, float64(1))
	goto t
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, f, c, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, g, h, k, R, S, T, U int32
	var d, l, n, V, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, af int64
	var ag, q, r, s, ah, i, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, u int64
	var e, v, w, aG, aH, aI, aJ, x int64
	var j, aK, aL, aM, y, z, aN, aO, aP, aQ, aR float64
	A = m.G0
	a = A - 2736
	m.G0 = a
	if 33030144 <= uint32(a+656) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(B-(a+656)) < 131073 {
		goto c
	}
	Fn8678(m, a+656)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = j
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	c = f + l1
	aK = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aK
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = l
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	aL = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	V = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	Y = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	Fn9876(m, a+576, a+432, a+416, a+400, a+384)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aa
	Fn9952(m, a+640, a+368)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+648))
	if F != 72 {
		goto e
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+640))
	G = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(aM))))
	z = base.F64_convert_i32_u(G)
f:
	if base.F64_gt(z, float64(0)) != 0 {
		goto d
	}
b:
	aQ = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aQ
	u = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = w
	aR = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn9933(m, a+2720, a+64, a+48, a+32, a+16, a)
	b = m.M
	U = m.ExcPending
	if U == 0 {
		x = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(b, uint32(l0))) = x
		m.G0 = a + 2736
		return
	}
a:
	return
d:
	aN = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = aN
	q = 37
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = j
	r = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	aO = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = r
	ah = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ah
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	ak = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ak
	Fn9876(m, a+560, a+304, a+288, a+272, a+256)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if L != 72 {
		goto g
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+560))
	N = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(aP))+12))
	if N == 0 {
		goto h
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = am
	Fn10157(m, a+544, a+176, 111680, 5848728)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	Fn9870(m, a+2720, a+160, a+144, a+128)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ag
	I = Fn10149(m, a+336, a+320)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 1 {
		goto b
	}
	goto d
e:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ac
	Fn9872(m, a+2720, a+352)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	o = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = 0
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = p
	if o != p {
		goto i
	}
	z = y
	goto f
g:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = az
	Fn10157(m, a+528, a+240, 111680, 6312552)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	Fn9870(m, a+2720, a+224, a+208, a+192)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	g = Fn10049(m, Q, 72)
	b = m.M
	h = f + g
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = g + 16
	k = 0
	*(*int32)(unsafe.Add(b, uint32(h))) = k
	at = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = au
	Fn10109(m, g, k, a+112)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(g)
	t = 72
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	av = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ax
	Fn9301(m, a+2720, a+96, a+80)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, n, R, S, T, f, U, V, W, o, p, j int32
	var X, q, g, Y, Z, r, h, s, t, k, aa, ab, e, u, v, ac int32
	var ad, ae, w, x, y, z, A, af, B, C, ag, ah, ai, aj, ak, al int32
	var am int32
	var i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, D, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, E, aZ, a0, F, a1, G, a2, H int64
	var I, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, c, bg, d, bh, bi, J, l, K, L float64
	N = m.G0
	b = N - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(bd))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(R)
	f = n
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if as != 1 {
		goto d
	}
	if ar != 1 {
		goto d
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_le(bf, be) != 0 {
		goto e
	}
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9878(m, l0, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
i:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn9872(m, b+400, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	f = T
	goto j
m:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	c = *(*float64)(unsafe.Add(a, uint32(b)+416))
	W = *(*int32)(unsafe.Add(a, uint32(b)+424))
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+p))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(p)
	D = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if W != 1 {
		goto n
	}
	j = base.I32_wrap_i64(D)
	if j == 72 {
		goto o
	}
	if j == 81 {
		goto p
	}
	if j != 0 {
		goto q
	}
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	U = Fn10149(m, b+304, b+288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < U {
		goto l
	}
	goto e
b:
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if E == 1 {
		G = E
		goto r
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn9067(m, b+368, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	G = F & 4294967295
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	L = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_wrap_i64(G) != 4 {
		goto s
	}
	H = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9085(m, b+352, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn9070(m, b+368, 0, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
t:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = L
	goto k
n:
	if D == 0 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn9292(m, b+368, b+272, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn9292(m, b+368, b+128, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9062(m, b+368, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_u(c)
u:
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = f + base.I32_trunc_sat_f64_u(bh)
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != -1 {
		A = t
		goto v
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	k = b + 208
	aa = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(k)))
	v = u + base.I32_trunc_sat_f64_u(bi)
	ac = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ac-ad+u)))
	if ae&2147483647 == 2147483646 {
		z = aa
		goto w
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aM
	w = Fn9061(m, e)
	a = m.M
	x = 0
	if x < w {
		goto x
	}
	y = x
y:
	z = y
w:
	m.G0 = e + 16
	A = z
v:
	if uint32(A) <= uint32(h) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
A:
	*(*uint8)(unsafe.Add(a, uint32(f+af+h)+4)) = uint8(C)
	goto b
o:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn10112(m, base.I32_trunc_sat_f64_u(bg), g, b+144)
	a = m.M
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto C
	}
	q = 0
D:
	g = q
	goto B
C:
	q = -1
	goto D
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn9292(m, b+368, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto E
	}
	r = 0
F:
	h = r
	goto u
E:
	r = -1
	goto F
x:
	y = w
	goto y
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto G
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto H
	}
	K = l
I:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
G:
	C = B
	goto A
H:
	K = base.F64_add(l, J)
	goto I
s:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(L, float64(1))
	goto t
}
func Fn7854(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, g, u, h, i, v, w, x, y, z, A, B, C int32
	var j, D, E, F, G, H, I, J, K, L, N int32
	var c, O, P, k, Q, R, S, T, U, V, W, X, l, n, Y, Z int64
	var aa, ab, d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, e int64
	var ao, ap, aq, ar, as, at, au, av, o, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, p, q float64
	r = m.G0
	a = r - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+560)) < 131073 {
		goto d
	}
	Fn8678(m, a+560)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	g = Fn10114(m, 0, 1)
	b = m.M
	O = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = P
	Fn10157(m, a+544, a+368, 589752, 4527816)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+544))
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	i = g + h
	k = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(k)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = aS
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto g
	}
	Fn10056(m, g)
	b = m.M
g:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = R
	Fn9551(m, a+448, a+352)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = T
	w = 0
	x = *(*int32)(unsafe.Add(b, _consts[7]))
	y = Fn10113(m, x+5135, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(y)
	aT = *(*float64)(unsafe.Add(b, uint32(a)+544))
	z = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(aT))+12))
	if z == w {
		goto h
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = X
	Fn10157(m, a+496, a+336, 129848, 4527888)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	Y = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ab
	Fn9870(m, a+512, a+320, a+304, a+288)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(a)+520))
	if j == 81 {
		goto j
	}
	if j != 72 {
		goto k
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+512))
	D = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(aU))+12))
	if D == 0 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ah
	Fn10157(m, a+480, a+112, 435952, 4527960)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = al
	Fn9881(m, a+448, a+96, a+80)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = an
m:
	as = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(l0))) = at
e:
	m.G0 = a + 2608
	return
a:
	return
h:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	ac = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	Fn8724(m, a+512, a+272, a+256, a+240)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
f:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aR
	goto e
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	aM = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	Fn9055(m, a+448, a+144, a+128)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aP
	goto f
k:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	Fn10157(m, a+464, a+32, 435952, 6258264)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aL
	Fn9881(m, l0, a+16, a)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = av
	Fn8778(m, a+400, a+224)
	b = m.M
	o = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(o+-1) {
		goto n
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+400))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
	goto b
l:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	ao = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn8739(m, a+448, a+64, a+48)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ar
	goto m
c:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = az
	Fn10157(m, a+480, a+192, 435952, 4528032)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aD
	Fn9881(m, a+448, a+176, a+160)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aF
	goto f
n:
	if o == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ax
	H = Fn10003(m, a+208)
	b = m.M
	if H == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, d, e, I, f, l, J, p, q, r, K, L int32
	var N, O, P, s, t, g, Q, h, n, R, u, v, w, S, T, U int32
	var V, W, X, i, j, x, y, Y, Z, aa, ab, ac int32
	var c, ad, ae, af, ag, ah, ai, z, A, aj, ak, al, am, an, ao, ap int64
	var aq, k, ar, as, at, au, av, aw, ax, B, C, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, D, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, E int64
	var aZ, a0, a1, a2, a3 float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
i:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[83])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + J
	q = l & 65535
	r = q << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	a0 = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a0
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn9881(m, b+448, b+320, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if N == 0 {
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn9166(m, b+432, b+288, 147544, b+272, 3473520, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn10157(m, b+480, b+256, 146936, 3473592)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	if k == 0 {
		goto e
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = base.I32_trunc_sat_f64_u(a1)
	if k != 7 {
		goto l
	}
	if s == 0 {
		goto e
	}
l:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	t = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto m
	}
	g = t
n:
	if g == 0 {
		h = t
		goto o
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = Q
o:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[84])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + R
	v = n & 65535
	w = v << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a3
p:
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9876(m, b+416, b+224, b+208, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) != 72 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	if U == 0 {
		goto r
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn10157(m, b+400, b+96, 111680, 3473736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn9870(m, b+368, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2544
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aZ)
	goto h
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	Fn9162(m, b+368, b+336, 269720, 3473448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(a2)
	goto n
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn9162(m, b+368, b+240, 280672, 3473664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn10157(m, b+384, b+160, 111680, 6206712)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
r:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	i = Fn10049(m, X, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	Fn10109(m, i, y, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(i)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn9301(m, b+368, b+x, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, s, t, N, O, P, g, j, k, l, u, v, Q int32
	var R, S, h, n, T, w, x, y, U, z, e, V, W, X, A, Y int32
	var Z, aa, ab, ac, ad int32
	var d, B, ae, af, ag, C, ah, D, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, f, at, o, E, au, av, p, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var F, aS, aT int64
	var aU, aV, aW, aX, c, aY, aZ, G, a0, q, r, H, I, i float64
	J = m.G0
	b = J - 2416
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+352)) < 131073 {
		goto f
	}
	Fn8678(m, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if B != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(aU)
	N = *(*int32)(unsafe.Add(a, uint32(s+t)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(N)
	g = s
	j = t
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	k = g + j
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto n
	}
	l = 0
o:
	u = g + l
	aX = *(*float64)(unsafe.Add(a, uint32(b)+336))
	v = base.I32_wrap_i64(B)
	c = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = D
	if C != D {
		goto q
	}
	if base.F64_lt(c, aX) != 0 {
		goto g
	}
r:
	i = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2416
	return
a:
	return
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn9872(m, b+320, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = P
	j = base.I32_trunc_sat_f64_u(aV)
	goto m
n:
	l = base.I32_trunc_sat_f64_u(aW)
	goto o
g:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	if l != 0 {
		goto s
	}
	h = 0
t:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+3356592+h<<2&28)))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = g + T
	x = n & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ao
	aY = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aY
u:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = c
	if v != 72 {
		goto v
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(V) <= uint32(e) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(W) <= uint32(e) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+X+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	p = 1
	q = base.F64_reinterpret_i64(f)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = q
d:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9870(m, b+240, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(F+-1) {
		goto y
	}
	r = float64(0)
	H = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_gt(H, r)|base.F64_lt(H, r) == 1 {
		goto e
	}
	i = r
	goto c
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Q = Fn10149(m, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto r
	}
	goto g
s:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	h = S
	goto t
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn9162(m, b+2400, b+176, 292280, 3356592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
v:
	if v&-129 != 67 {
		goto z
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn9060(m, b+2400, b+128, b+112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	goto d
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto A
	}
	z = 0
B:
	e = z
	goto w
A:
	z = -1
	goto B
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn9878(m, b+272, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(j)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn9424(m, b+2400, b+64, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	p = av
	q = a0
	goto k
x:
	if f&4398046511104 == 0 {
		goto C
	}
	A = b + 2400
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	at = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	o = at
	G = aZ
D:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = G
		goto k
	}
	goto b
C:
	o = int64(uint64(f)>>43) & 255
	G = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto D
z:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn9878(m, b+2400, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	goto d
e:
	c = base.F64_add(c, float64(1))
	goto p
y:
	I = float64(0)
	if F == 0 {
		i = I
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	ad = Fn10003(m, b)
	a = m.M
	if ad == 0 {
		i = I
		goto c
	}
	goto e
	goto e
}
func Fn8877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, r, ai, aj, j, ak, E, k, F, G, H, al, e, h, am int32
	var an, ao, s, ap, I, t, l, aq, ar, J, as, at, au, av, K, L int32
	var u, n, aw, ax, ay, N, az, f, i, aA, aB, aC, v, aD, O, w int32
	var o, aE, aF, P, aG, aH, aI, aJ, p, Q, R, x, y, S, aK, T int32
	var aL, aM, q, z, U, aN, V, W, aO, aP, aQ int32
	var aR, X, aS, A, c, Y, B, Z, aa, aT, aU, g, C, ab, ac, d float64
	var ad, ae, D float64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, af, a4, a5, a6, a7, ag, a8 int64
	var a9, ba, bb int64
	_, _, _, _, _, _ = an, as, av, aB, aG, aJ
	ah = m.G0
	b = ah - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto l
	}
	if r == 67 {
		goto m
	}
	if r != 0 {
		goto f
	}
	Fn10017(m, 42, 5880)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = base.I32_trunc_sat_f64_u(A)
	U = *(*int32)(unsafe.Add(a, uint32(q+z)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN != 1 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	if base.F64_lt(c, base.F64_convert_i32_s(U)) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
o:
	aa = base.F64_convert_i32_s(W)
	ae = base.F64_add(base.F64_add(aa, aa), base.F64_convert_i32_u(z))
p:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(ae))+4)))
	D = base.F64_convert_i32_u(aQ)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 48
	return
q:
	Fn10017(m, 42, 5880)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aL
	A = aS
	goto b
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV&4294967167 != 67 {
		goto r
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak != 195 {
		q = j
		A = X
		goto b
	}
	E = j + base.I32_trunc_sat_f64_u(X)
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	F = k << 1
	G = F + 6
	if uint32(G) < 8193 {
		goto t
	}
	H = 67
	al = m.G0
	e = al - 32
	m.G0 = e
	h = G
h:
	am = *(*int32)(unsafe.Add(a, _consts[85]))
	if am != 0 {
		goto u
	}
	Fn10023(m)
	a = m.M
	goto h
l:
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto q
	}
	goto f
a:
	return
r:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	Fn9072(m, b+32, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
d:
	Q = j + p
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	if k == 0 {
		goto v
	}
	R = 4
	x = Q + R
	y = E + R
	S = k
w:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aK)
	T = S + -1
	if T != 0 {
		x = x + 2
		y = y + 1
		S = T
		goto w
	}
v:
	q = j
	A = base.F64_convert_i32_u(p)
	goto b
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+13)>>3))+uint32(_consts[86]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[87]))))
	u = K * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	if uint32(aw) <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88]))) = n + L
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	ay = 67
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(n)>>4)))) = uint8(ay)
	p = n
	goto d
y:
	p = J
	goto d
z:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = at
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	au = *(*int32)(unsafe.Add(a, _consts[93]))
	av = Fn9991(m, au, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = e + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = l + I
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(l)>>4)))) = uint8(H)
	J = l
	goto i
u:
	an = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[94]))
	a3 = *(*int64)(unsafe.Add(a, _consts[95]))
	af = a2 + a3
	a4 = Fn10050(m)
	a = m.M
	if af < a4 {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, af)
	a = m.M
B:
	if !(uint32(h) < 8193) {
		ao = Fn10052(m, h, H)
		a = m.M
		J = ao
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[86]))))
	ap = Fn10048(m, s)
	a = m.M
	if ap == 0 {
		goto z
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[87]))))
	t = s * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	if uint32(aq) <= uint32(l) {
		h = I
		goto h
	}
	goto A
x:
	N = 67
	az = m.G0
	f = az - 32
	m.G0 = f
	i = L
j:
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if aA != 0 {
		goto C
	}
	Fn10023(m)
	a = m.M
	goto j
D:
	p = P
	goto d
E:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(a9) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	aJ = Fn9991(m, aI, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = f + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88]))) = o + O
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(o)>>4)))) = uint8(N)
	P = o
	goto k
C:
	aB = 0
	a6 = *(*int64)(unsafe.Add(a, _consts[94]))
	a7 = *(*int64)(unsafe.Add(a, _consts[95]))
	ag = a6 + a7
	a8 = Fn10050(m)
	a = m.M
	if ag < a8 {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, ag)
	a = m.M
G:
	if !(uint32(i) < 8193) {
		aC = Fn10052(m, i, N)
		a = m.M
		P = aC
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	aD = Fn10048(m, v)
	a = m.M
	if aD == 0 {
		goto E
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[87]))))
	w = v * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	if uint32(aE) <= uint32(o) {
		i = O
		goto j
	}
	goto F
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto H
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = aT
I:
	C = float64(0)
	if base.F64_gt(g, C)|base.F64_lt(g, C) != 1 {
		d = C
		goto e
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	d = g
e:
	ad = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d, float64(0)) != 0 {
		D = ad
		goto g
	}
	if base.F64_ge(d, base.F64_convert_i32_s(U)) != 0 {
		D = ad
		goto g
	}
	ae = base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(z))
	goto p
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		V = 0
		goto K
	}
	Y = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto L
	}
	Z = B
M:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
K:
	W = V
	goto o
L:
	Z = base.F64_add(B, Y)
	goto M
H:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn9062(m, b+32, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = aU
	goto I
J:
	ab = float64(0)
	ac = base.F64_trunc(g)
	if base.F64_eq(ac, ab) != 0 {
		d = ab
		goto e
	}
	d = ac
	goto e
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, j, R, aO, aP, aQ, aR, aS, S, T, aT, aU, U, aV, aW, k int64
	var V, aX, aY, W, aZ, a0, a1, X, a2, a3, a4, a5, a6, Y, Z, a7 int64
	var a8, aa, h, ab, ac, a9, ba, bb, bc int64
	var bd, b, A, be, ad, B, bf, bg, l, s, d, C, ae, bh, bi, bj int32
	var bk, bl, bm, af, bn, D, ag, E, t, u, bo, ah, bp, ai, bq, br int32
	var aj, bs, ak, al, bt, am, an, bu, bv, bw, ao, e, n, F, G, i int32
	var ap, aq, ar, as, v, at, bx, by, au, av, o, H, bz, aw, bA, ax int32
	var I, J, w, ay, az, aA, x, K, y, bB, aB, p, aC, aD, bC, aE int32
	var aF, bD, aG, L, bE, bF, aH, N, aI, aJ, q, aK, bG, bH, O, P int32
	var Q, bI, aL, bJ, f, bK, bL, c, bM, aM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV int32
	var r, bW, g, aN, bX float64
	_ = bi
	z = 0
	bd = m.G0
	b = bd - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = Fn9404(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(A)
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	ad = b + 416
	B = b + 240
	bf = 0
	bg = m.G0
	l = bg - 16
	m.G0 = l
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*float64)(unsafe.Add(a, uint32(B)))
	d = base.I32_trunc_sat_f64_u(bW)
	C = s + d
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C)+6)))
	if ae == bf {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bh&16 == 0 {
		goto h
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bj + 1
h:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[97]))
	bm = *(*int32)(unsafe.Add(a, uint32(s+bl+ae*24)+8))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aP = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aQ
	bn = Fn9161(m, l)
	a = m.M
	if af == bk {
		goto i
	}
	D = bm
	ag = af
	E = bn
j:
	t = s + E
	u = s + D
	bo = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	ah = 12
	bp = *(*int32)(unsafe.Add(a, uint32(u+ah)))
	*(*int32)(unsafe.Add(a, uint32(t+4))) = bp
	ai = 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	*(*uint8)(unsafe.Add(a, uint32(t+ai))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u+17))))
	*(*uint8)(unsafe.Add(a, uint32(t+18))) = uint8(br)
	aj = ag + -1
	if aj != 0 {
		D = D + ah
		ag = aj
		E = E + 20
		goto j
	}
i:
	if d == 0 {
		goto c
	}
	bs = 0
	ak = *(*int32)(unsafe.Add(a, _consts[85]))
	if ak == bs {
		goto c
	}
	al = int32(uint32(d) >> 4)
	if uint32(d) < uint32(ak) {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[98]))
	am = int32(uint32(d) >> 5)
	an = bt + am&134217472 + am&224
	aR = *(*int64)(unsafe.Add(a, uint32(an)))
	aS = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(al))%64))&(aS^-1) == 0 {
		goto l
	}
k:
	bu = *(*int32)(unsafe.Add(a, _consts[99]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(d)>>9)))) = uint8(bv)
l:
	bw = *(*int32)(unsafe.Add(a, _consts[90]))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bw+al))))
	if ao == 7 {
		goto c
	}
	if ao == 246 {
		goto c
	}
	Fn10053(m, d, 7)
	a = m.M
c:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(ad))) = S
	m.G0 = l + 16
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = e + A
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = F * 20
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = G + i
	if base.I32_wrap_i64(j) != 5 {
		goto m
	}
	if G < 1 {
		goto b
	}
	aq = base.I32_trunc_sat_f64_u(r)
	ar = 2147483647
	if uint32(aq) < uint32(ar) {
		goto n
	}
	as = ar
o:
	v = i
p:
	at = e + v
	bx = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bx != as {
		goto q
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at+18))))
	if by&255 == 5 {
		f = v
		goto d
	}
q:
	au = v + 20
	if au < ap {
		v = au
		goto p
	}
b:
	bN = Fn9404(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(bN)
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	Fn8774(m, b+416, b+160, b+144)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(bX, float64(0)) != 0 {
		goto r
	}
	bQ = Fn9404(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bQ)
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn9290(m, b+352, b+128, b+112)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
s:
	m.G0 = b + 432
	return
r:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = 4672788078606155776
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9233(m, b+352, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	ac = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9123(m, b+304, b+64, b+48, b+32, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Fn10015(m, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if f == 0 {
		goto b
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+16)))
	if bK&1 != 0 {
		goto b
	}
	bL = m.G0
	c = bL - 48
	m.G0 = c
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = bM + f
	aN = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if k != 58 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	Fn10127(m, c+32, c)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
u:
	m.G0 = c + 48
	goto s
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&8 != 0 {
		goto v
	}
	if G < 1 {
		goto b
	}
	o = i
w:
	H = e + o
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz != l2 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if aw == base.I32_trunc_sat_f64_u(r) {
		f = o
		goto d
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(H+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	bA = Fn10130(m, b+192, b+176)
	a = m.M
	if bA != 0 {
		f = o
		goto d
	}
x:
	ax = o + 20
	if ax < ap {
		o = ax
		goto w
	}
	goto b
n:
	as = aq
	goto o
v:
	if av&32 == 0 {
		goto y
	}
	I = e + i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+19)))
	w = J & 31
	ay = int32(1) << (uint(J) % 32)
	if ay < 16 {
		x = 0
		goto e
	}
	if 15 < uint32(w) {
		goto z
	}
	g = base.F64_convert_i32_u(int32(5) << (uint(w) % 32))
A:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	x = base.I32_trunc_sat_f64_s(g)
e:
	K = int32(int64(I) + int64(int32(20)<<(uint(J)%32)))
	if x == 0 {
		goto B
	}
	base.MemoryFill(m, K, int32(0), x)
B:
	if F < 1 {
		goto C
	}
	y = 0
D:
	bB = *(*int32)(unsafe.Add(a, uint32(I+y*20)))
	aB = bB
E:
	p = aB & int32(int64(int32(2)<<(uint(w)%32))+int64(int32(-1)))
	if ay < 32769 {
		goto F
	}
	aC = 2
	aD = K + int32(uint32(p)>>(uint(aC)%32))*20 + p<<(uint(aC)%32)&12
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bC != 0 {
		goto g
	}
	aE = y + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	L = aE
G:
	if L != F {
		y = L
		goto D
	}
C:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	bF = bE & 223
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(bF)
y:
	aH = e + i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+19)))
	aI = int32(int64(aH) + int64(int32(20)<<(uint(N)%32)))
	aJ = l2
H:
	q = aJ & int32(int64(int32(2)<<(uint(N)%32))+int64(int32(-1)))
	if int32(1)<<(uint(N)%32) < 32769 {
		goto I
	}
	aK = 2
	bG = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(q)>>(uint(aK)%32))*20+q<<(uint(aK)%32)&12)))
	O = bG
J:
	if O == 0 {
		goto b
	}
	P = i + -20 + O*20
	Q = e + P
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bI != l2 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aL == base.I32_trunc_sat_f64_u(r) {
		f = P
		goto d
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	bJ = Fn10130(m, b+224, b+208)
	a = m.M
	if bJ != 0 {
		f = P
		goto d
	}
K:
	aJ = q + 1
	goto H
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto L
	}
	az = 2147483647
M:
	if base.F64_ne(g, g) != 0 {
		goto N
	}
	aA = az
O:
	x = aA
	goto e
z:
	g = base.F64_convert_i32_s(int32(10) << (uint(w) % 32))
	goto A
L:
	az = -2147483648
	goto M
N:
	aA = 0
	goto O
P:
	aG = y + 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aG)
	L = aG
	goto G
g:
	aB = p + 1
	goto E
F:
	aF = K + p>>3*20 + p<<1&14
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bD == 0 {
		goto P
	}
	goto g
I:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aI+q>>3*20+q<<1&14))))
	O = bH
	goto J
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = aN
	goto u
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, J, g, j, s, d, t, K, L, u, v, N, O, k, w int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, l, aa, ab, ac, ad int64
	var ae, af, x, y, ag, ah, ai, z, aj, ak, A, al, am, an, ao int64
	var ap, b, h, f, aq, ar, as, B, at, au, av, C, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, n, D, aH, aI, o, aJ, aK, aL, aM int32
	var aN, aO, i, p, E, q, F, aP, aQ, aR, G, H, aS, r, I float64
	e = 0
	ap = m.G0
	b = ap - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = h + base.I32_trunc_sat_f64_u(aN)
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aq) < 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ar) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+as)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	p = base.F64_reinterpret_i64(c)
	j = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = p
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au != 0 {
		goto p
	}
o:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	u = 4679683116023939072
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9224(m, b+368, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+368))
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	w = k & 4294967295
	if w != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9300(m, l0, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	m.G0 = b + 384
	return
d:
	Fn10017(m, 42, 72152)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9305(m, b+288, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aD != 0 {
		goto q
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto e
	}
q:
	x = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn9303(m, b+368, b+96, b+80, 378559351)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if aF != 2 {
		goto j
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto j
	}
	Fn10017(m, 42, 72080)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 72008)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 25856)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if c&4398046511104 == 0 {
		goto s
	}
	B = b + 368
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = aO
	g = J
t:
	if g == 0 {
		goto b
	}
	if g != 7 {
		p = i
		j = g
		goto f
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto b
	}
	p = i
	j = g
	goto f
s:
	i = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	g = int64(uint64(c)>>43) & 255
	goto t
p:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+av)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		C = b + 368
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
g:
	if w != 6 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn9876(m, b+368, b+208, b+192, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = q
	if 1 < uint64(l+-1) {
		goto u
	}
	F = float64(0)
	if base.F64_gt(q, F)|base.F64_lt(q, F) == 1 {
		goto i
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
u:
	if l == 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	az = Fn10003(m, b+144)
	a = m.M
	if az != 0 {
		goto i
	}
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto h
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if n&-129 == 67 {
		goto d
	}
	if n < 6 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aR) == 0) != 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	D = base.I32_wrap_i64(z)
	if D == 7 {
		goto l
	}
	if D != 33 {
		goto v
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn8776(m, b+368, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(A+-1) {
		goto w
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = float64(0)
	o = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
m:
	r = base.F64_convert_i32_u(o)
x:
	I = float64(0)
	if base.F64_gt(r, I)|base.F64_lt(r, I) == 1 {
		goto d
	}
	goto e
l:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aS))+4)))
	r = base.F64_convert_i32_u(aL & 1)
	goto x
v:
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9295(m, b+352, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aK != 7 {
		goto e
	}
	goto l
w:
	if base.B2i32(A == 0) != 0 {
		o = 1
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	aI = Fn10003(m, b+48)
	a = m.M
	o = base.B2i32(aI == 0)
	goto m
}
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, J, al, y, f, K, am, an, ao, L, ap, aq, ar, as, h, N int64
	var z, O, at, au, av, aw, ax, P, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, Q, aH, aI int64
	var aJ, b, aK, g, aL, l, c, aM, p, q, R, S, T, n, A, U int32
	var V, B, r, aN, o, d, W, i, aO, aP, aQ, aR, X, aS, Y, s int32
	var Z, aT, t, u, C, aa, ab, ac, ad, D, aU, aV, aW, aX, aY, ae int32
	var E, aZ, a0, a1 int32
	var a2, j, v, F, af, a3, k, G, ag, w, e, H, ah, x, ai, aj float64
	var ak float64
	I = 0
	aJ = m.G0
	b = aJ - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != 0 {
		goto u
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
u:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(al)
	if uint32(g+-92) <= 4294967283 {
		goto v
	}
	aL = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = l + base.I32_trunc_sat_f64_u(a2)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l+(aM-p)+-4)))
	if q < aL {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < R {
		r = R
		goto e
	}
	if 83 <= uint32(g) {
		goto w
	}
	n = 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < A {
		goto x
	}
	if q < p {
		goto d
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(n)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	B = base.I32_trunc_sat_f64_s(j)
y:
	if -1 < B {
		r = B
		goto e
	}
d:
	Fn10017(m, 42, 52488)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 304
	return
k:
	ak = float64(1)
	goto j
z:
	Fn10017(m, 42, 55072)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 52456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN != 6 {
		goto z
	}
	if r == 0 {
		goto l
	}
	o = g & 255
	d = 0
A:
	if 80 < o {
		goto B
	}
	if o == 67 {
		goto m
	}
	if base.B2i32(o == 72) == 0 {
		goto n
	}
	v = base.F64_convert_i32_s(d)
	if -1 < d {
		i = d
		goto C
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto D
	}
	W = 0
E:
	i = W
C:
	if 2147483646 < uint32(i) {
		goto o
	}
	if base.F64_ne(v, base.F64_convert_i32_u(i)) != 0 {
		goto o
	}
	F = float64(0)
	y = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aO) <= uint32(i) {
		k = F
		h = y
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aP) <= uint32(i) {
		k = F
		h = y
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aQ+i<<3)))
	if f == 0 {
		k = F
		h = y
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	k = base.F64_reinterpret_i64(f)
	h = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	x = v
g:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(Q+-1) {
		goto G
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto h
	}
	goto k
w:
	if !(85 <= uint32(g)) {
		n = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		n = 4
		goto f
	}
	if g == 90 {
		goto H
	}
	S = 8
I:
	if g == 89 {
		goto J
	}
	T = S
K:
	n = T
	goto f
H:
	S = 4
	goto I
J:
	T = 2
	goto K
x:
	if q < A*n+p {
		goto d
	}
	r = A
	goto e
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto L
	}
	U = 2147483647
M:
	if base.F64_ne(j, j) != 0 {
		goto N
	}
	V = U
O:
	B = V
	goto y
L:
	U = -2147483648
	goto M
N:
	V = 0
	goto O
l:
	ak = float64(0)
	goto j
n:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	ah = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ah
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn9290(m, b+272, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	x = ah
	goto g
P:
	G = base.F64_convert_i32_s(d)
	if -1 < d {
		s = d
		goto Q
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto R
	}
	Y = 0
S:
	s = Y
Q:
	ag = float64(0)
	N = 0
	if base.F64_ne(G, base.F64_convert_i32_u(s)) != 0 {
		H = ag
		z = N
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != -1 {
		D = Z
		goto q
	}
	w = float64(0)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l+(aT-t)+-4)))
	if u < 0 {
		e = w
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < C {
		goto T
	}
	if u < t {
		e = w
		goto c
	}
	aa = u - t
	if 0 <= aa {
		ab = aa
		goto r
	}
	e = w
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	D = base.I32_trunc_sat_f64_s(e)
q:
	if uint32(D) <= uint32(s) {
		H = ag
		z = N
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l+aU+s)+4)))
	H = base.F64_convert_i32_u(aV)
	z = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = H
	x = G
	goto g
t:
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = a3
	h = as
	goto b
o:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9290(m, b+272, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
F:
	if f&4398046511104 == 0 {
		goto U
	}
	X = b + 272
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	goto t
m:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	af = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9060(m, b+288, b+176, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = af
	goto g
B:
	if o == 81 {
		goto P
	}
	if base.B2i32(o == 195) == 0 {
		goto n
	}
	goto m
D:
	W = -1
	goto E
a:
	return
U:
	k = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto b
R:
	Y = -1
	goto S
r:
	e = base.F64_convert_i32_u(ab)
	goto c
T:
	if u < C+t {
		e = w
		goto c
	}
	ab = C
	goto r
s:
	if base.F64_lt(e, float64(0)) != 0 {
		goto V
	}
	ac = 2147483647
W:
	if base.F64_ne(e, e) != 0 {
		goto X
	}
	ad = ac
Y:
	D = ad
	goto q
V:
	ac = -2147483648
	goto W
X:
	ad = 0
	goto Y
h:
	ae = d + 1
	if ae < d {
		goto Z
	}
	E = ae
aa:
	if E < r {
		d = E
		goto A
	}
	goto l
G:
	if Q == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aY = Fn10003(m, b)
	a = m.M
	if aY != 0 {
		goto k
	}
	goto h
Z:
	E = 2147483647
	goto aa
}
func Fn9631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, b, aF, g, aG, aH, Y, aI, aJ, aK, Z, h, e, aa, aL, w int32
	var x, ab, y, J, ac, ad, K, ae, af, ag, L, ah, ai, z, aM, i int32
	var t, aN, aO, aP, N, aQ, A, O, j, aR, aS, aT, aU, aV, P, aW int32
	var aX, aY, aZ, aj, B, Q, k, a0, a1, a2, a3, a4, l, u, a5, a6 int32
	var a7, R, a8, C, S, n, a9, ba, bb, bc, bd, T, be, bf, bg, bh int32
	var v, ak, U, al, bi, D, E, am, F, V, an, ao, W, ap, aq, ar int32
	var X, bj, bk, as, at, G, bl, au, bm, av, bn int32
	var o, aw, bo, bp, bq, br, bs, bt, bu, bv, ax, bw, bx, by, bz, ay int64
	var bA, bB, bC, bD, bE, bF, az, aA, bG, bH, aB, aC, aD, f, bI, bJ int64
	var bK int64
	var bL, H, p, c, q, I, r, d, s, bM float64
	_, _, _, _, _, _ = aO, aW, aZ, a6, be, bh
	aE = m.G0
	b = aE - 320
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF != 0 {
		goto s
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 != 67 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	Y = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == Y {
		Z = Y
		goto w
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	aJ = Fn9324(m, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = aJ
w:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(bL)
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != -1 {
		L = aa
		goto g
	}
	H = float64(0)
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h+(aL-w)+-4)))
	if x < 0 {
		c = H
		goto b
	}
	if 83 <= uint32(g) {
		goto x
	}
	y = 1
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < J {
		goto y
	}
	if x < w {
		c = H
		goto b
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(y)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto i
	}
	K = base.I32_trunc_sat_f64_s(p)
z:
	if K < 0 {
		c = H
		goto b
	}
	ae = K
A:
	c = base.F64_convert_i32_u(ae)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	L = base.I32_trunc_sat_f64_s(c)
g:
	q = base.F64_add(base.F64_convert_i32_s(L), float64(4))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto k
	}
	z = base.I32_trunc_sat_f64_s(q)
B:
	if uint32(z) < 8193 {
		goto C
	}
	aM = m.G0
	i = aM - 32
	m.G0 = i
	t = z
l:
	aN = *(*int32)(unsafe.Add(a, _consts[85]))
	if aN != 0 {
		goto D
	}
	Fn10023(m)
	a = m.M
	goto l
t:
	Fn10017(m, 42, 68928)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	Fn9323(m, b+272, b+160)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		goto v
	}
a:
	return
x:
	if !(85 <= uint32(g)) {
		y = 2
		goto h
	}
	if uint32(g) < 87 {
		goto E
	}
	ab = 8
F:
	y = ab
	goto h
E:
	ab = 4
	goto F
i:
	if base.F64_lt(p, float64(0)) != 0 {
		goto G
	}
	ac = 2147483647
H:
	if base.F64_ne(p, p) != 0 {
		goto I
	}
	ad = ac
J:
	K = ad
	goto z
y:
	if J*y+w <= x {
		ae = J
		goto A
	}
	c = H
	goto b
G:
	ac = -2147483648
	goto H
I:
	ad = 0
	goto J
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto K
	}
	af = 2147483647
L:
	if base.F64_ne(c, c) != 0 {
		goto M
	}
	ag = af
N:
	L = ag
	goto g
K:
	af = -2147483648
	goto L
M:
	ag = 0
	goto N
k:
	if base.F64_lt(q, float64(0)) != 0 {
		goto O
	}
	ah = 2147483647
P:
	if base.F64_ne(q, q) != 0 {
		goto Q
	}
	ai = ah
R:
	z = ai
	goto B
O:
	ah = -2147483648
	goto P
Q:
	ai = 0
	goto R
c:
	ak = 2147483647
	if uint32(v) < uint32(ak) {
		goto S
	}
	U = ak
T:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al != -1 {
		X = al
		goto m
	}
	I = float64(0)
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h+(bi-D)+-4)))
	if E < 0 {
		d = I
		goto d
	}
	if 83 <= uint32(g) {
		goto U
	}
	F = 1
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < V {
		goto V
	}
	if E < D {
		d = I
		goto d
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(F)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto o
	}
	W = base.I32_trunc_sat_f64_s(r)
W:
	if W < 0 {
		d = I
		goto d
	}
	ap = W
X:
	d = base.F64_convert_i32_u(ap)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	X = base.I32_trunc_sat_f64_s(d)
m:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	Fn9213(m, b+288, b+128, b+112, Z, U, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	az = 4679492900512333824
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	bG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn9303(m, b+272, b+96, b+80, -1825465773)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_s(s)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(G)
	aB = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	bI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Fn9513(m, b+272, b+64, b+48, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	bM = *(*float64)(unsafe.Add(a, uint32(b)+272))
	au = base.I32_trunc_sat_f64_u(bM)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(au)
	if G == 0 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+au)+4))
	av = 4
	base.MemoryCopy(m, h+bm+av, h+U+av, G)
Z:
	m.G0 = b + 320
	return
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[86]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[87]))))
	Q = aj * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	if uint32(a0) <= uint32(k) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88]))) = k + B
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[90]))
	a3 = 254
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(k)>>4)))) = uint8(a3)
	if B == a1 {
		v = k
		goto c
	}
	base.MemoryFill(m, h+k, int32(0), B)
	v = k
	goto c
ab:
	v = P
	goto c
ac:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	bx = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bx) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	aZ = Fn9991(m, aY, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = i + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88]))) = j + A
	aS = *(*int32)(unsafe.Add(a, _consts[90]))
	aT = -2
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(j)>>4)))) = uint8(aT)
	if A == 0 {
		P = j
		goto e
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aV+j, aU, A)
	P = j
	goto e
D:
	aO = 0
	bu = *(*int64)(unsafe.Add(a, _consts[94]))
	bv = *(*int64)(unsafe.Add(a, _consts[95]))
	ax = bu + bv
	bw = Fn10050(m)
	a = m.M
	if ax < bw {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, ax)
	a = m.M
ae:
	if !(uint32(t) < 8193) {
		aP = Fn10052(m, t, 0)
		a = m.M
		P = aP
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[86]))))
	aQ = Fn10048(m, N)
	a = m.M
	if aQ == 0 {
		goto ac
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[87]))))
	O = N * 12
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[89])))
	if uint32(aR) <= uint32(j) {
		t = A
		goto l
	}
	goto ad
aa:
	a4 = m.G0
	l = a4 - 32
	m.G0 = l
	u = B
r:
	a5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a5 != 0 {
		goto af
	}
	Fn10023(m)
	a = m.M
	goto r
ag:
	v = T
	goto c
ah:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	bB = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bB) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	bh = Fn9991(m, bg, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))) = n + C
	ba = *(*int32)(unsafe.Add(a, _consts[90]))
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(n)>>4)))) = uint8(bb)
	if C == 0 {
		T = n
		goto f
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bd+n, bc, C)
	T = n
	goto f
af:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[94]))
	bz = *(*int64)(unsafe.Add(a, _consts[95]))
	ay = by + bz
	bA = Fn10050(m)
	a = m.M
	if ay < bA {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	Fn10051(m, ay)
	a = m.M
aj:
	if !(uint32(u) < 8193) {
		a7 = Fn10052(m, u, 0)
		a = m.M
		T = a7
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[86]))))
	a8 = Fn10048(m, R)
	a = m.M
	if a8 == 0 {
		goto ah
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[87]))))
	S = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	if uint32(a9) <= uint32(n) {
		u = C
		goto r
	}
	goto ai
S:
	U = v
	goto T
U:
	if !(85 <= uint32(g)) {
		F = 2
		goto n
	}
	if uint32(g) < 87 {
		goto ak
	}
	am = 8
al:
	F = am
	goto n
ak:
	am = 4
	goto al
o:
	if base.F64_lt(r, float64(0)) != 0 {
		goto am
	}
	an = 2147483647
an:
	if base.F64_ne(r, r) != 0 {
		goto ao
	}
	ao = an
ap:
	W = ao
	goto W
V:
	if V*F+D <= E {
		ap = V
		goto X
	}
	d = I
	goto d
am:
	an = -2147483648
	goto an
ao:
	ao = 0
	goto ap
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aq
	}
	aq = 2147483647
ar:
	if base.F64_ne(d, d) != 0 {
		goto as
	}
	ar = aq
at:
	X = ar
	goto m
aq:
	aq = -2147483648
	goto ar
as:
	ar = 0
	goto at
q:
	if base.F64_lt(s, float64(0)) != 0 {
		goto au
	}
	as = 2147483647
av:
	if base.F64_ne(s, s) != 0 {
		goto aw
	}
	at = as
ax:
	G = at
	goto Y
au:
	as = -2147483648
	goto av
aw:
	at = 0
	goto ax
}
func Fn9748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, d, e int32
	var Q, R, f, g, S, T, U, h, V, W, X, Y, i int32
	var j, k, Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, n, aj, ak int64
	var al, am, an, o, ao, ap, aq, ar, as, p, at, au, av, aw, ax, q int64
	var ay, az, aA, aB, aC, r, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL int64
	var aM, t, aN, aO, aP, aQ, aR, u, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, v, w, a3, x, y, a4, z, c, A, a5 float64
	var a6, B float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+320)) < 131073 {
		goto g
	}
	Fn8678(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4649966615260037120
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z != k {
		goto m
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aX, float64(768)) != 0 {
		goto h
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4664233878142058496
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj != n {
		goto n
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aZ, float64(6832)) != 0 {
		goto i
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665095895258234880
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = p
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at != p {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a1, float64(7616)) != 0 {
		goto j
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665843563165122560
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD != r {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.F64_ge(a3, float64(8400))
	if f != 0 {
		goto k
	}
	if f != 0 {
		goto q
	}
	x = float64(0)
r:
	c = x
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	A = float64(0)
	if base.F64_gt(c, A)|base.F64_lt(c, A) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4679174042140278784
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = t
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN != t {
		goto t
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a5, float64(65056)) != 0 {
		goto l
	}
u:
	B = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
s:
	m.G0 = b + 2384
	return
a:
	return
c:
	c = float64(1)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4650942981585502208
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae != l {
		goto w
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aY, float64(879)) == 0 {
		goto d
	}
	goto c
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	F = Fn10149(m, b+304, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto d
	}
	goto h
w:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	H = Fn10149(m, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 1 {
		goto c
	}
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4664320739560652800
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao != o {
		goto x
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a0, float64(6911)) != 0 {
		goto c
	}
	goto e
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	J = Fn10149(m, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 < uint32(J) {
		goto e
	}
	goto i
x:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	L = Fn10149(m, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto c
	}
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665165164490784768
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay != q {
		goto y
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.F64_le(a2, float64(7679))
	if d == 0 {
		goto f
	}
	if d != 0 {
		goto z
	}
	v = float64(0)
A:
	c = v
	goto b
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	O = Fn10149(m, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 1 < uint32(O) {
		goto f
	}
	goto j
y:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	e = Fn10149(m, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = base.B2i32(e < 1)
	if R == 0 {
		goto f
	}
	if e < 1 {
		goto B
	}
	w = float64(0)
C:
	c = w
	goto b
z:
	v = float64(1)
	goto A
B:
	w = float64(1)
	goto C
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665869401688375296
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI != s {
		goto D
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_le(a4, float64(8447))
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	c = z
	goto b
p:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	g = Fn10149(m, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(g) <= 1 {
		goto k
	}
	if uint32(g) < 2 {
		goto F
	}
	y = float64(0)
G:
	c = y
	goto b
q:
	x = float64(1)
	goto r
F:
	y = float64(1)
	goto G
D:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	T = Fn10149(m, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = base.B2i32(T < 1)
	goto E
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4679176103724580864
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = u
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS != u {
		goto H
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.F64_le(a6, float64(65071))
I:
	B = base.F64_convert_i32_u(i)
	goto v
t:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	V = Fn10149(m, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 1 < uint32(V) {
		goto u
	}
	goto l
H:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	X = Fn10149(m, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = base.B2i32(X < 1)
	goto I
}
func Fn9849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[100]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[100]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[101])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn9845(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn9845(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[100]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dX
	*(*int32)(unsafe.Add(a, _consts[101])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn9845(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn9845(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn9845(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn9845(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[100]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[102]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[100]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[100]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn9845(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn9845(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn9845(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn9845(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn9845(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 68
	f = l3
	goto b
}
