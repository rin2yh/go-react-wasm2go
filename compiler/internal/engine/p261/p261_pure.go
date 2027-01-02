package p261

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p260"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, f, h, P, p, j, Q, R, g int32
	var S, T, k, q, e, U, V, r, W, X, s, d, Y, Z, t, aa int32
	var ab, ac int32
	var c, u, i, ad, ae, af, ag, ah, ai, v, aj, ak, al, am, an, ao int64
	var ap, aq, ar, w, as, at, au, x, y, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, z, A, B, aK, aL, l, C, aM int64
	var aN, aO, aP, aQ, D, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var E int64
	var a2, a3, F, G, a4, n, a5, o, a6, a7 float64
	H = m.G0
	b = H - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(u) != 0 {
		i = u
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	i = 7
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	Fn10157(m, b+608, b+352, 111736, 4704360)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn9900(m, b+624, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	if base.I32_wrap_i64(v) != 0 {
		goto d
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn10157(m, b+592, b+48, 111736, 4704432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9901(m, b+448, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2688
	return
a:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	h = f + l1
	a3 = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn10157(m, b+560, b+304, 487464, 4704504)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	G = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if y != 1 {
		goto h
	}
	g = base.B2i32(x == 1) & base.F64_eq(F, G)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_s(g)
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn10157(m, b+512, b+224, 111736, 4704576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aF&4294967167 != 67 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4693639766871113728
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	Fn10143(m, b+448, 3, b+400)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	k = Fn10106(m, 0, 2)
	a = m.M
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	if i != 7 {
		l = i
		o = n
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		l = i
		o = n
		goto e
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[2]))))
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	l = aL
	o = a5
e:
	q = 3
	Fn9120(m, b+480, q)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = f + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(l)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(U)
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	if r != 0 {
		goto k
	}
	W = Fn10115(m, 627824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(W)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	Fn9394(m, b+448, b+192, 2380416, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn10112(m, k, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+k))) = 1
	s = 4
	Fn9120(m, b+464, s)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	d = f + base.I32_trunc_sat_f64_u(a7)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aK)
	Z = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693639491993206784
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if t != 0 {
		goto m
	}
	aa = Fn10115(m, 627864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	Fn9394(m, b+448, b+144, 2380488, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	Fn9876(m, b+448, b+112, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
h:
	p = base.I32_wrap_i64(x)
	j = base.I32_wrap_i64(y)
	if j&-129 != 67 {
		goto o
	}
	if p&-129 == 67 {
		av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
		Q = Fn10130(m, b+256, b+240)
		a = m.M
		g = Q
		goto b
	}
o:
	if j != p {
		g = 0
		goto b
	}
	if j == 4 {
		az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
		R = Fn10146(m, b+288, b+272)
		a = m.M
		g = base.B2i32(R == 0)
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G))
	goto b
i:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	Fn9072(m, b+448, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto n
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var H, a, I, J, K, L, N, O, d, P, e, Q, R, S, T, U int32
	var f, V, g, W, X, Y, Z, aa, h, ab, i, ac int32
	var c, j, ad, ae, k, l, af, ag, n, o, ah, ai, aj, ak, al, am int64
	var an, ao, p, q, ap, aq, r, s, ar, as, t, u, at, au, v, w int64
	var av, aw, ax, ay, az, aA, aB, aC, x, y, aD, aE, z, A, aF, aG int64
	var B, C, aH, aI, D, E, aJ, aK, aL, aM, aN, aO, aP, aQ, F, G int64
	var aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1 float64
	H = m.G0
	a = H - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+800)) < 131073 {
		goto b
	}
	Fn8678(m, a+800)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	ad = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	Fn9878(m, a+784, a+464, a+448)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = l
	af = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	Fn9878(m, a+768, a+432, a+416)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if base.I32_wrap_i64(n) == 4 {
		goto c
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if o&4294967295 != 4 {
		goto d
	}
c:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ak
	Fn9070(m, a+752, 1, a+368, a+352)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	p = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = p
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	ap = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	Fn9473(m, a+608, a+336, a+320)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = s
	aV = *(*float64)(unsafe.Add(b, uint32(a)+608))
	ar = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	as = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	Fn9878(m, a+736, a+304, a+288)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = u
	at = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = t
	Fn9878(m, a+720, a+272, a+256)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if base.I32_wrap_i64(v) == 4 {
		goto f
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if w&4294967295 != 4 {
		goto g
	}
f:
	av = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	Fn9070(m, a+704, 1, a+208, a+192)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	x = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = y
	aD = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	Fn9473(m, a+608, a+176, a+160)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = z
	A = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	aY = *(*float64)(unsafe.Add(b, uint32(a)+608))
	aF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	Fn9878(m, a+688, a+144, a+128)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = B
	C = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	Fn9878(m, a+672, a+112, a+96)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if base.I32_wrap_i64(D) == 4 {
		goto i
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if E&4294967295 != 4 {
		goto j
	}
i:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aM
	Fn9070(m, a+656, 1, a+48, a+32)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	F = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = G
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aS
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn9473(m, a+608, a+16, a)
	b = m.M
	ac = m.ExcPending
	if ac == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
		a1 = *(*float64)(unsafe.Add(b, uint32(a)+608))
		*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(base.F64_add(aV, aY), a1)
		m.G0 = a + 2848
		return
	}
a:
	return
d:
	if n == 1 {
		d = a + 784
		goto l
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = am
	Fn9067(m, a+608, a+400)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = a + 608
l:
	aT = *(*float64)(unsafe.Add(b, uint32(d)))
	if o == 1 {
		e = a + 768
		goto m
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	Fn9067(m, a+592, a+384)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = a + 592
m:
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	aU = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_sub(aT, aU)
	goto e
g:
	if v == 1 {
		f = a + 736
		goto n
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aA
	Fn9067(m, a+608, a+240)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = a + 608
n:
	aW = *(*float64)(unsafe.Add(b, uint32(f)))
	if w == 1 {
		g = a + 720
		goto o
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aC
	Fn9067(m, a+592, a+224)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = a + 592
o:
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	aX = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_sub(aW, aX)
	goto h
j:
	if D == 1 {
		h = a + 688
		goto p
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aO
	Fn9067(m, a+608, a+80)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = a + 608
p:
	aZ = *(*float64)(unsafe.Add(b, uint32(h)))
	if E == 1 {
		i = a + 672
		goto q
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aQ
	Fn9067(m, a+592, a+64)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = a + 592
q:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	a0 = *(*float64)(unsafe.Add(b, uint32(i)))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_sub(aZ, a0)
	goto k
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, g, d, R, e, c, S, p, h, T, q, U int32
	var V, W, X, Y, Z, aa, ab, ac, r, s, ad, t, u, ae, v, w int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var f, x, ap, aq, ar, y, z, as, at, au, av, A, aw, i, ax, ay int64
	var az, aA, aB, aC, aD, aE, B, aF, aG, aH, C, j, aI, D, E, k int64
	var aJ, F, G, l, aK, H, I, n, aL, aM, aN, J, o, aO, aP, aQ int64
	var K, aR, aS, aT, aU, aV, aW, L int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5 float64
	_ = Q
	N = m.G0
	b = N - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	d = Fn10114(m, l1, 5)
	a = m.M
	R = Fn10113(m, g+4751, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	S = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(R)
	Fn10056(m, d)
	a = m.M
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = e + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if q != 0 {
		goto c
	}
	U = Fn10115(m, 537672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(U)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn9394(m, b+592, b+368, 2327712, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn9304(m, b+592, b+336, b+320, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	if base.I32_wrap_i64(A) == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn9166(m, b+480, b+288, 523112, b+272, 4470216, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	Y = Fn10113(m, g+4756, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto f
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn9166(m, b+592, b+256, 537696, b+240, 4470432, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, g+4755, d)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ab)
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn9166(m, b+480, b+224, 537720, b+208, 4470648, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(r)
	s = e + r
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3840)))
	aY = *(*float64)(unsafe.Add(a, uint32(s)+3832))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn9881(m, b+480, b+192, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aZ
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(t)
	u = e + t
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+3856)))
	a0 = *(*float64)(unsafe.Add(a, uint32(u)+3848))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9881(m, b+480, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a1
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(v)
	w = e + v
	G = int64(*(*uint8)(unsafe.Add(a, uint32(w)+3424)))
	a2 = *(*float64)(unsafe.Add(a, uint32(w)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn9881(m, b+480, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a3
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn9881(m, b+480, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	ah = Fn10113(m, g+4753, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ah)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn9870(m, b+480, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a5
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	aj = Fn10113(m, g+4754, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ak == 0 {
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+528, b+16, 523112, b, 4471152, 1)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		m.G0 = b + 2656
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto d
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, e, d, X, f, c, l, Y, n, j, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, p, h int32
	var q, ao, ap, k, aq, ar, as, at, r, g, s, au, av, aw int32
	var i, t, ax, ay, az, u, v, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, w, aL, aM, aN, aO, aP, x, aQ, aR, aS, y, z, A, B int64
	var C, aT, aU, aV, D, E, F, G, H, aW, aX, aY, I, aZ, a0, a1 int64
	var J, K, a2, a3, L, a4, a5, a6, N, O int64
	var a7, a8, a9, ba, P, bb, Q, R, S float64
	T = m.G0
	b = T - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	W = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	d = Fn10114(m, W, 5)
	a = m.M
	X = Fn10113(m, e+373, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + f
	l = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	Y = Fn10113(m, e+374, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	n = 2
	Fn9120(m, b+528, n)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = f + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if o != 0 {
		goto c
	}
	aa = Fn10115(m, 125208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aa)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn9394(m, b+544, b+320, 2102424, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	Fn9304(m, b+544, b+288, b+272, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a8
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9166(m, b+432, b+240, 125232, b+224, 2696136, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a9
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn9166(m, b+432, b+208, 125784, b+192, 2696208, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	ag = Fn10113(m, e+368, d)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ag)
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9166(m, b+544, b+176, 125800, b+160, 2697216, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, e+363, 0)
	a = m.M
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ai)
	Fn10056(m, d)
	a = m.M
	ak = Fn10115(m, 126200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ak)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	z = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn8869(m, b+432, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	am = Fn10115(m, 126296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(am)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	E = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn8869(m, b+432, b+96, b+80, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	p = 2
	Fn9120(m, b+480, p)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = f + base.I32_trunc_sat_f64_u(P)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bb
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ba
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if q != 0 {
		goto f
	}
	ao = Fn10115(m, 126344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ao)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn9394(m, b+432, b+48, 2103360, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = P
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	k = 0
	aq = Fn10113(m, e+364, k)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	Q = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Q
	ar = Fn10113(m, e+365, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	R = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = R
	as = Fn10113(m, e+366, k)
	a = m.M
	at = Fn10113(m, e+367, k)
	a = m.M
	r = 4
	Fn9120(m, b+432, r)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	S = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = f + base.I32_trunc_sat_f64_u(S)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = R
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(as)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(at)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if s != 0 {
		goto i
	}
	au = Fn10115(m, 126376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(au)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn9394(m, b+432, b+16, 2103432, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = S
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2608
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(o)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto g
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto j
}
func Fn1739(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var H, a, I, J, K, k, L, N, O, l, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var c, n, o, ak, al, j, am, an, ao, ap, p, q, aq, ar, as, at int64
	var g, au, av, aw, ax, ay, az, r, aA, aB, aC, aD, aE, aF, s, t int64
	var aG, aH, aI, aJ, u, v, aK, aL, aM, aN, aO, aP, h, aQ, aR, aS int64
	var aT, f, aU, aV, aW, aX, aY, aZ, w, x, d, a0, a1, a2, a3, y int64
	var z, a4, a5 int64
	var a6, A, B, e, C, D, i, E, F, G float64
	H = m.G0
	a = H - 2688
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+624)) < 131073 {
		goto f
	}
	Fn8678(m, a+624)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	n = 4684288695354785792
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	ak = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = o
	Fn9900(m, a+608, a+464, a+448)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if j == 0 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+608))
	k = base.I32_trunc_sat_f64_u(a6)
	if j != 7 {
		goto k
	}
	if k == 0 {
		goto g
	}
k:
	L = 0
	N = *(*int32)(unsafe.Add(b, _consts[6]))
	O = Fn10113(m, N+8583, L)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(O)
	l = base.I32_wrap_i64(j)
	if l == 81 {
		goto l
	}
	if l != 72 {
		goto m
	}
	P = 0
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	R = *(*int32)(unsafe.Add(b, uint32(Q+k)+12))
	if R == P {
		goto n
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	Fn10157(m, a+576, a+288, 269488, 5427672)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	Fn9870(m, a+2672, a+272, a+256, a+240)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	e = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = f
	if 1 < uint64(f+-1) {
		goto o
	}
	C = float64(0)
	if base.F64_gt(e, C)|base.F64_lt(e, C) == 1 {
		goto h
	}
	d = f
	i = e
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(b, uint32(l0))) = i
	if 1 < uint64(d+-1) {
		goto p
	}
	E = *(*float64)(unsafe.Add(b, uint32(l0)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto i
	}
d:
	m.G0 = a + 2688
	return
a:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	Fn9051(m, a+2672, a+336, a+320, a+304)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	Fn10017(m, 42, 97192)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	u = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	Fn10157(m, a+544, a+176, 269488, 6289008)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aP
	Fn9870(m, a+2672, a+160, a+144, a+128)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = az
	Fn8778(m, a+496, a+432)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(r+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+496))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto j
	}
	goto e
n:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g
	au = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	Fn9187(m, a+2672, a+224, a+208, a+192)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aF
	Fn10157(m, a+576, a+400, 269488, 5427744)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	aG = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	Fn9870(m, a+2672, a+384, a+368, a+352)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
q:
	if r == 0 {
		goto e
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aB
	V = Fn10003(m, a+416)
	b = m.M
	if V == 0 {
		goto e
	}
	goto j
h:
	aW = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aX
	Fn10157(m, l0, a+96, 214592, 5427816)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aZ
	Fn10157(m, a+2672, a+80, 148536, 5427888)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	af = Fn10129(m, a+64, 97528, 4)
	b = m.M
	if af != 0 {
		goto r
	}
	D = float64(1)
s:
	d = 2
	i = D
	goto c
o:
	if f == 0 {
		d = 0
		i = e
		goto c
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aV
	ac = Fn10003(m, a+112)
	b = m.M
	if ac == 0 {
		d = f
		i = e
		goto c
	}
	goto h
r:
	D = float64(0)
	goto s
i:
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	Fn10157(m, a+2672, a+32, 214592, 5427960)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	Fn10157(m, a+560, a+16, 148536, 5428032)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	aj = Fn10129(m, a, 123920, 6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if aj != 0 {
		goto t
	}
	G = float64(1)
u:
	*(*float64)(unsafe.Add(b, uint32(l0))) = G
	goto d
p:
	if d == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a1
	ag = Fn10003(m, a+48)
	b = m.M
	if ag == 0 {
		goto d
	}
	goto i
t:
	G = float64(0)
	goto u
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, n, h, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, o int32
	var c, p, ah, ai, aj, q, r, ak, al, am, an, ao, i, ap, aq, ar int64
	var as, s, t, at, au, av, aw, ax, ay, az, aA, u, v, aB, aC, aD int64
	var aE, w, x, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, y, z, a1, a2, a3, a4 int64
	var d int64
	var a5, j, A, B, a6, k, C, D, f, E, a7, F, G, l, e float64
	H = m.G0
	a = H - 2768
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+688)) < 131073 {
		goto c
	}
	Fn8678(m, a+688)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = 37
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	h = n + l1
	p = int64(*(*uint8)(unsafe.Add(b, uint32(h)+192)))
	a5 = *(*float64)(unsafe.Add(b, uint32(h)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	ah = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aj
	Fn9870(m, a+512, a+448, a+432, a+416)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(q+-1) {
		goto h
	}
	j = float64(0)
	A = *(*float64)(unsafe.Add(b, uint32(a)+512))
	if base.F64_gt(A, j)|base.F64_lt(A, j) == 1 {
		goto d
	}
	l = j
e:
	d = 2
	e = l
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2768
	return
a:
	return
d:
	am = int64(*(*uint8)(unsafe.Add(b, uint32(h)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = am
	a6 = *(*float64)(unsafe.Add(b, uint32(h)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = a6
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ao
	Fn10157(m, a+624, a+384, 127160, 4074288)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	ap = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = as
	Fn9870(m, a+480, a+368, a+352, a+336)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if 1 < uint64(s+-1) {
		goto i
	}
	k = float64(0)
	C = *(*float64)(unsafe.Add(b, uint32(a)+480))
	if base.F64_gt(C, k)|base.F64_lt(C, k) == 1 {
		goto f
	}
	l = k
	goto e
h:
	r = 2
	B = float64(0)
	if q == 0 {
		d = r
		e = B
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = al
	L = Fn10003(m, a+400)
	b = m.M
	if L == 0 {
		d = r
		e = B
		goto b
	}
	goto d
f:
	av = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aw
	Fn10157(m, a+672, a+304, 433096, 4074360)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aA
	Fn9881(m, a+608, a+288, a+272)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Fn10157(m, a+656, a+256, 435008, 4074432)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aC
	Fn10157(m, a+640, a+240, 127160, 4074504)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aE
	Fn10157(m, a+2752, a+224, 368, 4074576)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = x
	aF = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = w
	Fn9870(m, a+2752, a+208, a+192, a+176)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	g = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = f
	if 1 < uint64(g+-1) {
		goto j
	}
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) == 1 {
		goto g
	}
	d = g
	e = f
	goto b
i:
	t = 2
	D = float64(0)
	if s == 0 {
		d = t
		e = D
		goto b
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = au
	P = Fn10003(m, a+320)
	b = m.M
	if P == 0 {
		d = t
		e = D
		goto b
	}
	goto f
g:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aM
	Fn10157(m, a+592, a+144, 430216, 4074648)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aO
	Fn10157(m, a+576, a+128, 127160, 4074720)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aQ
	Fn10157(m, a+560, a+112, 368, 4074792)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aW
	Fn9870(m, a+544, a+96, a+80, a+64)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aY
	Fn10157(m, a+528, a+48, 431136, 4074864)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if ac != 72 {
		goto k
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	ad = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(a7))))
	G = base.F64_convert_i32_u(ad)
l:
	o = base.F64_le(G, float64(1))
m:
	l = base.F64_convert_i32_u(o)
	goto e
j:
	if g == 0 {
		d = 0
		e = f
		goto b
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aK
	W = Fn10003(m, a+160)
	b = m.M
	if W == 0 {
		d = g
		e = f
		goto b
	}
	goto g
n:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a))) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a4
	af = Fn10149(m, a+16, a)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = base.B2i32(af < 1)
	goto m
k:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a0
	Fn9872(m, a+2752, a+32)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	y = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4607182418800017408
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = z
	if y != z {
		goto n
	}
	G = F
	goto l
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, e, d, I, J, K, L, N, O, P, Q, f, R int32
	var S, l, T, U, V, W, X, g, Y, Z, n, aa, ab, ac, ad int32
	var c, o, ae, h, af, ag, ah, ai, p, aj, ak, q, r, al, am, an int64
	var ao, k, ap, aq, ar, as, s, t, at, au, u, av, aw, ax, v, ay int64
	var az, aA, i, aB, aC, aD, aE, aF, aG, w, aH, aI, x, aJ, y, aK int64
	var aL, aM, j, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0 int64
	var a1, z, A, a2, B, C, a3, a4, D, E, a5, a6 float64
	F = m.G0
	b = F - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+688)) < 131073 {
		goto e
	}
	Fn8678(m, b+688)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	Fn10157(m, b+656, b+416, 104504, 2940864)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9870(m, b+544, b+400, b+384, b+368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(p+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+544))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	Fn10157(m, b+496, b+304, 136616, 2940936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
	if 1 < uint64(k+-1) {
		goto k
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+672))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto b
	}
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+672))
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	Fn10157(m, b+496, b+256, 104176, 2941080)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	Fn9120(m, b+624, 2)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = e + base.I32_trunc_sat_f64_u(a4)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4663679724281659392
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if l != 0 {
		goto l
	}
	T = Fn10115(m, 215624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(T)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	Fn9394(m, b+496, b+240, 2192784, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn9876(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(w+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+608))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto c
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto o
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2736
	return
a:
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto p
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto d
j:
	if p == 0 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	K = Fn10003(m, b+352)
	a = m.M
	if K == 0 {
		goto g
	}
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
b:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	Fn10157(m, b+496, b+272, 136600, 2941008)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	goto h
k:
	if k == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	O = Fn10003(m, b+288)
	a = m.M
	if O != 0 {
		goto h
	}
	goto b
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto m
c:
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a5
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn10157(m, b+576, b+128, 107440, 2941152)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9120(m, b+560, 2)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = e + base.I32_trunc_sat_f64_u(a6)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4663679724281659392
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Z)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if n != 0 {
		goto q
	}
	aa = Fn10115(m, 215648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aa)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn9394(m, b+496, b+112, 2192856, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn9876(m, b+496, b+80, b+64, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	goto i
n:
	if w == 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	W = Fn10003(m, b+144)
	a = m.M
	if W != 0 {
		goto i
	}
	goto c
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto r
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto d
}
func Fn2856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, ae, o, c, d, af, e, k, ag, p, q, r, ah, ai int32
	var aj, s, f, ak, g, l, al, t, u, v, am, an, ao, ap, aq, ar int32
	var as, w, h, at, i, n, au, x, y, z, av, aw int32
	var j, ax, ay, az, aA, A, B, C, D, aB, aC, E, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, F, G, H, I, aL, aM, J, aN, aO, K, L, aP int64
	var aQ, N, aR, aS, O, P, aT, aU, Q, aV, aW, aX, aY, aZ, a0, R int64
	var S, a1, a2, T int64
	var a3, a4, U, V, a5, a6, W, X, Y, Z, aa, ab, a7, a8 float64
	ac = m.G0
	b = ac - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+496)) < 131073 {
		goto g
	}
	Fn8678(m, b+496)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax == 7 {
		goto l
	}
	d = o
m:
	if d == 0 {
		e = o
		goto n
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = af
n:
	if e == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(k)>>16) != e {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + ag
	q = k & 65535
	r = q << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	a4 = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a4
o:
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	D = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(E+-1) {
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+416))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2544
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(a3)
	goto m
h:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9162(m, b+432, b+288, 264544, 3161256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aG
	s = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto q
	}
	f = s
r:
	if f == 0 {
		g = s
		goto s
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ak
s:
	if g == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(l)>>16) != g {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + al
	u = l & 65535
	v = u << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	a6 = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a6
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn9870(m, b+384, b+192, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(J+-1) {
		goto u
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+384))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto d
	}
	goto b
p:
	if E == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aj = Fn10003(m, b+224)
	a = m.M
	if aj != 0 {
		goto b
	}
	goto c
q:
	f = base.I32_trunc_sat_f64_u(a5)
	goto r
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn9162(m, b+432, b+208, 264544, 3161328)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
d:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn9906(m, b+352, b+128, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(N+-1) {
		goto v
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto e
	}
	goto b
u:
	if J == 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	ao = Fn10003(m, b+144)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto d
e:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9906(m, b+320, b+80, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(Q+-1) {
		goto w
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto f
	}
	goto b
v:
	if N == 0 {
		goto e
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aq = Fn10003(m, b+96)
	a = m.M
	if aq != 0 {
		goto b
	}
	goto e
f:
	w = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto x
	}
	h = w
y:
	if h == 0 {
		i = w
		goto z
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = at
z:
	if i == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(n)>>16) != i {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + au
	y = n & 65535
	z = y << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	a8 = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a8
k:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9881(m, b+432, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	if Q == 0 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	as = Fn10003(m, b+48)
	a = m.M
	if as != 0 {
		goto b
	}
	goto f
x:
	h = base.I32_trunc_sat_f64_u(a7)
	goto y
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn9162(m, b+432, b+32, 227976, 3161400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, g, c, k, l, G, H, I, h, n, J, i, j int32
	var K, e, L, N, o, O, P, p, f, Q, R, q, S, T, U, r int32
	var V, W, X, Y, Z, aa, ab int32
	var d, s, ac, ad, ae, t, af, ag, ah, u, ai, aj, ak, al, am, an int64
	var v, w, x, ao, y, ap, aq, ar, as, at, z, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, A, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, B, C, a6, a7, a8, a9, ba, bb, bc float64
	D = m.G0
	b = D - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1120)))
	a4 = *(*float64)(unsafe.Add(a, uint32(l)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	Fn10157(m, b+592, b+352, 487464, 5863560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a5
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	Fn9886(m, b+464, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(u+-1) {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = float64(0)
	h = base.F64_gt(B, C) | base.F64_lt(B, C) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = a6
	if n&127 != 67 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4695499315911589888
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4687006138342834176
	i = 3
	Fn10143(m, b+2688, i, b+400)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	j = Fn10106(m, 0, 2)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Fn9120(m, b+512, i)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = g + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(K)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if o != 0 {
		goto h
	}
	O = Fn10115(m, 844376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(O)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9394(m, b+2688, b+272, 2540760, b+256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn10112(m, j, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+j))) = 1
	p = 3
	Fn9120(m, b+496, p)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = g + base.I32_trunc_sat_f64_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ao)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Q)
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695498903594729472
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a7
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if q != 0 {
		goto j
	}
	S = Fn10115(m, 844416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(S)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn9394(m, b+2688, b+224, 2540832, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn9876(m, b+2688, b+192, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bb
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(r)
	switch r + -11 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn10157(m, b+2688, b+96, 293344, 5863632)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	Fn2997(m, b+480, Y, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bc
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn9901(m, b+2688, b+64, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto n
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2704
	return
a:
	return
e:
	if base.B2i32(u == 0) != 0 {
		h = 1
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	I = Fn10003(m, b+304)
	a = m.M
	h = base.B2i32(I == 0)
	goto c
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn9072(m, b+448, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto k
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	Fn8796(m, b+2688, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	goto d
m:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn8760(m, b+2688, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	goto d
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto o
}
func Fn3517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, f, c, I, J, K, L, k, N, l, g, O, n int32
	var P, Q, R, o, S, T, p, d, U, V, q, W, X, Y, Z, aa int32
	var ab, ac, ad, r, e, s, t, ae, af int32
	var h, ag, u, v, w, ah, ai, aj, ak, al, am, an, ao, i, ap, aq int64
	var ar, as, at, au, av, x, aw, ax, ay, az, aA, j, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, aR, z, aS int64
	var A, B, aT, aU, aV, C, aW, aX, D, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, E, a7, a8, a9, ba, bb, bc, bd, be, bf float64
	F = m.G0
	b = F - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	Fn9900(m, b+592, b+368, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn3501(m, b+656, J, b+336, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + L
	an = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	a4 = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	Fn9120(m, b+576, 2)
	a = m.M
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a5
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn9876(m, b+560, b+304, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	l = 2
	Fn9120(m, b+560, l)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = f + base.I32_trunc_sat_f64_u(E)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if n != 0 {
		goto c
	}
	P = Fn10115(m, 601880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(P)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	Fn9394(m, b+448, b+240, 2356800, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	o = f + R
	az = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	a7 = *(*float64)(unsafe.Add(a, uint32(o)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a7
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	Fn9120(m, b+528, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn9876(m, b+448, b+208, b+192, b+176, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Fn10157(m, b+448, b+144, 128032, 4570656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	p = 5
	Fn9120(m, b+512, p)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = f + base.I32_trunc_sat_f64_u(ba)
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(U)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = a9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 601912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(W)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn9394(m, b+448, b+128, 2356872, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn6915(m, b+448, Y, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bb
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn10157(m, b+624, b+64, 111736, 4570728)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn3499(m, b+592, ab, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10157(m, b+448, b+32, 128032, 4570800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	bd = *(*float64)(unsafe.Add(a, uint32(b)+576))
	r = 5
	Fn9120(m, l0, r)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(be)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bc
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693384474015039488
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(s)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bf
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bd
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if t != 0 {
		goto g
	}
	ae = Fn10115(m, 601968)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9394(m, b+448, b+16, 2356944, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	m.G0 = b + 2720
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto h
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, b, v, w, aj, ak, al, x, y, am, an, z, n, o, f, A int32
	var ao, ap, B, aq, C, ar, D, E, F, G, H, e, as, I, at, au int32
	var av, aw, ax, ay, az, J, aA, aB, g, h, aC, d, K, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, i, j, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, L, N, p, O, P, aV, q, aW int32
	var c, aX, Q, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var R, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, S, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, T, U, V, W, by, r, bz int64
	var bA, X, Y, Z, aa, bB, s, ab, ac, bC, bD, bE, bF, t, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, ad, ae, k, bZ, af, l, b0, ag, u, ah float64
	_, _, _, _, _ = al, an, ao, ax, aI
	ai = m.G0
	b = ai - 2704
	m.G0 = b
	v = -1
	w = 0
r:
	if v == 1 {
		F = w
		goto e
	}
	if 33030144 <= uint32(b+640) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+640)) < 131073 {
		goto f
	}
	Fn8678(m, b+640)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	al = 0
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	if x < am {
		C = y
		goto g
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	if z <= n {
		A = n
		goto s
	}
	o = n
t:
	if o != 0 {
		goto u
	}
	f = 8
v:
	if f < z {
		o = f
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = f
	A = f
s:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	B = Fn8674(m, ap, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = B
	if B != 0 {
		goto w
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto x
b:
	goto y
a:
	aU = int32(m.ExcTag)
	bU = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aU == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
e:
	if F != 0 {
		goto B
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 2
	Fn9120(m, b+624, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = H + base.I32_trunc_sat_f64_u(bW)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bV
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4692012352223051776
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(G)
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	if I != 0 {
		goto C
	}
	at = Fn10115(m, 511144)
	a = m.M
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(at)
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9394(m, b+480, b+88, 2309856, b+72)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn4100(m, b+608, l1, b+56, b+40)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto E
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	Fn10004(m, l0, b+24, b+8)
	a = m.M
F:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aJ + -1
	m.G0 = b + 2704
	return
g:
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	D = ar + C*164 + -164
	E = b + 396
	if E == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = 0
	goto e
w:
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	C = aq
	goto g
u:
	f = o << 1
	goto v
G:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9120(m, b+528, 4)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn10157(m, b+512, b+312, 376, 4395696)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn9306(m, b+448, b+296, b+280)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	i = b + 264
	T = *(*int64)(unsafe.Add(a, uint32(i)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto i
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto H
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(V) {
		goto I
	}
	W = V
J:
	r = W
j:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	j = b + 248
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto k
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto K
	}
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(Z) {
		goto L
	}
	aa = Z
M:
	s = aa
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn9895(m, b+576, b+232, b+216, b+200, 2, b+432)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn10157(m, b+416, b+184, 125304, 4395768)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = u
	if 1 < uint64(t+-1) {
		goto N
	}
	ah = float64(0)
	if base.F64_gt(u, ah)|base.F64_lt(u, ah) == 1 {
		goto m
	}
c:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn10015(m, b+104)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
E:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto F
B:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ay + -1
	a9 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	J = az + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	bX = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	Fn10157(m, b+608, b+376, 6328, 4395552)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	Fn10157(m, b+544, b+360, 392, 4395624)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	g = b + 464
	h = b + 344
	aC = m.G0
	d = aC - 48
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K == 6 {
		goto O
	}
	if K != 33 {
		goto P
	}
	bi = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bj
	Fn8721(m, d+32, d+16)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bl
	Fn8779(m, g, d)
	a = m.M
n:
	m.G0 = d + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(S+-1) {
		goto Q
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto d
	}
	goto h
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
	goto D
O:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*float64)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(bY))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aF)>>4) & 1)
	goto n
P:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto n
d:
	Fn10017(m, 42, 243456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
Q:
	if S == 0 {
		goto d
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	aG = Fn10003(m, b+328)
	a = m.M
	if aG != 0 {
		goto h
	}
	goto d
o:
	r = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto j
i:
	bZ = *(*float64)(unsafe.Add(a, uint32(i)))
	af = bZ
	goto o
H:
	k = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_ge(k, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		af = k
		goto o
	}
R:
	by = Fn9997(m, k)
	a = m.M
	r = by
	goto j
I:
	W = 9221120237041090560
	goto J
p:
	s = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto l
k:
	b0 = *(*float64)(unsafe.Add(a, uint32(j)))
	ag = b0
	goto p
K:
	l = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		ag = l
		goto p
	}
S:
	bB = Fn9997(m, l)
	a = m.M
	s = bB
	goto l
L:
	aa = 9221120237041090560
	goto M
m:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	Fn10157(m, b+400, b+152, 125304, 4395840)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aQ != 0 {
		goto T
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
N:
	if t == 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	aO = Fn10003(m, b+168)
	a = m.M
	if aO == 0 {
		goto c
	}
	goto m
T:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	Fn9166(m, b+560, b+136, 125304, b+120, 4395912, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
z:
	L = int32(bU)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	O = b + 396
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if P == 0 {
		goto q
	}
	if O == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if aV == O {
		goto U
	}
	q = 0
V:
	if q != 0 {
		goto W
	}
	Fn66(m, p, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	v = q
	w = N
	goto r
q:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	q = P
	goto V
}
func Fn4167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, d, l, e, D, f, E, F, G, H, g, I, o int32
	var J, K, p, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var c, q, h, r, s, Y, Z, aa, ab, t, u, ac, ad, i, v, w int64
	var ae, af, ag, ah, n, ai, aj, ak, al, am, an, ao, ap, j, aq, ar int64
	var as, at, au, av, aw, ax, x, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, y, z float64
	A = m.G0
	b = A - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+752)) < 131073 {
		goto d
	}
	Fn8678(m, b+752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	e = d + l
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a2
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto j
	}
	Fn10056(m, l)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + D
	a3 = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a3
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a4
	Y = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	Fn9876(m, b+608, b+496, b+480, b+464, b+448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if F != 7 {
		goto e
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto k
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2800
	return
a:
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + H
	a6 = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a6
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	a7 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a7
	ae = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	Fn9876(m, b+704, b+432, b+416, b+400, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if n == 0 {
		goto f
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	o = base.I32_trunc_sat_f64_u(a8)
	if n != 7 {
		goto l
	}
	if o == 0 {
		goto f
	}
l:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = Fn10113(m, J+8236, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(K)
	p = base.I32_wrap_i64(n)
	if p == 81 {
		goto m
	}
	if p != 72 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	if L == 0 {
		goto o
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn10157(m, b+640, b+224, 296120, 6134208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn9870(m, b+656, b+208, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
p:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
g:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto q
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	goto g
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	Fn9626(m, b+656, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	Fn10157(m, b+624, b+112, 296120, 6325800)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn9870(m, b+672, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	Fn8778(m, b+528, b+368)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(x+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+528))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto i
	}
	goto c
o:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn8725(m, b+656, b+160, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
i:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	Fn10157(m, b+640, b+336, 296120, 6134280)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	Fn9870(m, b+656, b+320, b+304, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
r:
	if x == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	Q = Fn10003(m, b+352)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto i
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
}
func Fn4335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var W, b, X, Y, Z, k, g, l, aa, d, t, ab, ac, ad, ae, af int32
	var ag, ah, ai, h, n, aj, e, u, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au int32
	var c, v, av, aw, ax, ay, az, w, aA, aB, aC, aD, aE, aF, aG, aH int64
	var x, y, z, A, aI, p, o, B, C, D, aJ, q, E, F, aK, aL int64
	var aM, aN, G, aO, aP, aQ, aR, aS, H, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, I, J, K, L, a1, r, N, O, P, a2, s, Q, R, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, S, T, i, f, bj, bk, U, V, j float64
	W = m.G0
	b = W - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+592)) < 131073 {
		goto f
	}
	Fn8678(m, b+592)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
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
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Z + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	bh = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	g = b + 416
	l = b + 336
	aa = m.G0
	d = aa - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if t == 6 {
		goto q
	}
	if t != 33 {
		goto r
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	Fn8721(m, d+32, d+16)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	Fn8779(m, g, d)
	a = m.M
g:
	m.G0 = d + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(w+-1) {
		goto s
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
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
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(bi))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ad)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
h:
	Fn9120(m, b+560, 8)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn10157(m, b+544, b+304, 376, 4215048)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	Fn9306(m, b+400, b+288, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	z = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(z) {
		goto u
	}
	A = z
v:
	p = A
j:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	B = o + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	C = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(C) {
		goto x
	}
	D = C
y:
	q = D
k:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	E = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	Fn9895(m, b+528, b+256, b+240, b+224, 2, b+384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn10157(m, b+512, b+208, 468088, 4215120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bj
	G = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	h = b + 368
	n = b + 192
	aj = m.G0
	e = aj - 48
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u == 6 {
		goto z
	}
	if u != 33 {
		goto A
	}
	aP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aQ
	Fn8721(m, e+32, e+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aS
	Fn8779(m, h, e)
	a = m.M
l:
	m.G0 = e + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(H+-1) {
		goto B
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+368))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if w == 0 {
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	ae = Fn10003(m, b+320)
	a = m.M
	if ae == 0 {
		goto i
	}
	goto h
b:
	p = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto j
t:
	if base.F64_ge(i, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aI = Fn9997(m, i)
	a = m.M
	p = aI
	goto j
u:
	A = 9221120237041090560
	goto v
c:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	aJ = Fn9997(m, f)
	a = m.M
	q = aJ
	goto k
x:
	D = 9221120237041090560
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(bk))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(am)>>4) & 1)
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto l
m:
	Fn9120(m, b+480, 8)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn10157(m, b+464, b+160, 376, 4215192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn9306(m, b+400, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	J = I + -1
	if 3 < uint64(J) {
		goto d
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	K = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(K) {
		goto F
	}
	L = K
G:
	r = L
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	N = o + -1
	if 3 < uint64(N) {
		goto e
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	O = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(O) {
		goto I
	}
	P = O
J:
	s = P
p:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9895(m, b+448, b+112, b+96, b+80, 2, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9870(m, b+432, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto K
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2640
	return
B:
	if H == 0 {
		goto n
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	an = Fn10003(m, b+176)
	a = m.M
	if an == 0 {
		goto n
	}
	goto m
d:
	r = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
E:
	if base.F64_ge(j, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	a1 = Fn9997(m, j)
	a = m.M
	r = a1
	goto o
F:
	L = 9221120237041090560
	goto G
e:
	s = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto p
H:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a2 = Fn9997(m, f)
	a = m.M
	s = a2
	goto p
I:
	P = 9221120237041090560
	goto J
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto L
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Z, b, aa, ab, ac, v, w, d, j, ad, k, o, ae, x, y, z int32
	var af, ag, ah, ai, aj, ak, l, n, A, al, am, an, ao int32
	var c, ap, aq, p, ar, as, at, au, av, aw, B, C, D, E, F, ax int64
	var q, G, H, I, J, ay, r, K, L, N, O, az, s, P, Q, R int64
	var S, aA, t, T, U, V, W, aB, u, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, X, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, Y int64
	var a3, a4, a5, e, f, g, h, i float64
	Z = m.G0
	b = Z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn10157(m, b+432, b+248, 127048, 3443496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if p == 0 {
		goto i
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	v = base.I32_trunc_sat_f64_u(a3)
	if p != 7 {
		goto p
	}
	if v == 0 {
		goto i
	}
p:
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto q
	}
	j = w
r:
	if j == 0 {
		k = w
		goto s
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ad
s:
	if k == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(o)>>16) != k {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	x = d + ae
	y = o & 65535
	z = y << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	a5 = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a5
t:
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto b
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	E = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(E) {
		goto v
	}
	F = E
w:
	q = F
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	I = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(I) {
		goto y
	}
	J = I
z:
	r = J
l:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	s = O
m:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto e
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	R = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(R) {
		goto E
	}
	S = R
F:
	t = S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	T = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto H
	}
	W = V
I:
	u = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -536561674256248
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	Fn9895(m, b+400, b+216, b+200, b+184, 7, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.I32_wrap_i64(p) != 72 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	if ah == 0 {
		goto K
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn10157(m, b+384, b+104, 111680, 3443640)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn9870(m, b+352, b+88, b+72, b+56)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2496
	return
a:
	return
i:
	Fn10017(m, 42, 97192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = base.I32_trunc_sat_f64_u(a4)
	goto r
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn9162(m, b+352, b+232, 244944, 3443568)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
b:
	q = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, e)
	a = m.M
	q = ax
	goto k
v:
	F = 9221120237041090560
	goto w
c:
	r = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, f)
	a = m.M
	r = ay
	goto l
y:
	J = 9221120237041090560
	goto z
d:
	s = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
A:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	s = az
	goto m
B:
	O = 9221120237041090560
	goto C
e:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
D:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aA = Fn9997(m, h)
	a = m.M
	t = aA
	goto n
E:
	S = 9221120237041090560
	goto F
f:
	u = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aB = Fn9997(m, i)
	a = m.M
	u = aB
	goto o
H:
	W = 9221120237041090560
	goto I
J:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn10157(m, b+368, b+168, 111680, 6206064)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	Fn9870(m, b+352, b+152, b+136, b+120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
K:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	l = Fn10049(m, ak, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn10109(m, l, A, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = base.F64_convert_i32_u(l)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9301(m, b+352, b+24, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, d, c, X, Y, Z, k, aa, ab, ac, l int32
	var n, ad, ae, af, o, ag, ah, ai, p, q, aj, ak, al, r, am, an int32
	var ao, s, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var e, az, aA, aB, aC, t, aD, aE, u, v, aF, aG, w, x, aH, aI int64
	var y, z, aJ, aK, A, B, aL, aM, C, D, aN, aO, E, aP, aQ, F int64
	var G, H, aR, aS, I, aT, aU, g, h, J, aV, aW, K, aX, aY, L int64
	var aZ, a0, N, O, P, a1, a2 int64
	var a3, i, Q, j, R, f float64
	S = m.G0
	b = S - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	V = *(*int32)(unsafe.Add(a, _consts[1]))
c:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	Fn10157(m, b+528, b+368, 97528, 3984288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if d|128 != 195 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = V + base.I32_trunc_sat_f64_u(a3)
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	switch X + -14 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 5:
		goto j
	case 8:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	f = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2624
	return
b:
	return
d:
	f = float64(1)
	goto e
n:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	L = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	av = Fn10130(m, b+128, b+112)
	a = m.M
	if av == 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn10157(m, b+512, b+96, 111656, 3984360)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn5375(m, b+2608, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(P+-1) {
		goto o
	}
	j = float64(0)
	R = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.F64_gt(R, j)|base.F64_lt(R, j) != 1 {
		goto c
	}
	f = j
	goto e
p:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	I = 4681776036407410688
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	ar = Fn10130(m, b+272, b+256)
	a = m.M
	if ar == 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	Fn10157(m, b+2608, b+240, 150880, 3984648)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	Fn5375(m, b+2608, b+224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(J+-1) {
		goto q
	}
	i = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.F64_gt(Q, i)|base.F64_lt(Q, i) != 1 {
		goto c
	}
	f = i
	goto e
g:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn10157(m, b+2608, b+288, 133880, 3984720)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	goto c
j:
	if d != 195 {
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = an
s:
	if s != 84 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	E = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	ap = Fn10130(m, b+352, b+336)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto g
m:
	if d != 195 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = ak
u:
	if r != 84 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	C = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	am = Fn10130(m, b+320, b+304)
	a = m.M
	if am != 0 {
		goto g
	}
	goto a
l:
	if d != 195 {
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ah
w:
	q = p & 65535
	if q == 84 {
		goto p
	}
	if q != 79 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	A = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aj = Fn10130(m, b+192, b+176)
	a = m.M
	if aj != 0 {
		goto d
	}
	goto a
k:
	if d != 195 {
		goto x
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = ae
y:
	if o != 79 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	y = 4681781533965549568
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	ag = Fn10130(m, b+160, b+144)
	a = m.M
	if ag != 0 {
		goto d
	}
	goto a
i:
	if d != 195 {
		goto z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ab
A:
	n = l & 65535
	if n == 77 {
		goto n
	}
	if n != 73 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	w = 4681743051058577408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ad = Fn10130(m, b+48, b+32)
	a = m.M
	if ad != 0 {
		goto d
	}
	goto a
h:
	if d != 195 {
		goto B
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = Y
C:
	if k != 67 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	u = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aa = Fn10130(m, b+16, b)
	a = m.M
	if aa == 0 {
		goto a
	}
	goto d
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = Z
	goto C
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ac
	goto A
x:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = af
	goto y
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = ai
	goto w
t:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = al
	goto u
r:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = ao
	goto s
q:
	if J == 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	au = Fn10003(m, b+208)
	a = m.M
	if au == 0 {
		goto c
	}
	goto a
o:
	if P == 0 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	ay = Fn10003(m, b+64)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, an, y, c, d, ao, j, r, ap, z, A, B, aq int32
	var ar, k, C, as, l, s, at, D, E, F, au, av, aw, n, t, ax int32
	var G, H, I, ay, az, aA, aB, o, u, aC, J, K, L, N, aD, O int32
	var g, aE, p, v, aF, P, Q, R, S, aG, T, h, aH, q, w, aI int32
	var U, V, W, X, aJ, aK, aL int32
	var Y, aM, aN, e, Z, aO, aP, aQ, aR, aS, aT, aU, aV, aa, aW, aX int64
	var aY, aZ, ab, ac, f, ad, x, a0, a1, a2, a3, a4, ae, a5, a6, a7 int64
	var a8, a9, af, ba, bb, bc, bd, be, bf int64
	var ag, ah, i, ai, aj, bg, bh, bi, bj float64
	ak = m.G0
	b = ak - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Y+-1) {
		goto n
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 261904)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto o
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == 7 {
		goto p
	}
	d = y
q:
	if d == 0 {
		j = y
		goto r
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ao
r:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	z = c + ap
	A = r & 65535
	B = A << 3
	*(*int64)(unsafe.Add(a, uint32(z+B+r&65528)+8)) = 0
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))) = uint8(aq)
s:
	k = 0
	C = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+C))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 72
	ai = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ai
	if d == k {
		l = k
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = as
t:
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + at
	E = s & 65535
	F = E << 3
	*(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8)) = ai
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(au)
	Fn10056(m, d)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aa
	if d != 0 {
		goto v
	}
	n = 0
w:
	if n == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(t)>>16) != n {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + ax
	H = t & 65535
	I = H << 3
	*(*int64)(unsafe.Add(a, uint32(G+I+t&65528)+8)) = 0
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))) = uint8(ay)
x:
	ab = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn9121(m, b+2384, b+128, b+112, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aj
	if d != 0 {
		goto y
	}
	o = 0
z:
	if o == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[35])))
	if int32(uint32(u)>>16) != o {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	J = c + aC
	K = u & 65535
	L = 3
	N = K << (uint(L) % 32)
	*(*float64)(unsafe.Add(a, uint32(J+N+u&65528)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(J+K+N&524224))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < uint32(L) {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	O = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto A
	}
	g = O
B:
	if g == 0 {
		p = O
		goto C
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aE
C:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[36])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + aF
	Q = v & 65535
	R = 3
	S = Q << (uint(R) % 32)
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(P+S+v&65528)+8)) = bh
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(R) {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	T = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto D
	}
	h = T
E:
	if h == 0 {
		q = T
		goto F
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	q = aH
F:
	if q == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[37])))
	if int32(uint32(w)>>16) != q {
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	U = c + aI
	V = w & 65535
	W = 3
	X = V << (uint(W) % 32)
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(U+X+w&65528)+8)) = bj
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(W) {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	m.G0 = b + 2400
	return
n:
	if Y == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	an = Fn10003(m, b+240)
	a = m.M
	if an == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = base.I32_trunc_sat_f64_u(i)
	goto q
f:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	Fn9166(m, b+2384, b+224, 221424, b+208, 2981544, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn9166(m, b+2384, b+192, 261336, b+176, 2981616, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
v:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = aw
	goto w
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn9166(m, b+2384, b+160, 261352, b+144, 2981688, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto x
y:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = aB
	goto z
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn9166(m, b+2384, b+80, 261368, b+64, 2981760, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
A:
	g = base.I32_trunc_sat_f64_u(bg)
	goto B
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn9166(m, b+2384, b+48, 221424, b+32, 2981832, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto l
D:
	h = base.I32_trunc_sat_f64_u(bi)
	goto E
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9166(m, b+2384, b+16, 261352, b, 2981904, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, H, I, h, d, J, K, L, l, g, N, O, n int32
	var P, Q, R, S, o, i, T, p, U, V, W, X, q, e, Y, Z int32
	var r, aa, ab, ac, s, f, ad, t, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, u, as, at int64
	var au, v, w, av, aw, ax, ay, j, az, aA, aB, aC, aD, aE, aF, x int64
	var aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT int64
	var aU, aV, aW, z, aX, aY, aZ int64
	var a0, a1, a2, A, a3, B, a4, a5, C, a6, a7, a8, D, a9, ba, bb float64
	E = m.G0
	b = E - 2688
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn10157(m, b+560, b+336, 183536, 4832520)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	Fn5675(m, b+2672, l1, b+320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = a0
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn10157(m, b+2672, b+304, 621792, 4642224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn2992(m, b+2656, l1, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	l = 5
	Fn9120(m, b+448, l)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = h + base.I32_trunc_sat_f64_u(A)
	N = 49922
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(N)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = a2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	if n != 0 {
		goto c
	}
	P = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(P)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	Fn9394(m, b+2640, b+256, 2378112, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	B = a3
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Fn3499(m, b+2672, l1, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a4
	Fn9120(m, b+528, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn9876(m, b+2672, b+208, b+192, b+176, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	o = 2
	Fn9120(m, b+512, o)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = h + base.I32_trunc_sat_f64_u(C)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if p != 0 {
		goto e
	}
	U = Fn10115(m, 642144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(U)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	Fn9394(m, b+2672, b+144, 2395464, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a6
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn9120(m, b+480, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	Fn9876(m, b+2672, b+112, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	q = 5
	Fn9120(m, b+464, q)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = h + base.I32_trunc_sat_f64_u(D)
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = a8
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if r != 0 {
		goto g
	}
	aa = Fn10115(m, 642176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9394(m, b+2672, b+48, 2395536, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	s = 5
	Fn9120(m, l0, s)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = h + base.I32_trunc_sat_f64_u(ba)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bb
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(av)
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if t != 0 {
		goto i
	}
	ae = Fn10115(m, 642232)
	a = m.M
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ae)
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9394(m, b+2672, b+16, 2395608, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	B = A
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto j
}
func Fn5716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, R, i, S, j, l, T, U, V, W, X, Y int32
	var Z, aa, ab, p, n, q, d, r, ac, ad, s, ae, o, af, ag, ah int32
	var t, ai, aj, ak, k, al, am int32
	var c, an, ao, u, ap, aq, v, w, x, f, ar, as, at, y, z, au int64
	var A, av, aw, ax, ay, az, g, aA, aB, aC, aD, h, B, C, aE, aF int64
	var aG, aH, aI, D, E, aJ, F, aK, aL, aM, aN, aO, aP, aQ, G, H int64
	var I, e, aR, aS, aT, aU, aV, aW, J int64
	var aX, aY, aZ, K, L, a0 float64
	_ = Q
	N = m.G0
	b = N - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+608)) < 131073 {
		goto i
	}
	Fn8678(m, b+608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	i = Fn10114(m, l1, 1)
	a = m.M
	S = Fn10113(m, R+8494, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	l = i + j
	T = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_convert_i32_u(S)
	Fn10056(m, i)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	Fn10157(m, b+576, b+272, 111736, 5112744)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if u == 0 {
		goto b
	}
	if u != 7 {
		goto k
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto b
	}
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn10157(m, b+464, b+256, 111736, 5112816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = Fn10113(m, X+8495, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(Y)
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn883(m, b+544, b+240, Z, b+224, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	A = z & 4294967295
	if A == 72 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn9115(m, b+512, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn10116(m, b+160)
	a = m.M
l:
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+576))
	p = base.I32_trunc_sat_f64_u(aY)
	n = j + p
	q = b + 336
	d = W
m:
	if A != 72 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r <= d {
		goto c
	}
	if uint32(r) <= uint32(d) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ac) <= uint32(d) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+ad+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	if base.I32_wrap_i64(E) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(p)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn9424(m, b+480, b+96, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	k = d + 1
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	if az&4294967167 != 67 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(q))) = H
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = G
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4672772685443366912
	Fn10143(m, b+448, 3, b+320)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn5717(m, b+400, b+64, i, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		d = k
		goto m
	}
a:
	return
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2656
	return
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	goto e
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aG != 0 {
		goto r
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto b
	}
r:
	Fn10117(m)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn9116(m, b+400, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9207(m, b+400, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	o = j + base.I32_trunc_sat_f64_u(aZ)
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(af) < 3 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ag) <= 2 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+ah)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(C+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		k = d
		goto f
	}
	goto c
o:
	if g&4398046511104 != 0 {
		s = b + 400
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	goto h
s:
	if h&4398046511104 != 0 {
		t = b + 368
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
t:
	if C == 0 {
		k = d
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	ai = Fn10003(m, b+128)
	a = m.M
	if ai == 0 {
		k = d
		goto f
	}
	goto c
q:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn9072(m, b+400, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, ae, af, i, z, q, A, c int32
	var B, ag, ah, C, ai, aj, r, ak, al, am, D, an, j, ao, ap, aq int32
	var ar, k, as, E int32
	var d, at, au, av, aw, ax, ay, F, G, az, aA, H, aB, aC, aD, aE int64
	var I, J, aF, aG, aH, aI, aJ, g, e, aK, s, K, aL, aM, t, aN int64
	var aO, u, f, L, N, aP, aQ, h, aR, O, aS, aT, aU, aV, P, Q int64
	var R, S, aW, aX, aY, aZ, a0, a1, a2, a3, a4, v, a5, a6, a7, l int64
	var a8, a9, ba, bb, n, bc, T, bd, w, x, be, U, V, o, bf, bg float64
	var bh, y, bi, p float64
	W = m.G0
	b = W - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+496)) < 131073 {
		goto h
	}
	Fn8678(m, b+496)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn10157(m, b+464, b+256, 183536, 5327880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn5769(m, b+480, l1, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn10157(m, b+2544, b+224, 368, 5327952)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn10157(m, b+2544, b+208, 430584, 5328024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	if base.I32_wrap_i64(H) != 7 {
		goto i
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = aC
	p = a9
j:
	if l&-129 != 67 {
		goto l
	}
	k = -32
m:
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if as != base.I32_trunc_sat_f64_u(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = 0
n:
	E = k + 4
	if E != 0 {
		k = E
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2560
	return
a:
	return
i:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn10157(m, b+432, b+192, 430584, 5328096)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	ba = *(*float64)(unsafe.Add(a, uint32(b)+432))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if J == 72 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9115(m, b+416, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn10116(m, b+160)
	a = m.M
o:
	af = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	z = base.I32_trunc_sat_f64_u(ba)
	q = i + z
	A = b + 288
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	c = af
	g = aJ
	n = bb
p:
	if J != 72 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B <= c {
		goto c
	}
	if uint32(B) <= uint32(c) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ag) <= uint32(c) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+ah+c<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	t = 1
	w = base.F64_reinterpret_i64(e)
k:
	j = c + 1
	h = t
	o = w
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn10157(m, b+2544, b+80, 111688, 5328168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	O = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = bf
	if O&4294967167 != 67 {
		goto s
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
t:
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	*(*int64)(unsafe.Add(a, uint32(A))) = P
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	Fn10143(m, b+368, 3, b+272)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if g&4294967167 != 67 {
		goto u
	}
	if S&4294967167 != 67 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn10122(m, b+2544, b+16, b)
	a = m.M
v:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	v = a4
	y = bh
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = y
	c = j
	g = v
	n = y
	goto p
c:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if a5 != 0 {
		goto x
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		l = g
		p = n
		goto j
	}
x:
	Fn10117(m)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn9116(m, b+2544, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = g
	p = n
	goto j
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	Fn9207(m, b+2544, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	x = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	be = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = i + base.I32_trunc_sat_f64_u(be)
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ak) < 3 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(al) <= 2 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+am)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(N+-1) {
		goto z
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+336))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		j = c
		h = u
		o = x
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(z)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn9424(m, b+2544, b+96, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	t = aM
	w = bd
	goto k
r:
	if e&4398046511104 == 0 {
		goto A
	}
	C = b + 2544
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	s = aK
	T = bc
B:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		w = T
		goto k
	}
	goto b
A:
	s = int64(uint64(e)>>43) & 255
	T = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto B
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	goto g
y:
	if f&4398046511104 != 0 {
		D = b + 336
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
z:
	if N == 0 {
		j = c
		h = u
		o = x
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	an = Fn10003(m, b+128)
	a = m.M
	if an != 0 {
		goto c
	}
	j = c
	h = u
	o = x
	goto d
s:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Fn9072(m, b+320, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn9559(m, b+2544, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto v
u:
	if g != 1 {
		goto e
	}
	if S != 1 {
		goto e
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+368))
	v = 1
	y = base.F64_add(n, bg)
	goto w
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, g, S, l, T, U, V, W, h, e, n, o, f int32
	var i, X, d, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, j int32
	var aj, ak, q, al, am, an, ao, ap, aq, ar int32
	var c, r, as, at, k, au, av, aw, s, t, ax, ay, az, aA, aB, u int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, v, w, aK, aL, x, y, z, A int64
	var B, aM, aN, C, aO, aP, aQ, aR, aS, aT, D, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, E, F, a5, a6, G, a7, a8, a9, ba int64
	var bb, bc, H, I, bd, be, J, K, bf, bg, L, bh, N, O float64
	P = m.G0
	b = P - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+608)) < 131073 {
		goto e
	}
	Fn8678(m, b+608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	g = Fn10114(m, l1, 2)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if r == c {
		goto f
	}
	if r != 7 {
		goto l
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto f
	}
l:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	Fn10157(m, b+576, b+360, 704192, 5385984)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	if k == 0 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+592))
	l = base.I32_trunc_sat_f64_u(bc)
	if k != 7 {
		goto m
	}
	if l == 0 {
		goto b
	}
m:
	if base.I32_wrap_i64(k) != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T+l)))
	I = base.F64_convert_i32_u(U)
o:
	if base.F64_eq(I, float64(0)) != 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = h + g
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	o = h + n
	t = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1120)))
	bd = *(*float64)(unsafe.Add(a, uint32(o)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	f = b + 464
	i = b + 328
	X = m.G0
	d = X - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto p
	}
	if p != 33 {
		goto q
	}
	ay = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	Fn8721(m, d+32, d+16)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	Fn8779(m, f, d)
	a = m.M
h:
	m.G0 = d + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(u+-1) {
		goto r
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+464))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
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
c:
	m.G0 = b + 2656
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
s:
	if base.I32_wrap_i64(s) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto g
	}
	goto b
n:
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	Fn9872(m, b+560, b+344)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+560))
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if s != 1 {
		goto s
	}
	I = H
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(be))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	Fn9120(m, b+512, 4)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn10157(m, b+496, b+296, 376, 5386056)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn9306(m, b+448, b+280, b+264)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2251799813685248
	v = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	Fn9895(m, b+544, b+248, b+232, b+216, 0, b+440)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bf
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto t
	}
	Fn10056(m, g)
	a = m.M
t:
	y = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn8869(m, b+448, b+200, b+184, b+168)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+448))
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bg
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto u
	}
	Fn10056(m, g)
	a = m.M
u:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn10157(m, b+528, b+152, 217536, 5386128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn10113(m, ah+8563, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	L = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = L
	Fn9120(m, b+480, 2)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = h + base.I32_trunc_sat_f64_u(bh)
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = L
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ak)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if q != 0 {
		goto v
	}
	al = Fn10115(m, 704344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_u(al)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn9394(m, b+448, b+136, 2464656, b+120)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
w:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn9870(m, b+448, b+104, b+88, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	Fn10157(m, b+448, b+56, 609056, 5386848)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	Fn9881(m, b+376, b+40, b+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if 1 < uint64(G+-1) {
		goto x
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+376))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
r:
	if u == 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	ab = Fn10003(m, b+312)
	a = m.M
	if ab == 0 {
		goto j
	}
	goto i
v:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto w
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto c
x:
	if G == 0 {
		goto k
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	aq = Fn10003(m, b+8)
	a = m.M
	if aq == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, o, T, U, V, p, W, X, h int32
	var q, r, Y, s, t, d, Z, aa, ab, u, ac, ad, f, i, ae, e int32
	var v, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, w, x, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, j int64
	var aA, aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, y, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, A, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, B, C, D, E, a4, l, F, G, a5, a6, a7, a8, a9, ba int64
	var H int64
	var bb, bc, n, I, bd, be, bf, g, bg, J, K float64
	L = m.G0
	b = L - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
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
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = 4676852973094043648
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	Fn5859(m, b+2640, l1, b+360, b+344)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	Fn10157(m, b+2640, b+328, 128032, 4819416)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if R == 5 {
		j = c
		n = float64(0)
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	o = S + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	bb = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bb
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	Fn10157(m, b+512, b+312, 128032, 4819488)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn9900(m, b+2640, b+296, b+280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	j = az
	n = bc
j:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	if base.I32_wrap_i64(j) != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	Fn10157(m, b+2640, b+264, 592328, 4819560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4693743808158892032
	if k == 1 {
		goto b
	}
	p = base.I32_wrap_i64(k)
	if p&-129 == 67 {
		goto l
	}
	if p != 195 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) != 639888 {
		goto b
	}
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2656
	return
a:
	return
c:
	Fn10017(m, 42, 243456)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn10157(m, b+2640, b+216, 128032, 4819632)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(h+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bd
	r = h + q
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	be = *(*float64)(unsafe.Add(a, uint32(r)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = be
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+2640, b+200, 128032, 4819704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	s = 5
	Fn9120(m, b+480, s)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+480))
	t = base.I32_trunc_sat_f64_u(g)
	d = h + t
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aM)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Z)
	aa = 49927
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aa)
	ab = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ab)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693743808158892032
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	if u != 0 {
		goto m
	}
	ac = Fn10115(m, 640064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	Fn9394(m, b+2640, b+184, 2394456, b+168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	f = b + 384
	i = b + 152
	ae = m.G0
	e = ae - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 6 {
		goto o
	}
	if v != 33 {
		goto p
	}
	aS = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aT
	Fn8721(m, e+32, e+16)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aV
	Fn8779(m, f, e)
	a = m.M
g:
	m.G0 = e + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(A+-1) {
		goto q
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
	goto c
l:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	W = Fn10130(m, b+248, b+232)
	a = m.M
	if W != 0 {
		goto f
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*float64)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(bg))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ah)>>4) & 1)
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+464, 4)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	Fn10157(m, b+448, b+120, 376, 4819776)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn9306(m, b+2640, b+104, b+88)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	C = B + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto r
	}
	D = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(D) {
		goto s
	}
	E = D
t:
	l = E
i:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn9895(m, b+432, b+72, b+56, b+40, 1, b+376)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn5864(m, b+2640, l1, b+24, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
q:
	if A == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	ai = Fn10003(m, b+136)
	a = m.M
	if ai == 0 {
		goto c
	}
	goto h
d:
	l = B<<43 | base.I64_extend_i32_u(t) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
u:
	a4 = Fn9997(m, g)
	a = m.M
	l = a4
	goto i
s:
	E = 9221120237041090560
	goto t
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, c, N, O, g, P, Q, R, S, T, U, h int32
	var V, W, X, i, f, Y, k, Z, aa, ab, ac, l, ad int32
	var d, n, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, o int64
	var p, q, ar, r, s, t, as, at, au, u, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, v, w, j, e, aH, x, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, y, z, aQ, aR int64
	var aS, A, aT, aU, aV, B, aW, C, D, E, aX, aY, F, G, aZ, H float64
	var a0 float64
	I = m.G0
	b = I - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	c = L + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aS = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	N = Fn10129(m, b+368, 450568, 1)
	a = m.M
	if N != 0 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	O = Fn10129(m, b+352, 56016, 1)
	a = m.M
	if O == 0 {
		goto k
	}
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(g)
	Fn5922(m, b+544, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g&127 != 67 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if ah&4294967167 != 67 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn10122(m, b+528, b+304, b+288)
	a = m.M
e:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aU
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto m
	}
	Fn10056(m, l1)
	a = m.M
m:
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147666698207232
	Fn10056(m, l1)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2656
	return
a:
	return
k:
	aV = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aV
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn10157(m, b+560, b+272, 569672, 4489440)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = B
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aW = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aW
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	Fn9870(m, b+464, b+256, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(u+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(i) & 255
	G = *(*float64)(unsafe.Add(a, uint32(c)+424))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if j&127 != 67 {
		goto o
	}
	f = -32
p:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if Y != base.I32_trunc_sat_f64_u(G) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = 0
q:
	k = f + 4
	if k != 0 {
		f = k
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9068(m, b+528, b+128, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i&255 == 4 {
		goto r
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if x&4294967295 != 4 {
		goto s
	}
r:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn9070(m, b+512, 2, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
t:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	z = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn5923(m, l0, l1, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn9559(m, b+528, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
l:
	if g != 1 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if am != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	aT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(A, aT)
	goto e
g:
	E = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = E
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(h)
	Fn5922(m, b+480, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h&127 != 67 {
		goto u
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ax&4294967167 != 67 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn10122(m, b+448, b+160, b+144)
	a = m.M
v:
	aY = *(*float64)(unsafe.Add(a, uint32(b)+448))
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aY
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
n:
	if u == 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	U = Fn10003(m, b+208)
	a = m.M
	if U == 0 {
		goto h
	}
	goto g
c:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	Fn9559(m, b+448, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto v
u:
	if h != 1 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aC != 1 {
		goto c
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(W)
	aX = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(E, aX)
	goto i
s:
	if i&255 == 1 {
		H = F
		goto w
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn9067(m, b+448, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	H = aZ
w:
	if x == 1 {
		l = b + 528
		goto x
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn9067(m, b+400, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = b + 400
x:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	a0 = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_mul(H, a0)
	goto t
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, t, c, d, aj, e, o, ak, u, v, w, al, am int32
	var x, f, an, g, p, ao, y, z, A, ap, aq, B, h, ar, i, q int32
	var as, C, D, E, at, au, F, j, av, k, r, aw, G, H, I, ax int32
	var ay, az, J, l, aA, n, s, aB, K, L, N, aC, aD, aE int32
	var O, aF, aG, aH, aI, P, Q, R, S, aJ, aK, aL, aM, aN, aO, T int64
	var U, V, W, aP, aQ, aR, aS, aT, aU, X, Y, Z, aa, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, ab, ac, ad, ae, bf, bg, bh, bi, af int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs float64
	ag = m.G0
	b = ag - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto h
	}
	d = t
i:
	if d == 0 {
		e = t
		goto j
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aj
j:
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[46])))
	if int32(uint32(o)>>16) != e {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + ak
	v = o & 65535
	w = v << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	bk = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bk
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	R = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn9870(m, b+400, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto l
	}
	f = x
m:
	if f == 0 {
		g = x
		goto n
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = an
n:
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != g {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + ao
	z = p & 65535
	A = z << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	bm = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
o:
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	V = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn9870(m, b+400, b+240, b+224, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ar
r:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[48])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + as
	D = q & 65535
	E = D << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	bo = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bo
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	Fn9870(m, b+400, b+176, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto t
	}
	j = F
u:
	if j == 0 {
		k = F
		goto v
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = av
v:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[49])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aw
	H = r & 65535
	I = H << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	bq = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bq
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn10157(m, b+416, b+112, 3152, 3930432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn9870(m, b+400, b+96, b+80, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto x
	}
	l = J
y:
	if l == 0 {
		n = J
		goto z
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aA
z:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[50])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aB
	L = s & 65535
	N = L << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bs = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bs
A:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
C:
	m.G0 = b + 2496
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(bj)
	goto i
c:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn9162(m, b+400, b+320, 444056, 3930144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(bl)
	goto m
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn9162(m, b+400, b+256, 444072, 3930216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(bn)
	goto q
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	Fn9162(m, b+400, b+192, 444056, 3930288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(bp)
	goto u
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	Fn9162(m, b+400, b+128, 443768, 3930360)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(br)
	goto y
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	Fn9162(m, b+400, b+48, 444056, 3930504)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto A
B:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto C
}
func Fn6842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, g, V, W, X, Y, Z, aa, h, ab, ac, ad, ae, af, ag int32
	var ah, ai, i, aj, ak, al, am, an, ao, ap, j int32
	var c, aq, ar, as, at, k, l, au, av, aw, ax, ay, az, aA, aB, n int64
	var aC, aD, aE, aF, aG, aH, aI, o, aJ, aK, aL, p, aM, aN, aO, aP int64
	var aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3 int64
	var a4, f, a5, a6, a7, a8, a9, r, ba, bb, bc, s, t, bd, be, bf int64
	var bg int64
	var bh, u, v, bi, bj, d, w, bk, bl, x, y, bm, bn, z, A, bo float64
	var B, C float64
	D = m.G0
	b = D - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	Fn10157(m, b+400, b+336, 458448, 4109712)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if H != 72 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(bh))))
	v = base.F64_convert_i32_u(J)
i:
	if base.F64_gt(v, float64(0)) == 0 {
		goto e
	}
j:
	d = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = d
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 0 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn10157(m, b+2480, b+208, 458488, 4109856)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	if base.I32_wrap_i64(o) != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+368))
	X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(bk))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = p
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aM != p {
		goto o
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = base.F64_gt(bl, float64(0))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(h)
l:
	e = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	if 1 < uint64(e+-1) {
		goto q
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+384))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
f:
	f = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	if 1 < uint64(f+-1) {
		goto r
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto c
	}
g:
	m.G0 = b + 2496
	return
a:
	return
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn10157(m, b+384, b+272, 458464, 4109784)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if P != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+384))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(bi))))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(R)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aC != n {
		goto u
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = base.F64_gt(bj, float64(0))
v:
	d = base.F64_convert_i32_u(g)
	goto k
w:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	L = Fn10149(m, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 1 {
		goto j
	}
	goto e
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn9872(m, b+2480, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = l
	if k != l {
		goto w
	}
	v = u
	goto i
s:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	Fn9872(m, b+368, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto t
u:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	T = Fn10149(m, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = base.B2i32(T == 1)
	goto v
m:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn9872(m, l0, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Z = Fn10149(m, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = base.B2i32(Z == 1)
	goto p
b:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn10157(m, b+2480, b+128, 458512, 4109928)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*float64)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(bm))))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(af)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if a0 != q {
		goto z
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = base.F64_gt(bn, float64(0))
A:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(i)
	goto f
q:
	if e == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	ab = Fn10003(m, b+144)
	a = m.M
	if ab != 0 {
		goto f
	}
	goto b
x:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn9872(m, b+352, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto y
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	ah = Fn10149(m, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = base.B2i32(ah == 1)
	goto A
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn10157(m, b+2480, b+48, 458528, 4110000)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	if base.I32_wrap_i64(r) != 72 {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+352))
	am = *(*int32)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(bo))))
	C = base.F64_convert_i32_u(am)
C:
	j = base.F64_gt(C, float64(0))
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	goto g
r:
	if f == 0 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	aj = Fn10003(m, b+64)
	a = m.M
	if aj != 0 {
		goto g
	}
	goto c
E:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	ao = Fn10149(m, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = base.B2i32(ao == 1)
	goto D
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn9872(m, b+2480, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = t
	if s != t {
		goto E
	}
	C = B
	goto C
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, d, f, H, I, o, J, K, p, L, N, O, P int32
	var Q, R, S, T, U, i, V, W, q, X, r, s, g, Y, Z, t int32
	var aa, ab, u, e, ac, ad, v, ae, af, ag int32
	var c, w, ah, ai, aj, x, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF, z, A, j int64
	var aG, aH, aI, B, aJ, aK, aL, h, aM, k, C, aN, aO, aP, aQ, aR int64
	var D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, l, ba, n, bb, bc float64
	E = m.G0
	b = E - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(d+H)))
	o = d + I
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1120)))
	a5 = *(*float64)(unsafe.Add(a, uint32(o)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	Fn10157(m, b+672, b+304, 487464, 4721064)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	p = d + K
	a6 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a6
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aj
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	Fn10157(m, b+624, b+288, 127048, 4721136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	Fn10157(m, b+608, b+272, 622128, 4721208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn9886(m, b+592, b+256, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar&4294967167 != 67 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
e:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a7
	y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn10157(m, b+544, b+208, 622144, 4721280)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	Fn1990(m, b+528, S, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aB&4294967167 != 67 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4693655572350763008
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4693655709789716480
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4687006138342834176
	Fn10143(m, b+432, 5, b+352)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = Fn10106(m, 0, 2)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a9
	B = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn10157(m, b+480, b+160, 622144, 4721352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	Fn10157(m, b+432, b+144, 128032, 4721424)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if h == 0 {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if h != 7 {
		k = h
		n = l
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		k = h
		n = l
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(q)
	X = *(*int32)(unsafe.Add(a, uint32(d+q)))
	r = d + X
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))))
	ba = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	k = aM
	n = ba
c:
	s = 3
	Fn9120(m, b+464, s)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+464))
	g = d + base.I32_trunc_sat_f64_u(bb)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(k)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Y)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if t != 0 {
		goto i
	}
	aa = Fn10115(m, 629672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	Fn9394(m, b+432, b+128, 2382216, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn10112(m, i, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+i))) = 1
	u = 4
	Fn9120(m, b+448, u)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = d + base.I32_trunc_sat_f64_u(bc)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aI)
	ad = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ad)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693655160033902592
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if v != 0 {
		goto k
	}
	ae = Fn10115(m, 629712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn9394(m, b+432, b+80, 2382288, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9876(m, b+432, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = a4
		m.G0 = b + 2752
		return
	}
a:
	return
d:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	Fn9072(m, b+432, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9072(m, b+432, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(t)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto l
}
func Fn7487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, w, Z, aa, ab, ac, ad, x, j, y, k, z, A int32
	var d, ae, af, ag, B, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var C, as, at, au, av int32
	var g, l, aw, ax, f, D, E, F, ay, az, aA, aB, aC, aD, n, o int64
	var e, aE, p, G, aF, aG, q, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, H, I, aZ, a0, a1, a2, J int64
	var h, a3, a4, a5, a6, a7, K, a8, a9, ba, bb, bc, L, N, O, bd int64
	var be, bf, P int64
	var bg, bh, bi, Q, r, R, bj, c, s, t, u, bk, S, bl, v, bm float64
	var T, U, V, i, bn, bo, bp float64
	W = m.G0
	b = W - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+464)) < 131073 {
		goto g
	}
	Fn8678(m, b+464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l == g {
		goto h
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bg)
	if l != 7 {
		goto n
	}
	if w == 0 {
		goto h
	}
n:
	if base.I32_wrap_i64(l) != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+w)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aa)
p:
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	if base.I32_wrap_i64(f) != 4 {
		goto q
	}
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn9070(m, b+2528, 1, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	bh = *(*float64)(unsafe.Add(a, uint32(b)+432))
	r = bh
r:
	R = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ge(r, float64(0)) == 0 {
		h = f
		i = R
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(bj)
	k = j + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = f
	s = r
	u = R
	n = o
	c = s
	t = u
s:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = c
	if z != 72 {
		goto t
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	d = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(d) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ae) <= uint32(d) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(af) <= uint32(d) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ag+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	q = 1
	v = base.F64_reinterpret_i64(e)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = v
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if al != 72 {
		goto w
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+400))
	am = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bm))))
	U = base.F64_convert_i32_u(am)
x:
	if base.F64_gt(U, float64(0)) == 0 {
		goto l
	}
	h = n
	i = t
c:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	if h != 1 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if a3 != 1 {
		goto m
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(bn, bo) != 0 {
		goto e
	}
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2544
	return
a:
	return
y:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bp))
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn9083(m, b+2528, b+64, b+48, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
h:
	Fn10017(m, 42, 96968)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn9872(m, b+432, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	if f == 1 {
		x = b + 416
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn9067(m, b+2528, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = b + 2528
A:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	bi = *(*float64)(unsafe.Add(a, uint32(x)))
	Q = base.F64_add(bi, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Q
	r = Q
	goto r
B:
	h = J
	i = c
	goto c
t:
	if z&-129 != 67 {
		goto C
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9060(m, b+2528, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	goto d
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto D
	}
	A = 0
E:
	d = A
	goto u
D:
	A = -1
	goto E
j:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn9878(m, b+400, b+192, b+176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	Fn9424(m, b+2528, b+160, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	q = aG
	v = bl
	goto k
v:
	if e&4398046511104 == 0 {
		goto F
	}
	B = b + 2528
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	p = aE
	S = bk
G:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		v = S
		goto k
	}
	goto b
F:
	p = int64(uint64(e)>>43) & 255
	S = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto G
C:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	Fn9878(m, b+2528, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	goto d
l:
	J = 1
	V = base.F64_add(c, float64(-1))
	if base.F64_ge(V, float64(0)) != 0 {
		o = J
		s = V
		u = c
		n = o
		c = s
		t = u
		goto s
	}
	goto B
H:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	ao = Fn10149(m, b+128, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 1 {
		h = n
		i = t
		goto c
	}
	goto l
w:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	Fn9872(m, b+2528, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 0
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = I
	if H != I {
		goto H
	}
	U = T
	goto x
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	C = base.I32_wrap_i64(K)
	if C == 72 {
		goto z
	}
	if C == 0 {
		goto y
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9166(m, b+2528, b+16, 352, b, 3768864, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	aq = Fn10149(m, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto f
	}
	goto e
	goto e
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, V, W, k, d, l, e, f, X, n int32
	var Y, o, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, p, aj, ak, g int32
	var h, q, al, am, an, ao int32
	var c, r, ap, aq, s, ar, as, t, u, at, au, av, aw, ax, ay, v int64
	var az, w, aA, x, aB, aC, aD, aE, aF, y, aG, aH, aI, aJ, z, aK int64
	var aL, aM, aN, i, aO, aP, aQ, aR, A, aS, aT, aU, aV, aW, aX, aY int64
	var B, aZ, a0, a1, a2, a3, a4, a5, C, a6, a7, a8, a9, ba, bb, bc int64
	var bd int64
	var be, D, E, F, G, bf, bg, H, I, bh, J, bi, K, bj, j, bk float64
	var L, N, bl, O float64
	P = m.G0
	b = P - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+608)) < 131073 {
		goto e
	}
	Fn8678(m, b+608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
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
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if r != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(be))))
	D = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = D
	F = D
j:
	if base.F64_eq(F, float64(0)) != 0 {
		goto f
	}
g:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	Fn9885(m, b+2656, b+368, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	e = Fn10049(m, l, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn10109(m, e, k, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(e)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Fn9100(m, b+576, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	n = d + l1
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = d + Y
	bf = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bf
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	Fn10157(m, b+2656, b+304, 569624, 4492608)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bg
	x = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	Fn9870(m, b+432, b+288, b+272, b+256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(y+-1) {
		goto k
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+432))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto c
	}
l:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ad = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bh))))
	J = base.F64_convert_i32_s(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = J
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = J
m:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	if r != 72 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bi))))
	j = base.F64_convert_i32_u(ae)
	i = 1
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i
	if i != 1 {
		goto p
	}
	if base.F64_lt(K, j) != 0 {
		goto h
	}
q:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
d:
	m.G0 = b + 2672
	return
a:
	return
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn7678(m, l0, l1, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
r:
	if base.I32_wrap_i64(s) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto g
	}
	goto f
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	Fn9872(m, b+592, b+384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if s != 1 {
		goto r
	}
	F = E
	goto j
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn7678(m, l0, l1, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
k:
	if y == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	ab = Fn10003(m, b+240)
	a = m.M
	if ab != 0 {
		goto l
	}
	goto c
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn9872(m, b+2656, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	j = bj
	i = aN
	goto o
h:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	p = d + ai
	bk = *(*float64)(unsafe.Add(a, uint32(p)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = G
	A = int64(*(*uint8)(unsafe.Add(a, uint32(p)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn10157(m, b+512, b+176, 569648, 4492680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn9885(m, b+496, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = Fn10049(m, l, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	Fn10109(m, g, q, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn9100(m, b+480, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn9870(m, b+400, b+96, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(C+-1) {
		goto s
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+400))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bl = *(*float64)(unsafe.Add(a, uint32(b)+560))
	O = base.F64_add(bl, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = O
	K = O
	goto m
p:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	ag = Fn10149(m, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto q
	}
	goto h
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Fn7678(m, l0, l1, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
s:
	if C == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	an = Fn10003(m, b+48)
	a = m.M
	if an != 0 {
		goto t
	}
	goto b
	goto b
}
func Fn7917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, A, c, e, ai, f, p, aj, B, C, D, ak, al int32
	var E, g, am, h, q, an, F, G, H, ao, ap, I, i, aq, j, r int32
	var ar, J, K, L, as, at, au, av, N, k, aw, l, s, ax, O, P int32
	var Q, ay, az, R, n, aA, o, t, aB, S, T, U, aC, aD, aE int32
	var d, aF, aG, aH, aI, V, W, aJ, aK, aL, aM, aN, aO, u, v, X int64
	var Y, aP, aQ, aR, aS, aT, aU, aV, aW, Z, aa, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, w, x, ab, ac, a7, a8, a9, ba, bb, bc, y int64
	var z, ad, ae, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq float64
	af = m.G0
	b = af - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto i
	}
	e = A
j:
	if e == 0 {
		f = A
		goto k
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ai
k:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + aj
	C = p & 65535
	D = C << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	bi = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bi
l:
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn9881(m, b+448, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto m
	}
	g = E
n:
	if g == 0 {
		h = E
		goto o
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = am
o:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + an
	G = q & 65535
	H = G << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	bk = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bk
p:
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	X = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Fn9870(m, b+384, b+256, b+240, b+224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	I = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto q
	}
	i = I
r:
	if i == 0 {
		j = I
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aq
s:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[55])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + ar
	K = r & 65535
	L = K << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	bm = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bm
t:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn9881(m, b+400, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if au == 0 {
		goto u
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	Fn9166(m, b+384, b+160, 127912, b+144, 3514272, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto v
	}
	k = N
w:
	if k == 0 {
		l = N
		goto x
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
x:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[56])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + ax
	P = s & 65535
	Q = P << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	bo = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bo
y:
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	ab = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto z
	}
	n = R
A:
	if n == 0 {
		o = R
		goto B
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
B:
	if o == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[57])))
	if int32(uint32(t)>>16) != o {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aB
	T = t & 65535
	U = T << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bq = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bq
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	ad = 4682276314198048768
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bh)
	goto j
c:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn9162(m, b+384, b+320, 244960, 3514056)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bj)
	goto n
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn9162(m, b+384, b+272, 268080, 3514128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bl)
	goto r
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	Fn9162(m, b+384, b+208, 306640, 3514200)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = base.I32_trunc_sat_f64_u(bn)
	goto w
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn9162(m, b+384, b+128, 268080, 3514344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(bp)
	goto A
g:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn9162(m, b+384, b+64, 245008, 3514416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, g, d, R, e, c, S, p, h, T, q, U int32
	var V, W, X, Y, Z, aa, ab, ac, r, s, ad, t, u, ae, v, w int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var f, x, ap, aq, ar, y, z, as, at, au, av, A, aw, i, ax, ay int64
	var az, aA, aB, aC, aD, aE, B, aF, aG, aH, C, j, aI, D, E, k int64
	var aJ, F, G, l, aK, H, I, n, aL, aM, aN, J, o, aO, aP, aQ int64
	var K, aR, aS, aT, aU, aV, aW, L int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5 float64
	_ = Q
	N = m.G0
	b = N - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	d = Fn10114(m, l1, 5)
	a = m.M
	R = Fn10113(m, g+4762, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	S = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(R)
	Fn10056(m, d)
	a = m.M
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = e + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if q != 0 {
		goto c
	}
	U = Fn10115(m, 538056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(U)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn9394(m, b+592, b+368, 2328000, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn9304(m, b+592, b+336, b+320, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	if base.I32_wrap_i64(A) == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn9166(m, b+480, b+288, 538080, b+272, 4471512, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	Y = Fn10113(m, g+4767, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto f
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn9166(m, b+592, b+256, 538104, b+240, 4471728, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, g+4766, d)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ab)
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn9166(m, b+480, b+224, 538136, b+208, 4471944, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(r)
	s = e + r
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3840)))
	aY = *(*float64)(unsafe.Add(a, uint32(s)+3832))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn9881(m, b+480, b+192, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aZ
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(t)
	u = e + t
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+3856)))
	a0 = *(*float64)(unsafe.Add(a, uint32(u)+3848))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9881(m, b+480, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a1
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(v)
	w = e + v
	G = int64(*(*uint8)(unsafe.Add(a, uint32(w)+3424)))
	a2 = *(*float64)(unsafe.Add(a, uint32(w)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn9881(m, b+480, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a3
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn9881(m, b+480, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	ah = Fn10113(m, g+4764, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ah)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn9870(m, b+480, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a5
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	aj = Fn10113(m, g+4765, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ak == 0 {
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+528, b+16, 538080, b, 4472448, 1)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		m.G0 = b + 2656
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto d
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, e, q, f, h, K, r, L, N, O, P, Q, R int32
	var S, T, c, s, t, U, i, V, W, o, X, Y, Z, aa, ab, ac int32
	var ad, u, g, v, ae, af, ag, ah, ai, aj, ak int32
	var d, w, al, am, an, x, y, ao, ap, aq, ar, p, j, k, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, z, l, aC, A, B, n, C, D int64
	var aD, aE, aF, aG, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP, F, aQ int64
	var aR, aS, aT, aU, aV, aW, G int64
	var aX, aY, aZ, a0, a1, a2, a3 float64
	H = m.G0
	b = H - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	e = Fn10114(m, l1, 7)
	a = m.M
	q = 2
	Fn9120(m, b+576, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = f + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	if r != 0 {
		goto c
	}
	L = Fn10115(m, 587448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(L)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	Fn9394(m, b+592, b+352, 2344056, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	y = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	Fn9304(m, b+592, b+320, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	if base.I32_wrap_i64(j) == 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	Fn9166(m, b+544, b+272, 97168, b+256, 4518024, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if Q == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	Fn9166(m, b+528, b+240, 585576, b+224, 4518096, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if S == 0 {
		goto g
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn9166(m, b+432, b+208, 6328, b+192, 4518168, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	c = f + e
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(s)
	t = f + s
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+944)))
	aY = *(*float64)(unsafe.Add(a, uint32(t)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn9881(m, b+432, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aZ
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4622382067542392832
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4620693217682128896
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4613937818241073152
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	B = 4693293558147317760
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn9329(m, b+432, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a0
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	X = Fn10113(m, o+5092, e)
	a = m.M
	Y = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(X)
	Fn10056(m, e)
	a = m.M
	Z = Fn10113(m, o+5093, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == W {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9166(m, b+592, b+112, 97168, b+96, 4518744, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn10113(m, o+5097, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ac)
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9166(m, b+432, b+80, 585576, b+64, 4521048, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	u = 2
	Fn9120(m, b+560, u)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = f + base.I32_trunc_sat_f64_u(a1)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a2
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aO)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a3
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aP)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if v != 0 {
		goto k
	}
	ae = Fn10115(m, 587600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn9394(m, b+432, b+48, 2344128, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+432, b+16, 6328, b, 4521120, 1)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		m.G0 = b + 2656
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto l
}
func Fn8681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, k, q, r, X, Y, Z, s, t, aa, ab, u, l, n, f int32
	var v, ac, ad, w, ae, x, af, y, z, A, ag, ah, ai, aj, ak, al int32
	var am, an, ao, B, g, C, D, h, ap, aq, ar, as, at, E, au, av int32
	var aw, F, ax, ay, i, G, j, az, aA, aB, aC, H, I, o, J, K int32
	var aD, p, aE, aF, aG, L, aH, aI int32
	var c, aJ, aK, aL, aM, N, O, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, d, P, bf, bg, bh, Q, bi, bj, bk, bl, e, R, bm int64
	var bn, bo, S, bp, T int64
	var bq, br, U, V float64
	_, _, _, _, _, _, _, _ = Z, ab, ac, ag, ah, as, aF, aG
	W = m.G0
	b = W - 6800
	m.G0 = b
	k = 33030144
	q = -1
	r = 0
j:
	if q == 1 {
		A = r
		goto c
	}
	if uint32(k) <= uint32(b+656) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	Z = 0
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	t = s + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	if s < aa {
		x = t
		goto e
	}
	ab = 0
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	if u <= l {
		v = l
		goto k
	}
	n = l
l:
	if n != 0 {
		goto m
	}
	f = 8
n:
	if f < u {
		n = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = f
	v = f
k:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	w = Fn8674(m, ad, v*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = w
	if w != 0 {
		goto o
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 6800
	return
p:
	aF = 8
	*(*int64)(unsafe.Add(a, _consts[61])) = S
	aG = 0
	*(*float64)(unsafe.Add(a, _consts[62])) = V
	L = G + base.I32_trunc_sat_f64_u(V)
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	*(*int32)(unsafe.Add(a, _consts[64])) = base.B2i32(base.I32_wrap_i64(S) != 195)
	aI = 4
	*(*int32)(unsafe.Add(a, _consts[65])) = aH
	*(*int32)(unsafe.Add(a, _consts[66])) = L + aI
	goto f
b:
	goto p
a:
	aC = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aC == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if A != 0 {
		goto s
	}
	ag = 8
	aJ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	ah = 0
	aK = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn10157(m, b+624, b+296, 96432, 2098744)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn8680(m, b+608, b+280, b+264)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn8680(m, b+592, b+248, b+232)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT != 1 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_add(bq, br)
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn8680(m, b+560, b+184, b+168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn9933(m, b+544, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	B = 72
	g = Fn10049(m, ao, B)
	a = m.M
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	h = D + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn10109(m, g, C, b+B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn9185(m, b+496, b+56, b+40, b+24, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	U = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if uint32(k) <= uint32(b+2704) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+2704)) < 131073 {
		goto h
	}
	Fn8678(m, b+2704)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	as = 8
	*(*int64)(unsafe.Add(a, _consts[61])) = Q
	at = 0
	*(*float64)(unsafe.Add(a, _consts[62])) = U
	E = D + base.I32_trunc_sat_f64_u(U)
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[63])) = at
	*(*int32)(unsafe.Add(a, _consts[64])) = base.B2i32(base.I32_wrap_i64(Q) != 195)
	av = 4
	*(*int32)(unsafe.Add(a, _consts[65])) = au
	*(*int32)(unsafe.Add(a, _consts[66])) = E + av
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aw + -1
	goto f
e:
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	y = af + x*164 + -164
	z = b + 396
	if z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = 0
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	x = ae
	goto e
m:
	f = n << 1
	goto n
u:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	F = 0
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ax + -1
	bi = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	i = Fn10049(m, ay, 72)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	j = G + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn10109(m, i, F, b+376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	Fn9185(m, b+640, b+360, b+344, b+328, b+312)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	V = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if uint32(k) <= uint32(b+4752) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+4752)) < 131073 {
		goto b
	}
	Fn8678(m, b+4752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
g:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	Fn9558(m, b+576, b+216, b+200)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto t
q:
	H = int32(bp)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 396
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if K == 0 {
		goto i
	}
	if J == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD == J {
		goto v
	}
	p = 0
w:
	if p != 0 {
		goto x
	}
	Fn66(m, o, I)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	q = p
	r = I
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p = K
	goto w
}
func Fn9087(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var ay, P, Q, c, o, R, az, p, aA, aB, aC, aD, aE, aF, aG, aH float64
	var e float64
	var bP, aI, bQ, y, bR, S, aJ, T, bS, h, bT, bU, U, z, bV, V int32
	var aK, A, f, i, bW, aL, W, aM, aN, aO, bX, j, q, bY, bZ, b0 int32
	var X, b1, aP, Y, B, b2, b3, aQ, b4, b5, b6, b7, aR, aS, Z, C int32
	var b8, b9, aT, aU, ca, k, r, cb, cc, cd, aa, ce, aV, ab, D, cf int32
	var cg, aW, ch, ci, cj, ck, s, d, aX, ac, aY, E, aZ, a0, a1, a2 int32
	var a3, a4, F, ad, a5, a6, cl, a7, a8, a9, ba, bb, ae, bc, bd, be int32
	var cm, l, t, cn, co, cp, af, cq, bf, ag, G, cr, cs, bg, ct, cu int32
	var cv, cw, bh, bi, ah, H, cx, cy, bj, bk, cz, n, u, cA, cB, cC int32
	var ai, cD, bl, aj, I, cE, cF, bm, cG, cH, cI, cJ, v, b, bn, J int32
	var g, cK, bo, bp, bq, br, w, ak, al, bs, bt, cL, cM, cN, K, L int32
	var am, bu, an, bv, ao, ap, bw, aq, ar, cO, as, x, bx, N, by, bz int32
	var at, bA, bB, bC, bD, cP, au, bE, cQ, O, cR, av, bF, cS int32
	var aw, ax, cT, cU, bG, cV, cW, cX, cY, bH, cZ, c0, c1, bI, c2, c3 int64
	var bJ, c4, c5, c6, c7, bK, c8, c9, da, bL, db, dc, bM, dd, bN, bO int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b4, b7, cc, ch, ck, co, ct, cw, cB, cG, cJ
	ay = float64(0)
	if base.F64_eq(l1, ay) != 0 {
		e = ay
		goto a
	}
	P = base.F64_abs(l1)
	if base.F64_lt(P, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	h = base.F64_lt(l1, float64(0))
z:
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	A = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
	f = bT
h:
	i = f + A
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = base.F64_convert_i32_s(bW)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_ge(c, float64(1.073741824e+09)) != 0 {
		goto C
	}
	o = base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(c, float64(0.03125))), Q), float64(1))
	if base.F64_gt(o, float64(3.3554433e+07)) != 0 {
		goto D
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto i
	}
	W = base.I32_trunc_sat_f64_u(o)
E:
	aM = W << 2
	aN = aM + 8
	if uint32(aN) < 8193 {
		goto F
	}
	aO = 4
	bX = m.G0
	j = bX - 32
	m.G0 = j
	q = aN
j:
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	if bY != 0 {
		goto G
	}
	Fn10023(m)
	a = m.M
	goto j
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	return
y:
	bP = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == bP {
		goto H
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
k:
	bS = *(*int32)(unsafe.Add(a, uint32(aI+T)))
	h = base.B2i32(bS != 0)
	goto z
H:
	aw = base.I64_trunc_sat_f64_u(P)
	bQ = 0
	y = Fn10049(m, bQ, 4)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	S = y + bR
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = aw
	if uint64(aw) < 4294967296 {
		goto I
	}
	aJ = 2
J:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(l1, float64(0))
	if aw != 0 {
		T = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aI+y)+4)) = 0
	T = y
	goto k
I:
	aJ = 1
	goto J
A:
	bU = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = base.I64_trunc_sat_f64_u(P)
	z = Fn10049(m, bU, 4)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	V = z + bV
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ax
	if uint64(ax) < 4294967296 {
		goto K
	}
	aK = 2
L:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(l1, float64(0))
	if ax != 0 {
		A = z
		f = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U+z)+4)) = 0
	A = z
	f = U
	goto h
K:
	aK = 1
	goto L
c:
	aE = float64(0)
	switch av {
	case 0:
		e = aE
		goto a
	case 1:
		aF = aE
		goto l
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	e = base.F64_add(base.F64_convert_i32_u(s), float64(2.251799813685248e+15))
	goto a
O:
	O = ba + E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	if bI == 0 {
		av = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O + 1
	*(*int32)(unsafe.Add(a, uint32(d+O<<2+8))) = a8
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = cR
	goto c
b:
	if uint32(w) <= uint32(g) {
		goto P
	}
	L = A + g<<2 + f + 12
	am = b + 8
	bu = g
Q:
	an = bu + 1
	if uint32(w) <= uint32(an) {
		bL = 0
		goto R
	}
	da = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	bL = da << 32
R:
	db = int64(*(*uint32)(unsafe.Add(a, uint32(L+-4))))
	dc = int64(uint64(bL|db) >> (uint(base.I64_extend_i32_u(J&31)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(dc)
	bv = 4
	if w != an {
		L = L + bv
		am = am + bv
		bu = an
		goto Q
	}
P:
	ao = w - g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = 0
	if ao == ap {
		x = ap
		goto d
	}
	bw = 2
	aq = ao
	ar = v + w<<(uint(bw)%32) - g<<(uint(bw)%32) + f + 4
S:
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cO != 0 {
		goto T
	}
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if as == 0 {
		x = ap
		goto d
	}
	aq = as
	ar = ar + -4
	goto S
C:
	Fn10017(m, 45, 6704)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 45, 6472)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	R = base.F64_neg(c)
	if base.F64_le(base.F64_mul(Q, float64(32)), R) == 0 {
		goto U
	}
	if h != 0 {
		goto V
	}
	az = float64(0)
W:
	e = az
	goto a
i:
	if base.F64_gt(o, float64(0)) != 0 {
		goto X
	}
	aL = 0
Y:
	W = aL
	goto E
X:
	aL = -1
	goto Y
f:
	d = f + s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	ac = base.I32_trunc_sat_f64_u(c)
Z:
	aY = d + 8
	E = int32(uint32(ac) >> 5)
	aZ = E << 2
	if aZ == 0 {
		goto aa
	}
	base.MemoryFill(m, aY, int32(0), aZ)
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(a0+-1) < 4294967293 {
		goto ab
	}
	a1 = a0 + E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	av = a1
	goto c
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM+15)>>3))+uint32(_consts[70]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[71]))))
	Z = aR * 12
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[72])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[73])))
	if uint32(b8) <= uint32(C) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[72]))) = C + aS
	b9 = *(*int32)(unsafe.Add(a, _consts[74]))
	aT = 4
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(C)>>(uint(aT)%32))))) = uint8(aT)
	s = C
	goto f
ad:
	s = aQ
	goto f
ae:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b5
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cW = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cW) >> 20)
	b6 = *(*int32)(unsafe.Add(a, _consts[77]))
	b7 = Fn9991(m, b6, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = j + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72]))) = B + aP
	b3 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(B)>>4)))) = uint8(aO)
	aQ = B
	goto n
G:
	bZ = 0
	cT = *(*int64)(unsafe.Add(a, _consts[78]))
	cU = *(*int64)(unsafe.Add(a, _consts[79]))
	bG = cT + cU
	cV = Fn10050(m)
	a = m.M
	if bG < cV {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bG)
	a = m.M
ag:
	if !(uint32(q) < 8193) {
		b0 = Fn10052(m, q, aO)
		a = m.M
		aQ = b0
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[70]))))
	b1 = Fn10048(m, X)
	a = m.M
	if b1 == 0 {
		goto ae
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[71]))))
	Y = X * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	if uint32(b2) <= uint32(B) {
		q = aP
		goto j
	}
	goto af
ac:
	aU = 4
	ca = m.G0
	k = ca - 32
	m.G0 = k
	r = aS
o:
	cb = *(*int32)(unsafe.Add(a, _consts[69]))
	if cb != 0 {
		goto ah
	}
	Fn10023(m)
	a = m.M
	goto o
ai:
	s = aW
	goto f
aj:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = ci
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	c0 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(c0) >> 20)
	cj = *(*int32)(unsafe.Add(a, _consts[77]))
	ck = Fn9991(m, cj, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = k + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72]))) = D + aV
	cg = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(D)>>4)))) = uint8(aU)
	aW = D
	goto p
ah:
	cc = 0
	cX = *(*int64)(unsafe.Add(a, _consts[78]))
	cY = *(*int64)(unsafe.Add(a, _consts[79]))
	bH = cX + cY
	cZ = Fn10050(m)
	a = m.M
	if bH < cZ {
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bH)
	a = m.M
al:
	if !(uint32(r) < 8193) {
		cd = Fn10052(m, r, aU)
		a = m.M
		aW = cd
		goto p
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[70]))))
	ce = Fn10048(m, aa)
	a = m.M
	if ce == 0 {
		goto aj
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[71]))))
	ab = aa * 12
	D = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
	if uint32(cf) <= uint32(D) {
		r = aV
		goto o
	}
	goto ak
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto am
	}
	aX = 0
an:
	ac = aX
	goto Z
am:
	aX = -1
	goto an
ab:
	a2 = 8
	a3 = 2
	a4 = ac & 31
	F = i + a2
	ad = s + E<<(uint(a3)%32) + f + a2
	a5 = 0
	a6 = a3
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = int32(int64(cl<<(uint(a4)%32)) | int64(a5))
	a7 = 4
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	bI = int64(uint64(c1<<(uint(base.I64_extend_i32_u(a4))%64)) >> 32)
	a8 = base.I32_wrap_i64(bI)
	a9 = a6 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(a9) < uint32(ba+2) {
		F = F + a7
		ad = ad + a7
		a5 = a8
		a6 = a9
		goto ao
	}
	goto O
U:
	p = base.F64_add(base.F64_sub(Q, base.F64_floor(base.F64_mul(c, float64(-0.03125)))), float64(1))
	if base.F64_gt(p, float64(3.3554433e+07)) != 0 {
		goto ap
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto q
	}
	ae = base.I32_trunc_sat_f64_u(p)
aq:
	bc = ae << 2
	bd = bc + 8
	if uint32(bd) < 8193 {
		goto ar
	}
	be = 4
	cm = m.G0
	l = cm - 32
	m.G0 = l
	t = bd
r:
	cn = *(*int32)(unsafe.Add(a, _consts[69]))
	if cn != 0 {
		goto as
	}
	Fn10023(m)
	a = m.M
	goto r
V:
	az = float64(-1)
	goto W
ap:
	Fn10017(m, 45, 6472)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.F64_gt(p, float64(0)) != 0 {
		goto at
	}
	bb = 0
au:
	ae = bb
	goto aq
at:
	bb = -1
	goto au
g:
	b = f + v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if base.F64_lt(c, float64(1)) == 0 {
		goto s
	}
	if base.F64_gt(c, float64(-4.294967296e+09)) == 0 {
		goto s
	}
	J = base.I32_trunc_sat_f64_u(R)
av:
	g = int32(uint32(J) >> 5)
	cK = *(*int32)(unsafe.Add(a, uint32(i+g<<2)+8))
	bo = -1
	bp = cK & int32(int64(bo<<(uint(J)%32))^int64(bo))
	bq = 0
	br = base.B2i32(bp != bq)
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g == bq {
		K = br
		goto b
	}
	if bp != 0 {
		K = br
		goto b
	}
	ak = i + 8
	al = 1
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	bt = base.B2i32(bs != 0)
	if bs != 0 {
		K = bt
		goto b
	}
	if base.B2i32(uint32(g) <= uint32(al)) == 0 {
		ak = ak + 4
		al = al + 1
		goto aw
	}
	K = bt
	goto b
ar:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc+15)>>3))+uint32(_consts[70]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[71]))))
	ah = bh * 12
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
	if uint32(cx) <= uint32(H) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[72]))) = H + bi
	cy = *(*int32)(unsafe.Add(a, _consts[74]))
	bj = 4
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(H)>>(uint(bj)%32))))) = uint8(bj)
	v = H
	goto g
ay:
	v = bg
	goto g
az:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cu
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	c5 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(c5) >> 20)
	cv = *(*int32)(unsafe.Add(a, _consts[77]))
	cw = Fn9991(m, cv, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[72]))) = G + bf
	cs = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(G)>>4)))) = uint8(be)
	bg = G
	goto t
as:
	co = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[78]))
	c3 = *(*int64)(unsafe.Add(a, _consts[79]))
	bJ = c2 + c3
	c4 = Fn10050(m)
	a = m.M
	if bJ < c4 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bJ)
	a = m.M
aB:
	if !(uint32(t) < 8193) {
		cp = Fn10052(m, t, be)
		a = m.M
		bg = cp
		goto t
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[70]))))
	cq = Fn10048(m, af)
	a = m.M
	if cq == 0 {
		goto az
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[71]))))
	ag = af * 12
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[72])))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	if uint32(cr) <= uint32(G) {
		t = bf
		goto r
	}
	goto aA
ax:
	bk = 4
	cz = m.G0
	n = cz - 32
	m.G0 = n
	u = bi
u:
	cA = *(*int32)(unsafe.Add(a, _consts[69]))
	if cA != 0 {
		goto aC
	}
	Fn10023(m)
	a = m.M
	goto u
aD:
	v = bm
	goto g
aE:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = cH
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	c9 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(c9) >> 20)
	cI = *(*int32)(unsafe.Add(a, _consts[77]))
	cJ = Fn9991(m, cI, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = n + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[72]))) = I + bl
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(I)>>4)))) = uint8(bk)
	bm = I
	goto v
aC:
	cB = 0
	c6 = *(*int64)(unsafe.Add(a, _consts[78]))
	c7 = *(*int64)(unsafe.Add(a, _consts[79]))
	bK = c6 + c7
	c8 = Fn10050(m)
	a = m.M
	if bK < c8 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, bK)
	a = m.M
aG:
	if !(uint32(u) < 8193) {
		cC = Fn10052(m, u, bk)
		a = m.M
		bm = cC
		goto v
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[70]))))
	cD = Fn10048(m, ai)
	a = m.M
	if cD == 0 {
		goto aE
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[71]))))
	aj = ai * 12
	I = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	if uint32(cE) <= uint32(I) {
		u = bl
		goto u
	}
	goto aF
s:
	if base.F64_gt(R, float64(0)) != 0 {
		goto aH
	}
	bn = 0
aI:
	J = bn
	goto av
aH:
	bn = -1
	goto aI
e:
	return
d:
	if h&K != 1 {
		au = x
		goto w
	}
	bx = x + 2
	if uint32(bx) < 3 {
		bB = x
		bC = bx
		goto aJ
	}
	N = b + 8
	by = 2
	bM = 1
aK:
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	bN = bM + dd
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(bN)
	bO = int64(uint64(bN) >> 32)
	bz = by + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = at + 2
	if uint32(bz) < uint32(bA) {
		N = N + 4
		by = bz
		bM = bO
		goto aK
	}
	if bO == 0 {
		au = at
		goto w
	}
	bB = at
	bC = bA
aJ:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + bD
	*(*int32)(unsafe.Add(a, uint32(b+bC<<2))) = bD
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = cP
w:
	aA = float64(0)
	switch au {
	case 0:
		e = aA
		goto a
	case 1:
		aB = aA
		goto x
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	e = base.F64_add(base.F64_convert_i32_u(v), float64(2.251799813685248e+15))
	goto a
T:
	x = aq
	goto d
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = base.F64_add(aB, base.F64_convert_i32_u(cQ))
	if h != 0 {
		goto aN
	}
	aD = aC
aO:
	e = aD
	goto a
aL:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 524287 < uint32(bE) {
		goto aM
	}
	aB = base.F64_mul(base.F64_convert_i32_u(bE), float64(4.294967296e+09))
	goto x
aN:
	aD = base.F64_neg(aC)
	goto aO
l:
	cS = *(*int32)(unsafe.Add(a, uint32(aY)))
	aG = base.F64_add(aF, base.F64_convert_i32_u(cS))
	if h != 0 {
		goto aP
	}
	aH = aG
aQ:
	e = aH
	goto a
M:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 524287 < uint32(bF) {
		goto N
	}
	aF = base.F64_mul(base.F64_convert_i32_u(bF), float64(4.294967296e+09))
	goto l
aP:
	aH = base.F64_neg(aG)
	goto aQ
}
func Fn9297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, Z, j, w, e, x, aa, ab, y, z, ac, ad, o, A, k int64
	var ae, af, ag, ah, ai, B, aj, ak, p, al, am, an, ao, ap, l, h int64
	var aq, ar, C, as, at, au, av, D, aw, ax, ay, az, aA, aB, E, aC int64
	var aD, q, F, G, aE int64
	var aF, b, f, g, aG, aH, aI, H, aJ, aK, aL, aM, I, aN, J, r int32
	var aO, aP, K, L, aQ, aR, aS, N, n, c, aT, aU, s, aV, O, aW int32
	var aX, aY, P, Q, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, t, R, S, a9, ba, T, U, u, V, W, bb, v, X, bc float64
	var bd, Y, be float64
	i = 0
	aF = m.G0
	b = aF - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = f + base.I32_trunc_sat_f64_u(a7)
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aG) < 2 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aH) < 2 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aI)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
s:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aM)))
	if e != 0 {
		goto t
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
c:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	y = 4679262552826314752
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn9224(m, b+336, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	A = o & 4294967295
	if A != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if k == 0 {
		goto f
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = base.I32_trunc_sat_f64_u(S)
	if k != 7 {
		goto u
	}
	if J == 0 {
		goto f
	}
u:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	r = base.I32_wrap_i64(k)
	if r == 7 {
		K = J
		goto g
	}
	if r != 33 {
		goto v
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn9297(m, b+304, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = ag
	T = a9
w:
	if base.I32_wrap_i64(p) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
i:
	m.G0 = b + 352
	return
b:
	Fn10017(m, 42, 25856)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if d&4398046511104 == 0 {
		goto x
	}
	H = b + 336
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = Z
	t = a8
y:
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = t
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK != 0 {
		goto s
	}
A:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	goto c
x:
	j = int64(uint64(d)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto y
a:
	return
t:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		I = b + 336
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
B:
	Fn10017(m, 42, 69744)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 5120)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 69680)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 69608)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 5120)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if A != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9870(m, b+336, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	N = base.I32_wrap_i64(l)
	if N < 6 {
		goto k
	}
	if N&-129 == 67 {
		goto k
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+336))
	u = *(*float64)(unsafe.Add(a, uint32(b)+272))
	n = base.I32_trunc_sat_f64_u(u)
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	c = base.I32_wrap_i64(h)
	if c&-129 == 67 {
		goto d
	}
	if c < 6 {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(n == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = u
	if c == 7 {
		O = n
		goto l
	}
	if c != 33 {
		goto D
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn8776(m, b+336, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(C+-1) {
		goto E
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+336))
	W = float64(0)
	s = base.F64_gt(V, W) | base.F64_lt(V, W) ^ 1
m:
	v = base.F64_convert_i32_u(s)
F:
	X = float64(0)
	if base.F64_gt(v, X)|base.F64_lt(v, X) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	goto i
h:
	Fn9435(m, l0, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto i
g:
	L = f + K
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	p = ak
	T = base.F64_convert_i32_s(aQ)
	goto w
v:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9295(m, b+336, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	if base.I32_wrap_i64(B) != 7 {
		goto h
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+320))
	K = base.I32_trunc_sat_f64_u(ba)
	goto g
n:
	if h != 7 {
		goto G
	}
	if n == 0 {
		goto j
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = u
	if c == 7 {
		P = n
		goto p
	}
	if c != 33 {
		goto H
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn9297(m, b+304, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+304))
	q = az
	Y = bc
I:
	if base.I32_wrap_i64(q) == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Y
J:
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn8764(m, b+320, b+48, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(be, float64(0)) != 0 {
		goto B
	}
	goto o
d:
	if h == 0 {
		goto j
	}
	goto n
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+O)+4)))
	v = base.F64_convert_i32_u(aW & 1)
	goto F
D:
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn9295(m, b+320, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	if base.I32_wrap_i64(D) != 7 {
		goto o
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = base.I32_trunc_sat_f64_u(bb)
	goto l
E:
	if base.B2i32(C == 0) != 0 {
		s = 1
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	aU = Fn10003(m, b+112)
	a = m.M
	s = base.B2i32(aU == 0)
	goto m
q:
	Fn9435(m, b+224, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto J
p:
	Q = f + P
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	q = aD
	Y = base.F64_convert_i32_s(aZ)
	goto I
H:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn9295(m, b+336, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	if base.I32_wrap_i64(E) != 7 {
		goto q
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+320))
	P = base.I32_trunc_sat_f64_u(bd)
	goto p
}
func Fn9486(m *base.Module, l0 int32) int32 {
	a := m.M
	var bi, eG, b, d, bj, O, bk, P, eH, bl, bm, bn, bo, al, am, bp int32
	var an, bq, Q, ao, ap, br, aq, bs, ar, bt, as, at, bu, bv, e, bw int32
	var eI, c, bx, by, bz, bA, eJ, au, bB, av, aw, bC, bD, bE, bF, ax int32
	var ay, bG, bH, bI, eK, eL, j, eM, bJ, az, eN, bK, k, eO, eP, bL int32
	var bM, eQ, eR, eS, bN, bO, bP, bQ, bR, bS, eT, eU, aA, bT, bU, l int32
	var eV, n, eW, aB, aC, eX, bV, bW, bX, bY, bZ, R, b0, aD, S, o int32
	var eY, eZ, b1, e0, e1, e2, b2, b3, b4, b5, e3, e4, b6, p, f, b7 int32
	var e5, e6, e7, b8, b9, ca, cb, e8, e9, cc, aE, T, fa, aF, fb, U int32
	var aG, aH, cd, ce, cf, fc, fd, q, fe, cg, aI, ff, ch, r, fg, fh int32
	var ci, cj, fi, fj, fk, ck, cl, cm, cn, co, fl, fm, cp, cq, aJ, aK int32
	var cr, cs, fn, fo, s, fp, ct, aL, fq, cu, t, fr, fs, cv, cw, ft int32
	var fu, fv, cx, cy, cz, cA, fw, fx, cB, u, V, aM, aN, cC, cD, cE int32
	var fy, fz, v, fA, cF, aO, fB, cG, w, fC, fD, cH, cI, fE, fF, fG int32
	var cJ, cK, cL, cM, cN, fH, fI, cO, cP, aP, aQ, cQ, cR, fJ, fK, x int32
	var fL, cS, aR, fM, cT, y, fN, fO, cU, cV, fP, fQ, fR, cW, cX, cY int32
	var cZ, fS, fT, c0, g, c1, c2, aS, aT, c3, c4, c5, c6, c7, c8, c9 int32
	var aU, W, X, fU, aV, fV, fW, z, fX, da, aW, fY, db, A, fZ, f0 int32
	var dc, dd, f1, f2, f3, de, df, dg, dh, f4, f5, di, Y, dj, dk, B int32
	var dl, dm, aX, aY, dn, do, dp, dq, dr, ds, dt, aZ, Z, aa, f6, a0 int32
	var f7, f8, C, f9, du, a1, ga, dv, D, gb, gc, dw, dx, gd, ge, gf int32
	var dy, dz, dA, dB, gg, gh, dC, ab, dD, dE, ac, ad, dF, dG, dH, a2 int32
	var gi, a3, a4, dI, h, a5, dJ, gj, dK, E, dL, dM, dN, dO, dP, dQ int32
	var dR, gk, dS, dT, a6, dU, dV, dW, dX, dY, a7, gl, ae, af, dZ, ag int32
	var i, d0, a8, a9, d1, d2, d3, gm, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ah, ec, ba, ed int32
	var F, ee, ef, gn, gp, gq, gr, gs, gt, bb, G, eg, eh, ei, bc, H float64
	var ej, ek, el, em, bd, I, en, eo, ep, be, J, eq, er, es, bf, bg float64
	var K, et, eu, ev, ai, L, bh, N, ew, ex, ey, aj, ak, gu, gv float64
	var gw, ez, gx, eA, gy, eB, gz, eC, gA, eD, gB, eE, gC, eF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eI, eK, eQ, eR, eT, eW, eX, e1, e3, e5, e8, fc, fi, fj, fl, fn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ft, fu, fw, fy, fE, fF, fH, fJ, fP, fQ, fS, fV, f1, f2, f4, f7
	_, _, _, _, _ = gd, ge, gg, gi, gl
	bi = 0
	eG = m.G0
	b = eG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[80])) = bi
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 < 1 {
		bm = bi
		goto x
	}
	bj = 0
	O = bj
	bk = bj
c:
	P = O + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(d+37876+O))))
	if eH < 0 {
		O = P
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = P
	bl = bk + 1
	if bl != l0 {
		O = P
		bk = bl
		goto c
	}
	bm = P
x:
	bn = 0
	bo = bn
	al = bn
	am = bm + d + 37876
y:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	an = int32(int64(bp&127<<(uint(al)%32)) | int64(bo))
	if bp < 0 {
		bo = an
		al = al + 7
		am = am + 1
		goto y
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = an
	Q = d + 37988
	ao = an
	ap = bq
	br = bq
z:
	aq = ao + 1
	bs = int32(*(*int8)(unsafe.Add(a, uint32(Q+ao))))
	ar = int32(int64(bs&127<<(uint(ap)%32)) | int64(br))
	if bs < 0 {
		ao = aq
		ap = ap + 7
		br = ar
		goto z
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aq
	as = aq
	at = bt
	bu = bt
A:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(Q+as))))
	e = int32(int64(bv&127<<(uint(at)%32)) | int64(bu))
	bw = as + 1
	if bv < 0 {
		as = bw
		at = at + 7
		bu = e
		goto A
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bw
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	if e < 1 {
		l = c
		goto B
	}
	bx = 0
	by = bx
	bz = bx
C:
	bA = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[80]))
	au = eJ
	bB = bA
	av = bA
D:
	aw = au + 1
	bC = int32(*(*int8)(unsafe.Add(a, uint32(Q+au))))
	bD = int32(int64(bC&127<<(uint(av)%32)) | int64(bB))
	if bC < 0 {
		au = aw
		bB = bD
		av = av + 7
		goto D
	}
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aw
	bF = bE
	ax = aw
	ay = bE
E:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(Q+ax))))
	bH = int32(int64(bG&127<<(uint(ay)%32)) | int64(bF))
	bI = ax + 1
	if bG < 0 {
		bF = bH
		ax = bI
		ay = ay + 7
		goto E
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bI
	eL = m.G0
	j = eL - 16
	m.G0 = j
	eM = *(*int32)(unsafe.Add(a, _consts[81]))
	bJ = (eM + 1) << 3
	az = *(*int32)(unsafe.Add(a, _consts[82]))
	if bJ <= az {
		goto F
	}
	if az != 0 {
		goto G
	}
	F = float64(4096)
H:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto d
	}
	bK = base.I32_trunc_sat_f64_s(F)
I:
	k = bK
J:
	if k < bJ {
		k = k << 1
		goto J
	}
	Fn8829(m, j, k)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ee = *(*float64)(unsafe.Add(a, uint32(j)))
	ef = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(ef, float64(0)) != 0 {
		goto e
	}
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[81]))
	bL = eP << 3
	if bL == eO {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, bM+base.I32_trunc_sat_f64_u(ee), bM+base.I32_trunc_sat_f64_u(ef), bL)
e:
	*(*int64)(unsafe.Add(a, _consts[84])) = gw
	eQ = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = ee
	*(*int32)(unsafe.Add(a, _consts[82])) = k
F:
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(b))) = ez
	m.G0 = j + 16
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[81]))
	gn = *(*float64)(unsafe.Add(a, _consts[83]))
	bN = eS<<3 + base.I32_trunc_sat_f64_u(gn)
	bO = 2147483647
	if uint32(bN) < uint32(bO) {
		goto K
	}
	bP = bO
L:
	bQ = d + bP
	bR = bD + bz
	bS = bH + bR
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[81]))
	aA = 1
	bT = eU + aA
	*(*int32)(unsafe.Add(a, _consts[81])) = bT
	bU = by + aA
	if bU != e {
		by = bU
		bz = bS + aA
		goto C
	}
	l = bT
B:
	if ar == 0 {
		ed = e
		goto M
	}
	eV = m.G0
	n = eV - 16
	m.G0 = n
	gp = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_ne(gp, float64(0)) != 0 {
		goto N
	}
	Fn8849(m, n)
	a = m.M
N:
	eW = 0
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	if aC < 1 {
		aE = aB
		goto f
	}
	eX = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	gq = *(*float64)(unsafe.Add(a, _consts[85]))
	bW = base.I32_trunc_sat_f64_u(gq)
	bX = 2147483647
	if uint32(bW) < uint32(bX) {
		goto O
	}
	bY = bX
P:
	bZ = bV + bY
	R = aB
	b0 = aC
	aD = bZ + aC<<2
	S = bZ
	o = -1
Q:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if int32(uint32(ar)>>(uint(eY)%32))&1 == 0 {
		goto R
	}
	if o == -1 {
		goto S
	}
	p = R
	f = o
a:
	b7 = b0 + -1
	if b7 != 0 {
		R = p
		b0 = b7
		aD = aD + 1
		S = S + 4
		o = f
		goto Q
	}
	if f == -1 {
		aE = p
		goto f
	}
	Fn8835(m, n, 1)
	a = m.M
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*int32)(unsafe.Add(a, _consts[81]))
	gs = *(*float64)(unsafe.Add(a, _consts[83]))
	b8 = e7<<3 + base.I32_trunc_sat_f64_u(gs)
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto T
	}
	ca = b9
U:
	cb = e6 + ca
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cb))) = f
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[81]))
	cc = e9 + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cc
	aE = cc
f:
	m.G0 = n + 16
	T = aE - aB
	fa = 0
	aF = *(*int32)(unsafe.Add(a, _consts[81]))
	if e < 1 {
		cs = fa
		goto V
	}
	fb = 0
	gt = *(*float64)(unsafe.Add(a, _consts[83]))
	U = d + c<<3
	aG = fb
	aH = c + 1
	cd = aF
	bb = gt
W:
	ce = base.I32_trunc_sat_f64_u(bb)
	cf = *(*int32)(unsafe.Add(a, uint32(U+ce)))
	if cf <= aG {
		cq = ce
		aJ = cd
		bc = bb
		goto X
	}
	fc = 0
	fd = m.G0
	q = fd - 16
	m.G0 = q
	fe = *(*int32)(unsafe.Add(a, _consts[81]))
	cg = (fe + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[82]))
	if cg <= aI {
		goto Y
	}
	if aI != 0 {
		goto Z
	}
	G = float64(4096)
aa:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto g
	}
	ch = base.I32_trunc_sat_f64_s(G)
ab:
	r = ch
ac:
	if r < cg {
		r = r << 1
		goto ac
	}
	Fn8829(m, q, r)
	a = m.M
	gx = *(*int64)(unsafe.Add(a, uint32(q)+8))
	eg = *(*float64)(unsafe.Add(a, uint32(q)))
	eh = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(eh, float64(0)) != 0 {
		goto h
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[81]))
	ci = fh << 3
	if ci == fg {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cj+base.I32_trunc_sat_f64_u(eg), cj+base.I32_trunc_sat_f64_u(eh), ci)
h:
	*(*int64)(unsafe.Add(a, _consts[84])) = gx
	fi = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = eg
	*(*int32)(unsafe.Add(a, _consts[82])) = r
Y:
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	m.G0 = q + 16
	fj = 0
	fk = *(*int32)(unsafe.Add(a, _consts[81]))
	ei = *(*float64)(unsafe.Add(a, _consts[83]))
	ck = base.I32_trunc_sat_f64_u(ei)
	cl = fk<<3 + ck
	cm = 2147483647
	if uint32(cl) < uint32(cm) {
		goto ad
	}
	cn = cm
ae:
	co = d + cn
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aG
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[81]))
	cp = fm + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cp
	cq = ck
	aJ = cp
	bc = ei
X:
	aK = *(*int32)(unsafe.Add(a, uint32(U+cq+4)))
	cr = aK + 1
	if 1114110 < aK {
		goto af
	}
	if aH < c+e {
		U = U + 8
		aG = cr
		aH = aH + 1
		cd = aJ
		bb = bc
		goto W
	}
af:
	if 1114110 < aK {
		u = aJ
		em = bc
		goto ag
	}
	cs = cr
V:
	fn = 0
	fo = m.G0
	s = fo - 16
	m.G0 = s
	fp = *(*int32)(unsafe.Add(a, _consts[81]))
	ct = (fp + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[82]))
	if ct <= aL {
		goto ah
	}
	if aL != 0 {
		goto ai
	}
	H = float64(4096)
aj:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto i
	}
	cu = base.I32_trunc_sat_f64_s(H)
ak:
	t = cu
al:
	if t < ct {
		t = t << 1
		goto al
	}
	Fn8829(m, s, t)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ej = *(*float64)(unsafe.Add(a, uint32(s)))
	ek = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(ek, float64(0)) != 0 {
		goto j
	}
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[81]))
	cv = fs << 3
	if cv == fr {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cw+base.I32_trunc_sat_f64_u(ej), cw+base.I32_trunc_sat_f64_u(ek), cv)
j:
	*(*int64)(unsafe.Add(a, _consts[84])) = gy
	ft = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = ej
	*(*int32)(unsafe.Add(a, _consts[82])) = t
ah:
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(b))) = eB
	m.G0 = s + 16
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[81]))
	el = *(*float64)(unsafe.Add(a, _consts[83]))
	cx = fv<<3 + base.I32_trunc_sat_f64_u(el)
	cy = 2147483647
	if uint32(cx) < uint32(cy) {
		goto am
	}
	cz = cy
an:
	cA = d + cz
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cA))) = cs
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[81]))
	cB = fx + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cB
	u = cB
	em = el
ag:
	if T < 1 {
		cR = 0
		goto ao
	}
	V = d + l<<3
	aM = 0
	aN = l + 1
	bd = em
	cC = u
ap:
	cD = base.I32_trunc_sat_f64_u(bd)
	cE = *(*int32)(unsafe.Add(a, uint32(V+cD)))
	if cE <= aM {
		cP = cD
		be = bd
		aP = cC
		goto aq
	}
	fy = 0
	fz = m.G0
	v = fz - 16
	m.G0 = v
	fA = *(*int32)(unsafe.Add(a, _consts[81]))
	cF = (fA + 1) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[82]))
	if cF <= aO {
		goto ar
	}
	if aO != 0 {
		goto as
	}
	I = float64(4096)
at:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto k
	}
	cG = base.I32_trunc_sat_f64_s(I)
au:
	w = cG
av:
	if w < cF {
		w = w << 1
		goto av
	}
	Fn8829(m, v, w)
	a = m.M
	gz = *(*int64)(unsafe.Add(a, uint32(v)+8))
	en = *(*float64)(unsafe.Add(a, uint32(v)))
	eo = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(eo, float64(0)) != 0 {
		goto l
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[81]))
	cH = fD << 3
	if cH == fC {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cI+base.I32_trunc_sat_f64_u(en), cI+base.I32_trunc_sat_f64_u(eo), cH)
l:
	*(*int64)(unsafe.Add(a, _consts[84])) = gz
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = en
	*(*int32)(unsafe.Add(a, _consts[82])) = w
ar:
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	m.G0 = v + 16
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[81]))
	ep = *(*float64)(unsafe.Add(a, _consts[83]))
	cJ = base.I32_trunc_sat_f64_u(ep)
	cK = fG<<3 + cJ
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto aw
	}
	cM = cL
ax:
	cN = d + cM
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cE + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = aM
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[81]))
	cO = fI + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cO
	cP = cJ
	be = ep
	aP = cO
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(V+cP+4)))
	cQ = aQ + 1
	if 1114110 < aQ {
		goto ay
	}
	if aN < T+l {
		V = V + 8
		aM = cQ
		aN = aN + 1
		bd = be
		cC = aP
		goto ap
	}
ay:
	if 1114110 < aQ {
		bf = be
		g = aP
		goto az
	}
	cR = cQ
ao:
	fJ = 0
	fK = m.G0
	x = fK - 16
	m.G0 = x
	fL = *(*int32)(unsafe.Add(a, _consts[81]))
	cS = (fL + 1) << 3
	aR = *(*int32)(unsafe.Add(a, _consts[82]))
	if cS <= aR {
		goto aA
	}
	if aR != 0 {
		goto aB
	}
	J = float64(4096)
aC:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto m
	}
	cT = base.I32_trunc_sat_f64_s(J)
aD:
	y = cT
aE:
	if y < cS {
		y = y << 1
		goto aE
	}
	Fn8829(m, x, y)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	eq = *(*float64)(unsafe.Add(a, uint32(x)))
	er = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(er, float64(0)) != 0 {
		goto n
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[81]))
	cU = fO << 3
	if cU == fN {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cV+base.I32_trunc_sat_f64_u(eq), cV+base.I32_trunc_sat_f64_u(er), cU)
n:
	*(*int64)(unsafe.Add(a, _consts[84])) = gA
	fP = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = eq
	*(*int32)(unsafe.Add(a, _consts[82])) = y
aA:
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(b))) = eD
	m.G0 = x + 16
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[81]))
	es = *(*float64)(unsafe.Add(a, _consts[83]))
	cW = fR<<3 + base.I32_trunc_sat_f64_u(es)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aF
	}
	cY = cX
aG:
	cZ = d + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cR
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[81]))
	c0 = fT + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = c0
	bf = es
	g = c0
az:
	if T < 1 {
		goto o
	}
	c1 = u - aF
	if c1 < 1 {
		goto o
	}
	c2 = 0
	aS = c2
	aT = c2
	bg = bf
	c3 = g
aH:
	c4 = d + base.I32_trunc_sat_f64_u(bg)
	c5 = 3
	c6 = c4 + (aS+l)<<(uint(c5)%32)
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = c4 + (aT+aF)<<(uint(c5)%32)
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 < c7 {
		goto aI
	}
	aU = c9
aJ:
	W = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	fU = base.B2i32(W < X)
	if W < X {
		goto aK
	}
	aV = X
aL:
	if aV < aU {
		ai = bg
		Y = c3
		goto aM
	}
	fV = 0
	fW = m.G0
	z = fW - 16
	m.G0 = z
	fX = *(*int32)(unsafe.Add(a, _consts[81]))
	da = (fX + 1) << 3
	aW = *(*int32)(unsafe.Add(a, _consts[82]))
	if da <= aW {
		goto aN
	}
	if aW != 0 {
		goto aO
	}
	K = float64(4096)
aP:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto p
	}
	db = base.I32_trunc_sat_f64_s(K)
aQ:
	A = db
aR:
	if A < da {
		A = A << 1
		goto aR
	}
	Fn8829(m, z, A)
	a = m.M
	gB = *(*int64)(unsafe.Add(a, uint32(z)+8))
	et = *(*float64)(unsafe.Add(a, uint32(z)))
	eu = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(eu, float64(0)) != 0 {
		goto q
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[81]))
	dc = f0 << 3
	if dc == fZ {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dd+base.I32_trunc_sat_f64_u(et), dd+base.I32_trunc_sat_f64_u(eu), dc)
q:
	*(*int64)(unsafe.Add(a, _consts[84])) = gB
	f1 = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = et
	*(*int32)(unsafe.Add(a, _consts[82])) = A
aN:
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	m.G0 = z + 16
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[81]))
	ev = *(*float64)(unsafe.Add(a, _consts[83]))
	de = f3<<3 + base.I32_trunc_sat_f64_u(ev)
	df = 2147483647
	if uint32(de) < uint32(df) {
		goto aS
	}
	dg = df
aT:
	dh = d + dg
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(dh))) = aU
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[81]))
	di = f5 + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = di
	ai = ev
	Y = di
aM:
	dj = aS + fU
	if T <= dj {
		L = ai
		B = Y
		goto r
	}
	dk = aT + base.B2i32(X <= W)
	if dk < c1 {
		aS = dj
		aT = dk
		bg = ai
		c3 = Y
		goto aH
	}
	L = ai
	B = Y
r:
	if e < 1 {
		ak = L
		ac = B
		goto b
	}
	dl = g - u
	if dl < 1 {
		ak = L
		ac = B
		goto b
	}
	dm = 0
	aX = dm
	aY = dm
	bh = L
	dn = B
aU:
	do = d + base.I32_trunc_sat_f64_u(bh)
	dp = 3
	dq = do + (aX+c)<<(uint(dp)%32)
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = do + (aY+u)<<(uint(dp)%32)
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt < dr {
		goto aV
	}
	aZ = dt
aW:
	Z = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	f6 = base.B2i32(Z < aa)
	if Z < aa {
		goto aX
	}
	a0 = aa
aY:
	if a0 < aZ {
		aj = bh
		ab = dn
		goto aZ
	}
	f7 = 0
	f8 = m.G0
	C = f8 - 16
	m.G0 = C
	f9 = *(*int32)(unsafe.Add(a, _consts[81]))
	du = (f9 + 1) << 3
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	if du <= a1 {
		goto a0
	}
	if a1 != 0 {
		goto a1
	}
	N = float64(4096)
a2:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto s
	}
	dv = base.I32_trunc_sat_f64_s(N)
a3:
	D = dv
a4:
	if D < du {
		D = D << 1
		goto a4
	}
	Fn8829(m, C, D)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(C)+8))
	ew = *(*float64)(unsafe.Add(a, uint32(C)))
	ex = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(ex, float64(0)) != 0 {
		goto t
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[81]))
	dw = gc << 3
	if dw == gb {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dx+base.I32_trunc_sat_f64_u(ew), dx+base.I32_trunc_sat_f64_u(ex), dw)
t:
	*(*int64)(unsafe.Add(a, _consts[84])) = gC
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = ew
	*(*int32)(unsafe.Add(a, _consts[82])) = D
a0:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eF
	*(*int64)(unsafe.Add(a, uint32(b))) = eF
	m.G0 = C + 16
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[81]))
	ey = *(*float64)(unsafe.Add(a, _consts[83]))
	dy = gf<<3 + base.I32_trunc_sat_f64_u(ey)
	dz = 2147483647
	if uint32(dy) < uint32(dz) {
		goto a5
	}
	dA = dz
a6:
	dB = d + dA
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(dB))) = aZ
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[81]))
	dC = gh + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = dC
	aj = ey
	ab = dC
aZ:
	dD = aX + f6
	if e <= dD {
		ak = aj
		ac = ab
		goto b
	}
	dE = aY + base.B2i32(aa <= Z)
	if dE < dl {
		aX = dD
		aY = dE
		bh = aj
		dn = ab
		goto aU
	}
	ak = aj
	ac = ab
b:
	ad = ac - g
	dF = ad << 3
	if dF == 0 {
		goto a7
	}
	dG = d + base.I32_trunc_sat_f64_u(ak)
	dH = 3
	base.MemoryCopy(m, dG+c<<(uint(dH)%32), dG+g<<(uint(dH)%32), dF)
a7:
	a2 = ad + c
	*(*int32)(unsafe.Add(a, _consts[81])) = a2
	if ad < 2 {
		goto a8
	}
	gi = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	gu = *(*float64)(unsafe.Add(a, _consts[83]))
	a4 = base.I32_trunc_sat_f64_u(gu)
	dI = a3 + a4
	h = c + 1
a9:
	a5 = h << 3
	dJ = dI + a5
	gj = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if h <= c {
		a6 = a5
		goto u
	}
	E = a5
	dL = h + -1
ba:
	dM = dI + E
	dN = *(*int32)(unsafe.Add(a, uint32(dM+-8)))
	if dN <= dK {
		a6 = E
		goto u
	}
	dO = a4 + E
	dP = 2147483647
	if uint32(dO) < uint32(dP) {
		goto bb
	}
	dQ = dP
bc:
	dR = a3 + dQ
	gk = *(*int32)(unsafe.Add(a, uint32(dM+-4)))
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(dR))) = dN
	dS = E + -8
	dT = dL + -1
	if c <= dT {
		E = dS
		dL = dT
		goto ba
	}
	a6 = dS
u:
	dU = a6 + a4
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto bd
	}
	dW = dV
be:
	dX = a3 + dW
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = gj
	*(*int32)(unsafe.Add(a, uint32(dX))) = dK
	dY = h + 1
	if dY < h {
		goto bf
	}
	a7 = dY
bg:
	if a7 < a2 {
		h = a7
		goto a9
	}
a8:
	if ad < 1 {
		ba = c
		goto bh
	}
	gl = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, _consts[83]))
	af = base.I32_trunc_sat_f64_u(gv)
	dZ = ae + af
	ag = ae + (af + c<<3)
	i = c
	d0 = c
bi:
	a8 = i << 3
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if i <= c {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(dZ+a8+-4)))
	if d2+1 < d1 {
		goto v
	}
	if a9 <= d2 {
		ah = i
		goto w
	}
	d3 = a8 + -8
	gm = *(*int32)(unsafe.Add(a, uint32(dZ+d3)))
	d4 = d3 + af
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto bj
	}
	d6 = d5
bk:
	d7 = ae + d6
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d7))) = gm
	ah = i
w:
	ec = d0 + 1
	if ec < a2 {
		ag = ag + 8
		i = ah
		d0 = ec
		goto bi
	}
	ba = ah
bh:
	*(*int32)(unsafe.Add(a, _consts[81])) = ba
	ed = ba - c
M:
	m.G0 = b + 16
	return ed
d:
	eN = Fn10005(m, F)
	a = m.M
	bK = eN
	goto I
G:
	F = base.F64_convert_i32_s(az)
	goto H
K:
	bP = bN
	goto L
O:
	bY = bW
	goto P
R:
	b1 = -1
	if o == b1 {
		p = R
		f = b1
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn8835(m, n, 1)
	a = m.M
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[81]))
	gr = *(*float64)(unsafe.Add(a, _consts[83]))
	b2 = e2<<3 + base.I32_trunc_sat_f64_u(gr)
	b3 = 2147483647
	if uint32(b2) < uint32(b3) {
		goto bl
	}
	b4 = b3
bm:
	b5 = bV + b4
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = o
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[81]))
	b6 = e4 + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b6
	p = b6
	f = -1
	goto a
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	p = R
	f = eZ
	goto a
bl:
	b4 = b2
	goto bm
T:
	ca = b8
	goto U
g:
	ff = Fn10005(m, G)
	a = m.M
	ch = ff
	goto ab
Z:
	G = base.F64_convert_i32_s(aI)
	goto aa
ad:
	cn = cl
	goto ae
i:
	fq = Fn10005(m, H)
	a = m.M
	cu = fq
	goto ak
ai:
	H = base.F64_convert_i32_s(aL)
	goto aj
am:
	cz = cx
	goto an
k:
	fB = Fn10005(m, I)
	a = m.M
	cG = fB
	goto au
as:
	I = base.F64_convert_i32_s(aO)
	goto at
aw:
	cM = cK
	goto ax
m:
	fM = Fn10005(m, J)
	a = m.M
	cT = fM
	goto aD
aB:
	J = base.F64_convert_i32_s(aR)
	goto aC
aF:
	cY = cW
	goto aG
o:
	L = bf
	B = g
	goto r
aI:
	aU = c7
	goto aJ
aK:
	aV = W
	goto aL
p:
	fY = Fn10005(m, K)
	a = m.M
	db = fY
	goto aQ
aO:
	K = base.F64_convert_i32_s(aW)
	goto aP
aS:
	dg = de
	goto aT
aV:
	aZ = dr
	goto aW
aX:
	a0 = Z
	goto aY
s:
	ga = Fn10005(m, N)
	a = m.M
	dv = ga
	goto a3
a1:
	N = base.F64_convert_i32_s(a1)
	goto a2
a5:
	dA = dy
	goto a6
bb:
	dQ = dO
	goto bc
bd:
	dW = dU
	goto be
bf:
	a7 = 2147483647
	goto bg
v:
	d8 = a8 + af
	d9 = 2147483647
	if uint32(d8) < uint32(d9) {
		goto bn
	}
	ea = d9
bo:
	eb = ae + ea
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(eb))) = d1
	ah = i + 1
	goto w
bj:
	d6 = d4
	goto bk
bn:
	ea = d8
	goto bo
}
