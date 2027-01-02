package p266

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p265"
	"unsafe"
)

func Fn32(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, h, c, r, O, P, Q, R, S, T, U, i, s int32
	var t, e, u, j, V, W, X, v, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag int32
	var d, w, ah, ai, aj, ak, k, al, am, an, ao, x, ap, f, aq, l int64
	var y, ar, as, n, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, z, A, aL, o, B, C, D, aM, aN, aO int64
	var aP, E, F int64
	var aQ, G, aR, aS, p, aT, g, aU, aV, H, aW, q, aX, aY, I, J float64
	var aZ float64
	K = m.G0
	b = K - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+416)) < 131073 {
		goto g
	}
	Fn8678(m, b+416)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
c:
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aQ
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	Fn10157(m, b+384, b+256, 127048, 3956424)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if P != 72 {
		goto m
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Q = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aR))))
	k = 1
	p = base.F64_convert_i32_u(Q)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = base.I64_extend_i32_u(r) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = p
	if r&255 != 1 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if base.F64_lt(G, p) != 0 {
		goto i
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2496
	return
a:
	return
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn9872(m, b+2480, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	k = ak
	p = aS
	goto n
i:
	aT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aT
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn10157(m, b+352, b+192, 127048, 3956496)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(i) & 255
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s != 72 {
		goto o
	}
	if i&255 != 1 {
		goto e
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(g)
p:
	if 2147483646 < uint32(e) {
		goto k
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto k
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+352))
	u = base.I32_trunc_sat_f64_u(aU)
	j = h + u
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(V) <= uint32(e) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(W) <= uint32(e) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+X+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	n = 1
	q = base.F64_reinterpret_i64(f)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn10157(m, b+2480, b+64, 128016, 3956568)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if z == 0 {
		goto r
	}
	if z != 7 {
		goto d
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(aX) != 0 {
		goto d
	}
r:
	aY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aY
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9067(m, b+2480, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	I = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = I
	if base.I32_wrap_i64(o) != 4 {
		goto s
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn9085(m, b+336, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9558(m, b+320, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aZ
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	S = Fn10149(m, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto d
	}
	goto i
e:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn9878(m, b+2480, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	goto f
o:
	if s&-129 != 67 {
		goto e
	}
	if i&255 != 1 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9060(m, b+2480, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	goto f
j:
	if base.F64_gt(g, float64(0)) != 0 {
		goto u
	}
	t = 0
v:
	e = t
	goto p
u:
	t = -1
	goto v
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn9878(m, b+304, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(u)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn9424(m, b+2480, b+80, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	n = as
	q = aW
	goto l
q:
	if f&4398046511104 == 0 {
		goto w
	}
	v = b + 2480
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	l = aq
	H = aV
x:
	if base.I32_wrap_i64(l) != 0 {
		n = l
		q = H
		goto l
	}
	goto b
w:
	l = int64(uint64(f)>>43) & 255
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto x
s:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4607182418800017408
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	if o != D {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	J = base.F64_add(I, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = J
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = J
	goto c
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, F, G, d, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X int32
	var c, Y, Z, i, aa, e, j, ab, ac, ad, ae, af, ag, ah, k, ai int64
	var aj, ak, l, al, am, f, n, an, ao, ap, aq, ar, as, at, o, au int64
	var av, aw, p, ax, ay, g, q, az, aA, aB, aC, aD, aE, aF, r, aG int64
	var aH, aI, s, aJ, aK, h, t, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var u int64
	var aU, aV, aW, v, w, aX, aY, x, y, aZ, a0, z, A, a1 float64
	B = m.G0
	b = B - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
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
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	Fn10157(m, b+544, b+416, 131160, 4045992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aU
	i = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	d = G + l1
	H = Fn10129(m, b+400, 123936, 4)
	a = m.M
	if H == F {
		goto j
	}
	aV = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aV
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	Fn9881(m, b+656, b+384, b+368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	Fn10004(m, l0, b+352, b+336)
	a = m.M
b:
	m.G0 = b + 2752
	return
a:
	return
j:
	aW = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aW
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn9889(m, b+512, b+320, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(l+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+512))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	aY = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aY
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn9889(m, b+480, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(p+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto f
	}
g:
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a0
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	Fn9889(m, b+448, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(s+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto b
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
d:
	aX = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aX
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	an = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	Fn9881(m, b+624, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
l:
	if l == 0 {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	L = Fn10003(m, b+288)
	a = m.M
	if L == 0 {
		goto e
	}
	goto d
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto b
f:
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aZ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn9881(m, b+592, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto q
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto b
m:
	if p == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Q = Fn10003(m, b+176)
	a = m.M
	if Q == 0 {
		goto g
	}
	goto f
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto b
h:
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9881(m, b+560, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto r
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
n:
	if s == 0 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	U = Fn10003(m, b+64)
	a = m.M
	if U == 0 {
		goto i
	}
	goto h
r:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto b
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto b
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, Q, R, o, S, T, U, V int32
	var W, X, Y, Z, aa, ab, p, d, c, ac, e, i, ad, q, r, s int32
	var t, ae, af, ag int32
	var f, ah, j, ai, aj, ak, al, am, an, ao, ap, k, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, u, g, aB, aC, aD, aE, aF, aG, aH int64
	var v, w, aI, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, aS, n, aT int64
	var aU, aV, h, aW, aX, aY, aZ, a0, x, a1, a2, a3, a4, a5, a6, y int64
	var z, A, B, C, a7, D, E, F, G, a8, a9 float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+400)) < 131073 {
		goto g
	}
	Fn8678(m, b+400)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	if 1 < uint64(j+-1) {
		goto m
	}
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l5))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn10157(m, b+2448, b+288, 521456, 4448688)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	if 1 < uint64(k+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto i
	}
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn10157(m, b+384, b+240, 521472, 4448832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	Q = Fn10129(m, b+224, 521376, 6)
	a = m.M
	if Q == 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	o = R + l1
	a7 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9870(m, b+2448, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aF
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn10157(m, b+2448, b+112, 521496, 4448976)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	if 1 < uint64(l+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto d
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8889(m, b+2448, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aZ
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto q
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 7 {
		goto r
	}
	c = p
s:
	if c == 0 {
		e = p
		goto t
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = ac
t:
	if e == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(i)>>16) != e {
		goto k
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	q = d + ad
	r = i & 65535
	s = 3
	t = r << (uint(s) % 32)
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(q+t+i&65528)+8)) = a9
	*(*uint8)(unsafe.Add(a, uint32(q+r+t&524224))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < uint32(s) {
		goto l
	}
	Fn10056(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto u
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
v:
	m.G0 = b + 2464
	return
a:
	return
b:
	Fn9120(m, b+368, 2)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	goto h
m:
	if j == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	K = Fn10003(m, b+304)
	a = m.M
	if K != 0 {
		goto h
	}
	goto b
i:
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn629(m, b+2448, b+256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aw
	goto c
n:
	if k == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	N = Fn10003(m, b+272)
	a = m.M
	if N == 0 {
		goto c
	}
	goto i
o:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn10157(m, b+2448, b+160, 521472, 4448904)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	U = Fn10129(m, b+144, 521488, 3)
	a = m.M
	if U == 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn9057(m, b+2448, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aL
	goto j
d:
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn10157(m, b+2448, b+80, 521472, 4449048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	if 1 < uint64(n+-1) {
		goto w
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+368))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
	goto f
p:
	if l == 0 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	X = Fn10003(m, b+96)
	a = m.M
	if X != 0 {
		goto e
	}
	goto d
w:
	if n == 0 {
		goto f
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Z = Fn10003(m, b+64)
	a = m.M
	if Z == 0 {
		goto f
	}
	goto e
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c = base.I32_trunc_sat_f64_u(a8)
	goto s
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9166(m, b+2448, b+16, 521512, b, 4449120, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto l
u:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto v
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, h, B, d, i, C, D, E, F, G, H, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, V, k, l int32
	var c, W, X, n, o, Y, Z, aa, ab, p, q, r, s, ac, ad, ae int64
	var af, e, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, f, as int64
	var at, au, av, aw, ax, ay, az, t, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW int64
	var aX int64
	var aY, u, v, aZ, a0, w, x float64
	y = m.G0
	a = y - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+592)) < 131073 {
		goto d
	}
	Fn8678(m, a+592)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	h = Fn10114(m, 0, 1)
	b = m.M
	W = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = X
	Fn10157(m, l0, a+384, 589752, 4529544)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	i = h + d
	n = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(n)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = aY
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, h)
	b = m.M
i:
	o = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(o+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(b, uint32(l0)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
f:
	k = 0
	l = Fn10106(m, k, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(b, uint32(d+l))) = k
k:
	m.G0 = a + 2640
	return
a:
	return
e:
	aa = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
	Fn9551(m, a+576, a+352)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(b, _consts[3]))
	G = Fn10113(m, F+5140, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(G)
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+576))
	H = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(aZ))+12))
	if H == E {
		goto l
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	Fn10157(m, a+512, a+336, 129848, 4529616)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	ac = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	Fn9870(m, a+544, a+320, a+304, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if j == 81 {
		goto n
	}
	if j != 72 {
		goto o
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+544))
	L = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(a0))+12))
	if L == 0 {
		goto p
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	Fn10157(m, a+496, a+112, 435952, 4529688)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	Fn9881(m, a+448, a+96, a+80)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ar
q:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ax
g:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aX
	goto k
j:
	if o == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	C = Fn10003(m, a+368)
	b = m.M
	if C == 0 {
		goto f
	}
	goto e
l:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	ag = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	Fn8724(m, a+544, a+272, a+256, a+240)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
h:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aV
	goto g
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9055(m, a+448, a+144, a+128)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aT
	goto h
o:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	Fn10157(m, a+480, a+32, 435952, 6258336)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aP
	Fn9881(m, a+528, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
n:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = az
	Fn8778(m, a+416, a+224)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(t+-1) {
		goto r
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+416))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto c
	}
	goto b
p:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	as = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	Fn8739(m, a+448, a+64, a+48)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = av
	goto q
c:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	Fn10157(m, a+496, a+192, 435952, 4529760)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aH
	Fn9881(m, a+448, a+176, a+160)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aJ
	goto h
r:
	if t == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	Q = Fn10003(m, a+208)
	b = m.M
	if Q == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, t, aa, ab, ac, e, ad, h, i, o, ae, j int32
	var af, k, p, ag, u, v, w, ah, ai, aj, q, ak, x, l, al, am int32
	var an, y, n, z, A, r, ao, ap, g, B, C, aq, ar, as, D, E int32
	var F, G, H, at, I, J, au, av, aw int32
	var d, ax, ay, az, aA, K, L, N, O, P, aB, aC, aD, aE, aF, Q int64
	var R, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, S, T int64
	var a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, c, bi, bj, bk, bl, f, bm, bn, U, s, V float64
	W = m.G0
	b = W - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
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
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bf))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aa)
	e = t
i:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	h = Fn10049(m, ad, 72)
	a = m.M
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn10109(m, h, o, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	K = 4680766134977298432
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn8862(m, b+432, b+256, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto j
	}
	j = 0
k:
	if j == 0 {
		k = o
		goto l
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = af
l:
	if k == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(p)>>16) != k {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	u = e + ag
	v = p & 65535
	w = v << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	bh = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bh
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	c = float64(0)
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ai != 7 {
		goto o
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto p
	}
o:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn10157(m, b+368, b+192, 3152, 4360992)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if q == 72 {
		goto q
	}
	if q == 81 {
		goto r
	}
	if q != 0 {
		goto s
	}
	Fn10017(m, 42, 96824)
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
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn9872(m, b+416, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ac
	goto i
j:
	j = base.I32_trunc_sat_f64_u(bg)
	goto k
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn9162(m, b+304, b+208, 487888, 4360920)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto m
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw == 0 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2496
	return
b:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn10157(m, b+304, b+32, 5336, 4361064)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	c = base.F64_add(c, float64(1))
	goto n
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn9292(m, b+304, b+80, b+64, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aS != 1 {
		goto v
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = bk
w:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto e
	}
	n = base.I32_trunc_sat_f64_u(c)
x:
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = e + base.I32_trunc_sat_f64_u(bm)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != -1 {
		H = A
		goto y
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	r = b + 160
	ao = 0
	ap = m.G0
	g = ap - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(r)))
	C = B + base.I32_trunc_sat_f64_u(bn)
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+8))
	as = *(*int32)(unsafe.Add(a, uint32(aq-ar+B)))
	if as&2147483647 == 2147483646 {
		G = ao
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = a0
	D = Fn9061(m, g)
	a = m.M
	E = 0
	if E < D {
		goto A
	}
	F = E
B:
	G = F
z:
	m.G0 = g + 16
	H = G
y:
	if uint32(H) <= uint32(n) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
D:
	*(*uint8)(unsafe.Add(a, uint32(e+at+n)+4)) = uint8(J)
	goto b
q:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(l) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn10112(m, base.I32_trunc_sat_f64_u(bj), l, b+96)
	a = m.M
	goto b
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	x = 0
G:
	l = x
	goto E
F:
	x = -1
	goto G
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9292(m, b+304, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if am != 1 {
		goto H
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
I:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = bl
	goto w
H:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn9062(m, b+304, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto I
e:
	if base.F64_gt(c, float64(0)) != 0 {
		goto J
	}
	y = 0
K:
	n = y
	goto x
J:
	y = -1
	goto K
A:
	F = D
	goto B
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto L
	}
	U = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), U)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto M
	}
	V = s
N:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
L:
	J = I
	goto D
M:
	V = base.F64_add(s, U)
	goto N
t:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto u
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, c, o, e, j, V, p, W, X, Y, Z, aa, ab int32
	var ac, ad, d, q, r, ae, af, f, ag, ah, ai, s, h, aj, ak, t int32
	var al, am, an, n, ao, ap, aq, ar, k, as, u, at, au, av, v, g int32
	var aw, ax, w, ay, az, aA int32
	var i, aB, aC, x, aD, aE, aF, y, z, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, A, l, aO, B, C, D, aP, aQ, aR, E, F, aS, aT, G, aU int64
	var aV, aW, aX, H, aY, aZ, a0, I, J int64
	var a1, a2, a3, K, L, N, O, P, Q, R float64
	S = m.G0
	b = S - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	c = Fn10114(m, l1, 5)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	o = 2
	Fn9120(m, b+400, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	j = e + base.I32_trunc_sat_f64_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if p != 0 {
		goto c
	}
	W = Fn10115(m, 471688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(W)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn9394(m, b+320, b+224, 2289408, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9304(m, b+320, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn10113(m, aa+3909, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac == Z {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn9166(m, b+416, b+144, 6328, b+128, 4264584, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	d = e + c
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(q)
	r = e + q
	A = int64(*(*uint8)(unsafe.Add(a, uint32(r)+2752)))
	a2 = *(*float64)(unsafe.Add(a, uint32(r)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn9881(m, b+320, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	af = 0
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn10113(m, f+3912, af)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	K = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = K
	ah = Fn10113(m, f+3913, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	L = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = L
	ai = Fn10113(m, f+3914, c)
	a = m.M
	s = 3
	Fn9120(m, b+368, s)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = e + base.I32_trunc_sat_f64_u(N)
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aj)
	ak = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(ak)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(ai)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if t != 0 {
		goto g
	}
	al = Fn10115(m, 472016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(al)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9394(m, b+320, b+80, 2289624, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto i
	}
	Fn10056(m, c)
	a = m.M
i:
	an = Fn10113(m, f+3915, c)
	a = m.M
	n = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(an)
	Fn10056(m, c)
	a = m.M
	ao = Fn10113(m, f+3917, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(ao)
	Fn10056(m, c)
	a = m.M
	ap = Fn10113(m, f+3918, c)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	O = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	aq = Fn10113(m, f+3919, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	P = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = P
	ar = Fn10113(m, f+3920, c)
	a = m.M
	Fn9120(m, b+320, 2)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	Q = *(*float64)(unsafe.Add(a, uint32(b)+368))
	k = e + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(ar)
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(as)
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if u != 0 {
		goto j
	}
	at = Fn10115(m, 472648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(at)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn9394(m, b+320, b+48, 2289912, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	av = Fn10113(m, f+3924, c)
	a = m.M
	v = 4
	Fn9120(m, b+352, v)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = e + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aX)
	aw = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aw)
	ax = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = P
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(av)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if w != 0 {
		goto l
	}
	ay = Fn10115(m, 472672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ay)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn9394(m, b+320, b+16, 2289984, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = R
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto n
	}
	Fn10056(m, c)
	a = m.M
n:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2480
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(p)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(t)
	goto h
j:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto m
}
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, e, f, d, k, I, l, J, n, o, K, L, p int32
	var N, O, q, P, r, Q, R, s, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	var c, t, u, ad, ae, v, w, x, g, af, ag, ah, y, z, ai, h int64
	var aj, ak, al, A, am, an, ao, ap, aq, i, ar, as, at, au, av, aw int64
	var ax, B, ay, az, aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, j, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, E, a3, a4 float64
	F = m.G0
	b = F - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 1)
	a = m.M
	d = e + f
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aU
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	k = base.I32_wrap_i64(t)
	if uint32(k) < 3 {
		l = k
		goto i
	}
	Fn10056(m, f)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	l = I
i:
	if l&127 != 67 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(e+J)))
	o = e + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+240)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	Fn10157(m, b+560, b+400, 6328, 4409376)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	aW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aW
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + L
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	aX = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aX
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn9876(m, b+480, b+384, b+368, b+352, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aY
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto e
	}
	Fn10056(m, f)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	q = e + O
	aZ = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aZ
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	Fn10157(m, b+576, b+320, 482208, 4409448)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	if h == 0 {
		goto f
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	r = base.I32_trunc_sat_f64_u(a0)
	if h != 7 {
		goto j
	}
	if r == 0 {
		goto f
	}
j:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn10113(m, Q+4489, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(R)
	s = base.I32_wrap_i64(h)
	if s == 81 {
		goto k
	}
	if s != 72 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	if S == 0 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn10157(m, b+480, b+160, 266656, 4410024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a1
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn9870(m, b+480, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*float64)(unsafe.Add(a, uint32(l0))) = a2
g:
	m.G0 = b + 2656
	return
a:
	return
h:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*float64)(unsafe.Add(a, uint32(l0))) = a4
	goto g
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn9629(m, b+480, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	Fn10157(m, b+496, b+48, 266656, 6249336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	Fn8778(m, b+432, b+304)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(B+-1) {
		goto o
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
	goto b
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9195(m, b+480, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
c:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	Fn10157(m, b+480, b+272, 266656, 4410096)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a3
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn9870(m, b+480, b+256, b+240, b+224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
o:
	if B == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	W = Fn10003(m, b+288)
	a = m.M
	if W == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var H, a, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad int32
	var c, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, g, au, av, aw, ax, e, h, ay, az, i, aA, aB, aC, aD int64
	var j, k, aE, aF, l, aG, aH, aI, aJ, n, o, aK, aL, p, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, q, d, r, s, t, u, aU, aV int64
	var v, w, aW, x, y, z, A, B, C, D, E, F, G float64
	H = m.G0
	a = H - 2672
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+624)) < 131073 {
		goto g
	}
	Fn8678(m, a+624)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = af
h:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ah
	Fn10157(m, a+592, a+400, 428544, 4035120)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(f+-1) {
		goto k
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+592))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(i+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+608))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto j
	}
c:
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ab == 0 {
		goto m
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	Fn10004(m, l0, a+16, a)
	b = m.M
n:
	m.G0 = a + 2672
	return
a:
	return
i:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = al
	Fn10157(m, a+576, a+368, 430904, 4035192)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = an
	Fn8719(m, a+544, a+352)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	Fn10157(m, a+560, a+336, 107328, 4035264)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = at
	Fn9881(m, a+528, a+320, a+304)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(g+-1) {
		goto o
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+528))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto d
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aj
	L = Fn10003(m, a+384)
	b = m.M
	if L == 0 {
		goto b
	}
	goto i
d:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ax
	Fn10157(m, a+544, a+272, 428544, 4035336)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e
	h = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = e
	if 1 < uint64(e+-1) {
		goto p
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+576))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto h
	}
	goto b
o:
	if g == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	R = Fn10003(m, a+288)
	b = m.M
	if R != 0 {
		goto b
	}
	goto d
p:
	if e == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = az
	T = Fn10003(m, a+256)
	b = m.M
	if T != 0 {
		goto h
	}
	goto b
e:
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	s = 4691532140519620608
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	u = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	Fn9118(m, a+480, a+96, a+80, a+64, a+48)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aV
	Fn10015(m, a+32)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aD
	Fn10157(m, a+544, a+224, 106808, 4035408)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	aE = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	Fn9881(m, a+512, a+208, a+192)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(l+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+512))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto f
	}
	goto e
l:
	if i == 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aB
	U = Fn10003(m, a+240)
	b = m.M
	if U == 0 {
		goto c
	}
	goto j
f:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aJ
	Fn10157(m, a+544, a+160, 102744, 4035480)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	aK = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aL
	Fn9881(m, a+496, a+144, a+128)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(p+-1) {
		goto r
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+496))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
	goto c
q:
	if l == 0 {
		goto f
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aH
	X = Fn10003(m, a+176)
	b = m.M
	if X != 0 {
		goto e
	}
	goto f
r:
	if p == 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	aa = Fn10003(m, a+112)
	b = m.M
	if aa != 0 {
		goto e
	}
	goto c
m:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aT
	goto n
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, s, c, e, ab, f, o, ac, t, u, v, ad, ae int32
	var af, w, ag, x, g, ah, h, p, ai, y, z, A, aj, ak, B, i int32
	var al, j, q, am, C, D, E, an, ao, F, ap, aq, ar, as int32
	var d, at, au, av, aw, G, H, I, ax, ay, k, az, aA, aB, aC, J int64
	var K, L, l, N, aD, aE, aF, aG, aH, aI, O, P, Q, n, R, aJ int64
	var aK, S, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, V int64
	var aY, aZ, W, X, r, a0, a1, a2, a3, a4 float64
	_ = ag
	Y = m.G0
	b = Y - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto l
	}
	e = s
m:
	if e == 0 {
		f = s
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ab
n:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ac
	u = o & 65535
	v = u << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	aZ = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aZ
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	Fn10157(m, b+480, b+304, 263400, 3612552)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(I+-1) {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+480))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto e
	}
b:
	F = c + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	a4 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn10157(m, b+464, b+112, 376, 3612768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Fn8763(m, b+352, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = 4688296415238029312
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn9218(m, b+448, b+80, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2560
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(aY)
	goto m
d:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	Fn9162(m, b+432, b+320, 245536, 3612480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
e:
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k != 1 {
		goto q
	}
	if base.F64_eq(r, float64(62)) != 0 {
		goto g
	}
	if base.F64_ne(r, float64(60)) != 0 {
		goto b
	}
r:
	B = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto s
	}
	i = B
t:
	if i == 0 {
		j = B
		goto u
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
u:
	if j == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(q)>>16) != j {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + am
	D = q & 65535
	E = D << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a3
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	Q = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9876(m, b+432, b+256, b+240, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
p:
	if I == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	af = Fn10003(m, b+288)
	a = m.M
	if af == 0 {
		goto b
	}
	goto e
j:
	if base.I32_wrap_i64(k) != 1 {
		goto b
	}
	if w != 60 {
		goto b
	}
	goto r
g:
	x = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto v
	}
	g = x
w:
	if g == 0 {
		h = x
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
x:
	if h == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(p)>>16) != h {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ai
	z = p & 65535
	A = z << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	a1 = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a1
y:
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	L = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn9876(m, b+432, b+176, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
q:
	w = base.I32_trunc_sat_f64_u(r)
	ag = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto j
	}
	if w != 62 {
		goto j
	}
	goto g
v:
	g = base.I32_trunc_sat_f64_u(a0)
	goto w
k:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn9162(m, b+432, b+192, 265416, 3612624)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto y
s:
	i = base.I32_trunc_sat_f64_u(a2)
	goto t
h:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn9162(m, b+432, b+272, 265416, 3612696)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, f, c, Q, R, S, T, n, U, o, g, V, p int32
	var W, X, Y, q, d, Z, aa, r, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, s, t, u, e, v, w, ak, al int32
	var x, y, z, A, am, B, an, ao, ap, aq, ar, as, C, h, at, au int64
	var av, aw, ax, ay, D, az, aA, aB, aC, E, aD, aE, aF, aG, aH, aI int64
	var aJ, F, aK, G, H, aL, aM, aN, I, J, i, aO, j, aP, aQ, aR int64
	var K, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, L, a2, a3, a4, a5, k, a6, l, a7 float64
	var a8 float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	aV = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aV
	y = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn9900(m, b+528, b+304, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aW
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn3494(m, b+480, R, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	aY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + T
	as = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	aZ = *(*float64)(unsafe.Add(a, uint32(n)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aZ
	Fn9120(m, b+464, 2)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a0
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9876(m, b+400, b+240, b+224, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	o = 2
	Fn9120(m, l0, o)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = f + base.I32_trunc_sat_f64_u(L)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if p != 0 {
		goto d
	}
	W = Fn10115(m, 601264)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(W)
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9394(m, b+400, b+176, 2355936, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+120))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = 5
	Fn9120(m, b+432, q)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = f + base.I32_trunc_sat_f64_u(a3)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Z)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = a2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if r != 0 {
		goto f
	}
	ab = Fn10115(m, 601296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ab)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn9394(m, b+400, b+144, 2356008, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn6919(m, b+400, ad, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a4
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn10157(m, b+496, b+80, 111736, 4568856)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Fn3492(m, b+480, ag, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn10157(m, b+400, b+48, 214592, 4568928)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+400, b+32, 128032, 4569000)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if i == 0 {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if i != 7 {
		j = i
		l = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = i
		l = k
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	t = f + s
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))))
	a6 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	j = aO
	l = a6
c:
	u = 5
	Fn9120(m, b+400, u)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	a7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(a7)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aR)
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693384474015039488
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a8
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if w != 0 {
		goto i
	}
	ak = Fn10115(m, 601352)
	a = m.M
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ak)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9394(m, b+400, b+16, 2356080, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	m.G0 = b + 2592
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto g
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto j
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, f, c, Q, R, S, T, n, U, o, g, V, p int32
	var W, X, Y, q, d, Z, aa, r, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, s, t, u, e, v, w, ak, al int32
	var x, y, z, A, am, B, an, ao, ap, aq, ar, as, C, h, at, au int64
	var av, aw, ax, ay, D, az, aA, aB, aC, E, aD, aE, aF, aG, aH, aI int64
	var aJ, F, aK, G, H, aL, aM, aN, I, J, i, aO, j, aP, aQ, aR int64
	var K, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, L, a2, a3, a4, a5, k, a6, l, a7 float64
	var a8 float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	aV = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aV
	y = 4683467635046744064
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn9900(m, b+528, b+304, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aW
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn3494(m, b+480, R, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	aY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + T
	as = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	aZ = *(*float64)(unsafe.Add(a, uint32(n)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aZ
	Fn9120(m, b+464, 2)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a0
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9876(m, b+400, b+240, b+224, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	o = 2
	Fn9120(m, l0, o)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = f + base.I32_trunc_sat_f64_u(L)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if p != 0 {
		goto d
	}
	W = Fn10115(m, 601408)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(W)
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9394(m, b+400, b+176, 2356152, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+120))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = 5
	Fn9120(m, b+432, q)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = f + base.I32_trunc_sat_f64_u(a3)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Z)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = a2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if r != 0 {
		goto f
	}
	ab = Fn10115(m, 601440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ab)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn9394(m, b+400, b+144, 2356224, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn6919(m, b+400, ad, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a4
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn10157(m, b+496, b+80, 111736, 4569144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Fn3492(m, b+480, ag, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn10157(m, b+400, b+48, 214592, 4569216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+400, b+32, 128032, 4569288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if i == 0 {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if i != 7 {
		j = i
		l = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = i
		l = k
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	t = f + s
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))))
	a6 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	j = aO
	l = a6
c:
	u = 5
	Fn9120(m, b+400, u)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	a7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(a7)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aR)
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693384474015039488
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a8
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if w != 0 {
		goto i
	}
	ak = Fn10115(m, 601496)
	a = m.M
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ak)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9394(m, b+400, b+16, 2356296, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	m.G0 = b + 2592
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto g
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto j
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, d, e, K, l, n, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, o, Y, Z, aa, p, ab, ac, q, ad, ae, f int32
	var g, r, af, ag, ah int32
	var c, s, t, ai, h, aj, ak, al, am, u, an, ao, ap, aq, v, w int64
	var x, y, ar, as, at, au, i, av, aw, ax, ay, z, az, aA, aB, A int64
	var aC, aD, B, aE, aF, aG, aH, aI, C, aJ, aK, aL, aM, j, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var k, aZ, D, E, a0, a1, a2, a3, F, G, a4, a5 float64
	H = m.G0
	b = H - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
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
	s = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = k
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	n = d + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	aZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	Fn10157(m, b+592, b+400, 221496, 3668928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	Fn9870(m, b+672, b+384, b+368, b+352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(u+-1) {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+672))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = k
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + X
	z = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	a1 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	Fn10157(m, b+608, b+192, 220952, 3669144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	p = d + aa
	a2 = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a2
	A = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn10157(m, b+560, b+176, 6328, 3669216)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	q = d + ac
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	a3 = *(*float64)(unsafe.Add(a, uint32(q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a3
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(B+-1) {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+672))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn9876(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	Fn9551(m, b+656, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = Fn10113(m, R+2545, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(S)
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	T = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a0))+12))
	if T == Q {
		goto j
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn10157(m, b+464, b+304, 167048, 3669072)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn9870(m, b+624, b+288, b+272, b+256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	if u == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	O = Fn10003(m, b+336)
	a = m.M
	if O == 0 {
		goto b
	}
	goto e
j:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	Fn9190(m, b+624, b+240, b+224, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	f = Fn10049(m, ae, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn10109(m, f, r, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(f)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn9309(m, b+528, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
h:
	if B == 0 {
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	ad = Fn10003(m, b+160)
	a = m.M
	if ad == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, j, d, I, J, K, L, N, O, P, l, c, n int32
	var Q, R, S, T, U, V int32
	var e, o, p, W, X, Y, Z, q, aa, ab, ac, ad, r, ae, af, ag int64
	var ah, s, t, h, ai, aj, ak, al, k, am, u, v, f, w, an, x int64
	var y, g, z, ao, ap, A, aq, ar, as, at, au, av, aw, ax, ay, B int64
	var i, C, az, aA, aB, aC, aD, aE, D int64
	var aF, aG, aH, E, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	aF = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aF
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	aG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Fn9876(m, b+688, b+416, b+400, b+384, b+368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto e
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto c
	}
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	Fn10157(m, b+640, b+352, 111736, 5859744)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	E = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Fn10157(m, b+624, b+336, 139696, 5859816)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn10157(m, b+576, b+320, 622176, 5859888)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aK = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aK
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	aL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	Fn9876(m, b+576, b+304, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto f
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = E
	u = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	Fn8869(m, b+576, b+240, b+224, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	aO = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Fn8869(m, b+576, b+192, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	l = 6
	Fn9120(m, b+608, l)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	c = j + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aI
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aO
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aP
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	if n != 0 {
		goto g
	}
	Q = Fn10115(m, 842256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn9394(m, b+576, b+144, 2538816, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn9901(m, b+576, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aR
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	aS = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn9933(m, b+576, b+64, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2752
		return
	}
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto h
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, g, L, N, n, O, o, d int32
	var P, p, Q, R, S, q, T, r, e, U, s, V, W, X, h, i int32
	var t, u, Y, Z, l, v, aa, w, f, ab, x, ac, ad, ae int32
	var c, af, ag, ah, ai, j, aj, ak, al, am, an, ao, y, ap, aq, ar int64
	var as, z, at, au, av, aw, ax, ay, az, aA, aB, A, aC, aD, aE, aF int64
	var aG, B, aH, aI, aJ, aK, aL, C, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW int64
	var k, aX, aY, aZ, a0, a1, a2, a3, a4, a5 float64
	D = m.G0
	b = D - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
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
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn10157(m, b+528, b+336, 3152, 5618904)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	k = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn10157(m, b+512, b+320, 102760, 5618976)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn9164(m, b+416, b+304, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(aX, float64(0)) != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn10157(m, b+416, b+272, 710344, 5619048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	if base.I32_wrap_i64(y) != 72 {
		goto d
	}
	K = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	L = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aY))+12))
	if L == K {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn10157(m, b+416, b+160, 111680, 5619120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aZ
	n = g + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+448, o)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = g + base.I32_trunc_sat_f64_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(j)
	P = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(P)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4685522897156964352
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if p != 0 {
		goto f
	}
	Q = Fn10115(m, 757344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Q)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn9394(m, b+416, b+144, 2503176, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn9870(m, b+496, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	m.G0 = b + 2592
	return
a:
	return
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn10157(m, b+464, b+256, 111680, 6309312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = 4
	Fn9120(m, b+432, w)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = l + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(j)
	ab = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4685522897156964352
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	if x != 0 {
		goto h
	}
	ac = Fn10115(m, 908944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn9394(m, b+416, b+240, 5619192, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn9870(m, b+416, b+208, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	q = g + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = 4
	Fn9120(m, b+464, r)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = g + base.I32_trunc_sat_f64_u(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(j)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4685522897156964352
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if s != 0 {
		goto j
	}
	V = Fn10115(m, 757392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(V)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9394(m, b+416, b+64, 2503248, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	h = Fn10049(m, X, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn10109(m, h, u, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(h)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn9301(m, b+496, b+t, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto i
}
func Fn4504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, U, V, i, q, l, c, r, W, X int32
	var s, Y, n, Z, aa, ab, t, ac, ad, e, ae, af, ag, ah, u, o int32
	var ai, aj, h, ak int32
	var d, al, am, an, ao, ap, aq, v, w, ar, as, at, au, f, av, aw int64
	var ax, ay, g, x, y, az, aA, z, A, aB, B, aC, C, D, E, F int64
	var aD, aE, aF, aG, G, H, aH, aI, aJ, aK, aL, aM, aN, aO, j, aP int64
	var aQ, aR, I int64
	var aS, aT, p, J, K, L, k, aU, N float64
	O = m.G0
	b = O - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+464)) < 131073 {
		goto i
	}
	Fn8678(m, b+464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn10157(m, b+448, b+256, 268120, 6099072)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn10157(m, b+432, b+240, 143416, 6099144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn9920(m, b+416, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	w = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if w == 72 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	Fn9115(m, b+400, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn10116(m, b+192)
	a = m.M
l:
	V = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = base.I32_trunc_sat_f64_u(aS)
	l = i + q
	c = V
b:
	if w != 72 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if r <= c {
		goto j
	}
	if uint32(r) <= uint32(c) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(W) <= uint32(c) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+X+c<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	if base.I32_wrap_i64(A) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(q)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn9424(m, b+368, b+144, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	e = c + 1
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn10157(m, b+304, b+128, 268120, 6099216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn10157(m, b+352, b+112, 111736, 6099288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	Fn10157(m, b+336, b+96, 268120, 6099360)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn10157(m, b+320, b+80, 111736, 6099432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	L = *(*float64)(unsafe.Add(a, uint32(b)+320))
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if H != 1 {
		goto p
	}
	if G != 1 {
		c = e
		goto b
	}
	if base.F64_ne(K, L) != 0 {
		c = e
		goto b
	}
	h = 1
	k = float64(1)
	j = 2
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aP != 0 {
		goto q
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto r
	}
q:
	Fn10117(m)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9116(m, b+304, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
r:
	if h != 0 {
		goto s
	}
	I = 2
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	if h != 0 {
		goto u
	}
	N = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2512
	return
a:
	return
j:
	h = 0
	k = float64(0)
	j = 0
	goto f
w:
	h = 1
	k = float64(1)
	j = 2
	goto f
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	goto d
m:
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn9207(m, b+304, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	aT = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = i + base.I32_trunc_sat_f64_u(aT)
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(Z) < 3 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aa) <= 2 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+ab)+16))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(y+-1) {
		goto y
	}
	p = float64(0)
	J = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(J, p)|base.F64_lt(J, p) != 1 {
		e = c
		goto e
	}
	h = 0
	k = p
	j = 0
	goto f
n:
	if f&4398046511104 != 0 {
		s = b + 304
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	goto h
x:
	if g&4398046511104 != 0 {
		t = b + 272
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
y:
	if y == 0 {
		e = c
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	ac = Fn10003(m, b+160)
	a = m.M
	if ac != 0 {
		goto j
	}
	e = c
	goto e
p:
	u = base.I32_wrap_i64(G)
	o = base.I32_wrap_i64(H)
	if o&-129 != 67 {
		goto z
	}
	if u&-129 == 67 {
		goto A
	}
z:
	if o != u {
		c = e
		goto b
	}
	if o != 4 {
		goto B
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	ai = Fn10146(m, b+64, b+48)
	a = m.M
	if ai != 0 {
		c = e
		goto b
	}
k:
	goto w
A:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aj = Fn10130(m, b+32, b+16)
	a = m.M
	if aj == 0 {
		c = e
		goto b
	}
	goto k
B:
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(L) {
		c = e
		goto b
	}
	goto k
s:
	I = j
	goto t
u:
	N = k
	goto v
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, A, B, h, C, D, E, F, e, d, G, H int32
	var I, J, i, K, L, N, O, P, Q, R, j, S, k, l, T, U int32
	var V, n, W int32
	var c, X, Y, Z, aa, o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, p, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, q, aB, aC, aD, aE, aF, r, f, aG, aH, aI, s, g, aJ, aK int64
	var aL, aM, aN, aO, aP, t, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, u, a0, v, a1, a2, a3, a4, a5 float64
	w = m.G0
	b = w - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Fn10157(m, b+672, b+448, 743256, 5640288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	A = Fn10129(m, b+432, 683032, 8)
	a = m.M
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	h = B + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	Fn10157(m, b+624, b+416, 721248, 5640360)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	Fn10157(m, b+608, b+400, 721928, 5640432)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Fn10157(m, b+576, b+384, 455464, 5640504)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn9876(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	m.G0 = b + 2736
	return
a:
	return
e:
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a0
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn10157(m, b+640, b+304, 721248, 5640576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn10157(m, b+624, b+288, 721928, 5640648)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+592, b+272, 455464, 5640720)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9876(m, b+560, b+256, b+240, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if i != 33 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	if K != 0 {
		v = float64(87832)
		goto g
	}
	L = Fn9365(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = base.F64_convert_i32_u(L)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = v
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn9164(m, b+512, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(a1, float64(0)) != 0 {
		goto b
	}
h:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn10157(m, b+544, b+48, 54560, 6310680)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + V
	a5 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn9870(m, b+512, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aW
i:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto d
j:
	if i != 32 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(k)
	l = e + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn8768(m, b+512, b+176, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + R
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a3
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	P = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9034(m, b+512, b+192, 32, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, d, Q, c, R, S, T, k, U, V, W, l, X int32
	var Y, Z, n, aa, ab, ac, o, ad, ae, af, p, ag, ah, ai, aj, q int32
	var r, ak, al, am, an int32
	var ao, s, e float64
	var h, t, ap, aq, i, u, ar, as, j, v, at, au, w, x, av, aw int64
	var y, z, ax, ay, A, B, C, az, aA, D, E, aB, aC, F, G, aD int64
	var aE, H, I, J, K, f, L, aF, aG, g int64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = Q + base.I32_trunc_sat_f64_u(ao)
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	switch R + -3 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	case 9:
		goto j
	case 12:
		goto k
	}
a:
	H = 4694120047294021632
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = I
	J = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn9118(m, b+2576, b+64, b+48, b+32, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn10015(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2592
	return
d:
	g = 7
	e = float64(0)
	goto b
h:
	if d != 195 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = ai
m:
	r = q & 65535
	if r == 82 {
		goto n
	}
	if r != 70 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = 4683902491895529472
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	ak = Fn10130(m, b+288, b+272)
	a = m.M
	if ak != 0 {
		goto d
	}
	goto a
g:
	if d != 195 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ae
p:
	if p != 67 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	z = 4693357261102252032
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	A = 7
	s = float64(0)
	ag = Fn10130(m, b+256, b+240)
	a = m.M
	if ag != 0 {
		g = A
		e = s
		goto b
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	C = 4693568092456878080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	ah = Fn10130(m, b+224, b+208)
	a = m.M
	if ah == 0 {
		goto a
	}
	g = A
	e = s
	goto b
f:
	if d != 195 {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = ab
r:
	if o != 76 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = 4693358291894403072
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ad = Fn10130(m, b+192, b+176)
	a = m.M
	if ad == 0 {
		goto a
	}
	goto d
k:
	if d != 195 {
		goto s
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = Y
t:
	if n != 72 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	v = 4693525348942348288
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	aa = Fn10130(m, b+160, b+144)
	a = m.M
	if aa == 0 {
		goto a
	}
	g = j
	e = float64(135696)
	goto b
j:
	if d != 195 {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = V
v:
	if l != 72 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	u = 4693525074064441344
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	X = Fn10130(m, b+128, b+112)
	a = m.M
	if X == 0 {
		goto a
	}
	g = i
	e = float64(594888)
	goto b
i:
	if d != 195 {
		goto w
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = S
x:
	if k != 72 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	t = 4693525211503394816
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	U = Fn10130(m, b+96, b+80)
	a = m.M
	if U == 0 {
		goto a
	}
	g = h
	e = float64(595008)
	goto b
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = T
	goto x
u:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = W
	goto v
s:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = Z
	goto t
q:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ac
	goto r
o:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = af
	goto p
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aj
	goto m
n:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = 4693349152203997184
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	al = Fn10130(m, b+320, b+304)
	a = m.M
	if al != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, Q, k, j, c, l, R, S int32
	var T, U, V, W, X, Y, Z, n, d, o, aa, ab int32
	var p, q, ac, ad, ae, r, s, f, t, u, v, w, g, x, af, y int64
	var z, h, A, ag, B, C, i, D, ah, ai, E, aj, ak, al, e, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var F, aD, aE, aF int64
	var aG, G, aH, aI, aJ, aK, aL, aM, aN, aO, aP float64
	_ = V
	H = m.G0
	b = H - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	Fn10157(m, b+720, b+400, 127048, 5175528)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	Fn10157(m, b+704, b+384, 622128, 5175600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+704))
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	s = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	Fn8869(m, b+704, b+368, b+352, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	aH = *(*float64)(unsafe.Add(a, uint32(b)+704))
	af = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Fn8869(m, b+704, b+320, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	aI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Fn9121(m, b+704, b+272, b+256, b+240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Fn9121(m, b+704, b+224, b+208, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	k = 6
	Fn9120(m, b+704, k)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+704))
	c = j + base.I32_trunc_sat_f64_u(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aG
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aH
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aI
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aJ
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aK
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if l != 0 {
		goto c
	}
	R = Fn10115(m, 680528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(R)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn9394(m, b+464, b+176, 2437656, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if T == 6 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = Fn10113(m, U+8187, l1)
	a = m.M
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	am = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn5887(m, b+464, b+144, l1, b+128, b+112, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn10157(m, b+464, b+64, 680472, 2439456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aM = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	Fn10157(m, b+464, b+48, 680440, 2439528)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn10157(m, b+464, b+32, 680504, 2439600)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	n = 3
	Fn9120(m, l0, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = j + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aM
	aP = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aP
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if o != 0 {
		goto f
	}
	aa = Fn10115(m, 682248)
	a = m.M
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aa)
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9394(m, b+464, b+16, 2439672, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	m.G0 = b + 2784
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto g
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, r, c, e, T, f, n, U, s, t, u, V, W int32
	var X, Y, v, g, Z, h, o, aa, w, x, y, ab, z, i, ac, j int32
	var p, ad, A, B, C, ae, af, ag, ah, ai, D, k, aj, l, q, ak int32
	var E, F, G, al, am, an, ao int32
	var d, ap, aq, ar, as, H, I, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, J, K, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, L, N, O, P, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi float64
	Q = m.G0
	b = Q - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + U
	t = n & 65535
	u = t << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	bc = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bc
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn9881(m, b+448, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	Fn9166(m, b+432, b+256, 111736, b+240, 3244920, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	v = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD == 7 {
		goto m
	}
	g = v
n:
	if g == 0 {
		h = v
		goto o
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Z
o:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + aa
	x = o & 65535
	y = x << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	be = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = be
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	z = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto q
	}
	i = z
r:
	if i == 0 {
		j = z
		goto s
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ac
s:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ad
	B = p & 65535
	C = B << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	bg = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bg
t:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn9881(m, b+368, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn9876(m, b+352, b+160, b+144, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ah == 0 {
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn9166(m, b+336, b+96, 127048, b+80, 3245136, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	D = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto v
	}
	k = D
w:
	if k == 0 {
		l = D
		goto x
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aj
x:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + ak
	F = q & 65535
	G = F << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	bi = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bi
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = 4681619905756266496
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bb)
	goto i
c:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn9162(m, b+336, b+304, 269720, 3244848)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
u:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(bd)
	goto n
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9162(m, b+336, b+224, 282600, 3244992)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bf)
	goto r
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn9162(m, b+336, b+208, 244960, 3245064)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto t
v:
	k = base.I32_trunc_sat_f64_u(bh)
	goto w
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9162(m, b+336, b+64, 245008, 3245208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, e, l, p, q, D, E, F, G, H, r, n int32
	var I, J, d, s, K, L, t, N, O, P, Q, R, S, T, U, V int32
	var W, X int32
	var c, u, Y, Z, aa, f, ab, ac, ad, g, ae, af, ag, ah, ai, aj int64
	var ak, al, o, am, an, ao, ap, aq, ar, as, at, h, au, av, aw, ax int64
	var ay, az, aA, aB, v, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, i, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var w, a2, a3, j, a4, k, a5, x, y float64
	z = m.G0
	b = z - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	C = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, C, 1)
	a = m.M
	p = e + l
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = w
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(u)
	q = base.I32_wrap_i64(u)
	if uint32(q) < 3 {
		goto j
	}
	Fn10056(m, l)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto k
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(a2))))
	f = 1
	j = base.F64_convert_i32_u(E)
l:
	if q != 72 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(w))))
	k = base.F64_convert_i32_u(G)
	g = 1
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f
	if f != 1 {
		goto o
	}
	d = base.B2i32(g == 1) & base.F64_eq(j, k)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a5)
	if o != 7 {
		goto p
	}
	if s == 0 {
		goto g
	}
p:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = Fn10113(m, K+7223, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(L)
	t = base.I32_wrap_i64(o)
	if t == 81 {
		goto q
	}
	if t != 72 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	if N == 0 {
		goto s
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn10157(m, b+480, b+160, 269488, 5215992)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
t:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
f:
	m.G0 = b + 2624
	return
a:
	return
k:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	Fn9872(m, b+2608, b+400)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	f = aa
	j = a3
	goto l
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn9872(m, b+2608, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	k = a4
	g = ad
	goto n
o:
	r = base.I32_wrap_i64(g)
	n = base.I32_wrap_i64(f)
	if n&-129 != 67 {
		goto u
	}
	if r&-129 == 67 {
		ae = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+2608))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+2616))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
		I = Fn10130(m, b+336, b+320)
		a = m.M
		d = I
		goto b
	}
u:
	if n != r {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto f
	}
	if n == 4 {
		ai = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+2608))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+2616))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
		J = Fn10146(m, b+368, b+352)
		a = m.M
		d = base.B2i32(J == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto b
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	goto h
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn9051(m, b+496, b+208, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
g:
	Fn10017(m, 42, 97192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	Fn10157(m, b+464, b+48, 269488, 6281592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	Fn9870(m, b+512, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
q:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	Fn8778(m, b+432, b+304)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(v+-1) {
		goto v
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+432))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto d
	}
	goto c
s:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Fn9187(m, b+496, b+96, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto t
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	Fn10157(m, b+480, b+272, 269488, 5216064)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn9870(m, b+496, b+256, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
v:
	if v == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	R = Fn10003(m, b+288)
	a = m.M
	if R == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn6755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, l, g, h, L, i, k, N, n, o, p, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var j, af, ag, ah, ai, aj, q, ak, e, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, r, aw, ax, ay, az, s, aA, aB, aC, aD, t, aE int64
	var aF, aG, u, aH, aI, aJ, aK, aL, v, aM, w, aN, aO, aP, x, aQ int64
	var aR, aS, y, aT, aU, aV, c, z, aW, aX, aY, aZ, A, a0, a1, a2 int64
	var a3, a4, f, B, C, a5, D, E, a6, d, F, G, H, a7 float64
	I = m.G0
	b = I - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+384)) < 131073 {
		goto e
	}
	Fn8678(m, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 7 {
		goto n
	}
	h = l
o:
	if h == 0 {
		i = l
		goto p
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = L
p:
	if i == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(k)>>16) != i {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	n = g + N
	o = k & 65535
	p = o << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ag
	a4 = *(*float64)(unsafe.Add(a, uint32(n+p+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = a4
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	q = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	e = 0
	f = float64(0)
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	Fn10157(m, l0, b+272, 130592, 3712632)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Q = Fn10129(m, b+256, 130592, 3)
	a = m.M
	if Q != 0 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn10157(m, b+336, b+224, 430920, 3712704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	S = Fn10129(m, b+208, 136208, 10)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn10157(m, b+2432, b+192, 428544, 3712776)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	r = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	if S != 0 {
		goto g
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w == 0 {
		c = e
		d = f
		goto b
	}
	if w != 7 {
		goto s
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		c = e
		d = f
		goto b
	}
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn10157(m, b+2432, b+96, 217728, 3712992)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	x = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn9881(m, b+304, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(y+-1) {
		goto t
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	c = e
	d = f
b:
	z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(z+-1) {
		goto u
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto i
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	if c == 0 {
		goto v
	}
w:
	if c != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto k
	}
v:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
x:
	m.G0 = b + 2448
	return
a:
	return
n:
	h = base.I32_trunc_sat_f64_u(a3)
	goto o
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	Fn9162(m, b+2432, b+288, 430584, 3712560)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto q
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10157(m, b+2432, b, 268120, 3713064)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*float64)(unsafe.Add(a, uint32(l0))) = a7
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	goto w
g:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn10157(m, b+2432, b+176, 105664, 3712848)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	t = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn9881(m, b+320, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto z
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto l
	}
	goto c
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	Fn10157(m, b+2432, b+240, 428544, 3712776)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	s = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	goto g
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn10157(m, b+2432, b+112, 428544, 3712920)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	v = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	goto c
z:
	if u == 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	X = Fn10003(m, b+128)
	a = m.M
	if X == 0 {
		goto c
	}
	goto l
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = aV
	d = a6
	goto b
t:
	if y == 0 {
		c = e
		d = f
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	ab = Fn10003(m, b+48)
	a = m.M
	if ab == 0 {
		c = e
		d = f
		goto b
	}
	goto h
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	if 1 < uint64(c+-1) {
		goto A
	}
	H = float64(0)
	if base.F64_gt(d, H)|base.F64_lt(d, H) != 1 {
		e = c
		f = d
		goto d
	}
m:
	goto y
u:
	if z == 0 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	ac = Fn10003(m, b+32)
	a = m.M
	if ac == 0 {
		goto j
	}
	goto i
A:
	if c == 0 {
		e = c
		f = d
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	ad = Fn10003(m, b+16)
	a = m.M
	if ad == 0 {
		e = c
		f = d
		goto d
	}
	goto m
	goto m
}
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, e, c, I, J, K, L, N, O, P, i, g, Q int32
	var R, S, T, U, V, W, X int32
	var f, j, k, l, Y, Z, n, o, aa, ab, p, q, ac, ad, r, s int64
	var ae, af, t, u, v, ag, ah, ai, aj, w, x, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, h, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, y, z, aN, aO, A, B, aP int64
	var aQ int64
	var d, C, D, aR, E float64
	_, _ = I, J
	F = m.G0
	b = F - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+592)) < 131073 {
		goto g
	}
	Fn8678(m, b+592)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	d = *(*float64)(unsafe.Add(a, uint32(l5)))
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j != 1 {
		goto i
	}
	if base.F64_eq(d, float64(17)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(130)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(112)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(222)) != 0 {
		goto f
	}
c:
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn10157(m, b+464, b+64, 127936, 3794280)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	if base.B2i32(h == 0) == 0 {
		goto j
	}
	E = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = E
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2640
	return
e:
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto m
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
n:
	if t == 0 {
		goto o
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	Fn10157(m, b+576, b+320, 111656, 3794352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	V = Fn10154(m, b+304, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto a
b:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn10157(m, b+576, b+144, 129200, 3794208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if x != 1 {
		goto r
	}
	if w != 1 {
		goto d
	}
	if base.F64_ne(D, C) != 0 {
		goto d
	}
	goto c
f:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	l = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	K = Fn10154(m, b+416, b+400)
	a = m.M
	if K != 0 {
		goto c
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	o = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	L = Fn10154(m, b+384, b+368)
	a = m.M
	if L != 0 {
		goto h
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	q = 4638848353679966208
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	N = Fn10154(m, b+352, b+336)
	a = m.M
	if N != 0 {
		goto h
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	O = Fn10154(m, b+240, b+224)
	a = m.M
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if O == 0 {
		goto n
	}
	if t == 0 {
		goto p
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto a
i:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(j)
	I = base.B2i32(c != 1)
	if c != 1 {
		goto s
	}
	if e == 17 {
		goto b
	}
s:
	if c != 1 {
		goto t
	}
	if e == 130 {
		goto b
	}
t:
	J = base.B2i32(c != 1)
	if c != 1 {
		goto u
	}
	if e == 112 {
		goto b
	}
u:
	if c != 1 {
		goto f
	}
	if e == 222 {
		goto c
	}
	goto f
r:
	i = base.I32_wrap_i64(w)
	g = base.I32_wrap_i64(x)
	if g&-129 != 67 {
		goto v
	}
	if i&-129 == 67 {
		goto w
	}
v:
	if g != i {
		goto d
	}
	if g != 4 {
		goto x
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Q = Fn10146(m, b+128, b+112)
	a = m.M
	if Q != 0 {
		goto d
	}
	goto c
x:
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(C) {
		goto d
	}
	goto c
w:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	R = Fn10130(m, b+96, b+80)
	a = m.M
	if R != 0 {
		goto c
	}
	goto d
j:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = base.F64_convert_i32_u(base.B2i32(h != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0))
	goto k
l:
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto a
q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, N, O, P, e, h, c, Q, R, S, i, T, U int32
	var V, j, W, X, Y, k, Z, aa, ab, l, n, ac, ad, ae, af, ag int32
	var o, ah, ai, aj int32
	var d, p, ak, al, q, r, am, an, ao, ap, s, aq, ar, t, u, as int64
	var at, v, w, au, av, x, y, aw, ax, z, A, ay, az, B, aA, aB int64
	var aC, aD, C, D, aE, aF, E, F, aG, f, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU int64
	var G, H, aV, aW, g, I, aX float64
	J = m.G0
	b = J - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto e
	}
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	Fn10157(m, b+592, b+368, 97528, 2660352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = h + base.I32_trunc_sat_f64_u(aV)
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Q + -11 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 6:
		goto l
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto m
	}
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2656
	return
b:
	return
e:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto n
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if p == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	N = Fn10003(m, b+384)
	a = m.M
	if N != 0 {
		goto h
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(E == 0) == 0 {
		goto o
	}
	g = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	I = float64(0)
	if base.F64_gt(g, I)|base.F64_lt(g, I) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	o = h + l1
	aX = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aX
	F = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn10157(m, b+544, b+160, 6328, 2660496)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
i:
	if e != 195 {
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aa
t:
	n = l & 65535
	if n == 80 {
		goto u
	}
	if n != 86 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	z = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	ac = Fn10130(m, b+288, b+272)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto d
k:
	if e != 195 {
		goto v
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = X
w:
	if k != 79 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	x = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Z = Fn10130(m, b+256, b+240)
	a = m.M
	if Z != 0 {
		goto d
	}
	goto a
j:
	if e != 195 {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = U
y:
	if j != 65 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	v = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	W = Fn10130(m, b+224, b+208)
	a = m.M
	if W != 0 {
		goto d
	}
	goto a
l:
	if e != 195 {
		goto z
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = R
A:
	if i != 65 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	t = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	T = Fn10130(m, b+192, b+176)
	a = m.M
	if T != 0 {
		goto d
	}
	goto a
z:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = S
	goto A
x:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = V
	goto y
v:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = Y
	goto w
s:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ab
	goto t
u:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	B = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	ad = Fn10130(m, b+352, b+336)
	a = m.M
	if ad == 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	Fn10157(m, b+576, b+320, 98312, 2660424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	af = Fn10129(m, b+304, 105496, 7)
	a = m.M
	if af != 0 {
		goto d
	}
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
o:
	aW = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(E == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aW) == 0))
	goto p
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto c
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, g, c, e, y, h, z, A, B, i, C, D, E int32
	var F, G, H, I, d, J, K, L, N, O, P, Q, R, S, j, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var f, k, l, ae, af, ag, ah, ai, aj, ak, al, am, n, an, o, p int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var q, aU, aV, aW, aX, aY, r, s, t, aZ, a0, a1, a2, a3, a4, a5 int64
	var u int64
	var a6, a7, a8, a9 float64
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 1)
	a = m.M
	e = g + c
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a6
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = g + y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[42]))))
	a7 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn10157(m, b+480, b+400, 127168, 5829936)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn9876(m, b+448, b+384, b+368, b+352, b+336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	i = g + B
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2816)))
	a8 = *(*float64)(unsafe.Add(a, uint32(i)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn10157(m, b+448, b+320, 127168, 5830008)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn9876(m, b+448, b+304, b+288, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	Fn10157(m, b+496, b+240, 644304, 5830080)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9166(m, b+448, b+224, 644304, b+208, 5830152, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	J = Fn10113(m, d+7072, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(J)
	if H == I {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9166(m, b+448, b+192, 56584, b+176, 5830296, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = Fn10113(m, d+7073, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(N)
	if L == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	Fn9166(m, b+448, b+160, 838824, b+144, 5830440, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = Fn10113(m, d+7074, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Q)
	if P == 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9166(m, b+448, b+128, 56576, b+112, 5830584, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	S = Fn10113(m, d+7075, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(S)
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	j = base.I32_wrap_i64(q)
	if j == 72 {
		goto h
	}
	if j == 0 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn9166(m, b+464, b+48, 352, b+32, 5830728, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = Fn10113(m, d+7076, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ab)
	if aa == 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+448, b+16, 220952, b, 5830872, 1)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2560
		return
	}
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a9))
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn9083(m, b+448, b+96, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
g:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, c, h, i, l, O, P, j, d, n, Q, R, S int32
	var k, e, o, T, U, V, W, p, X, Y, Z, aa, ab, q, f, ac int32
	var r, ad, ae, af, ag, ah int32
	var g, s, t, u, ai, aj, ak, al, am, an, v, w, ao, ap, aq, x int64
	var y, ar, as, at, au, av, aw, ax, z, ay, az, aA, A, B, aB, aC int64
	var aD, aE, aF, aG, C, D, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, F, aU, aV, aW, G, H, aX, aY, aZ, a0, I int64
	var a1, J, a2, a3, a4, a5, a6 float64
	K = m.G0
	b = K - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	i = c + h
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = a1
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(s)
	l = base.I32_wrap_i64(s)
	if uint32(l) < 3 {
		goto c
	}
	Fn10056(m, h)
	a = m.M
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = 4694348883151552512
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	Fn9166(m, b+544, b+352, 368, b+336, 5518536, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn10157(m, b+480, b+320, 721928, 5518608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	J = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = J
	j = 2
	Fn9120(m, b+512, j)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = c + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if n != 0 {
		goto e
	}
	Q = Fn10115(m, 742680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Q)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn9394(m, b+480, b+304, 2489784, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = 4694448526392819712
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn9304(m, b+480, b+272, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = 2
	Fn9120(m, b+528, k)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = c + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if o != 0 {
		goto g
	}
	T = Fn10115(m, 742712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(T)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn9394(m, b+480, b+224, 2489856, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	B = 4694349020590505984
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn9304(m, b+480, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	p = c + W
	C = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[46]))))
	a5 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn8818(m, b+480, b+144, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	Y = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Y == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn9166(m, b+480, b+96, 392, b+80, 5518680, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn10113(m, aa+5967, h)
	a = m.M
	q = 2
	Fn9120(m, b+480, q)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = c + base.I32_trunc_sat_f64_u(a6)
	ac = 518
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(ab)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if r != 0 {
		goto j
	}
	ad = Fn10115(m, 742744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ad)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn9394(m, b+480, b+64, 2489928, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9304(m, b+480, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 2608
		return
	}
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l == 0 {
		goto l
	}
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto h
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto k
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, t, c, e, f, g, V, h, n, W, u, v, w int32
	var X, Y, Z, aa, o, ab, ac, ad, ae, af, x, i, ag, j, p, ah int32
	var y, z, A, ai, aj, ak, al, am, k, an, l, q, ao, B, C, D int32
	var ap, aq, ar int32
	var d, E, as, at, au, av, F, G, aw, ax, H, ay, az, aA, aB, I int64
	var aC, aD, aE, aF, aG, aH, J, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, K, L, N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, s, a1 int64
	var a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, O, P, Q, R, bb, bc, bd, be float64
	S = m.G0
	b = S - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, t, 2)
	a = m.M
	f = c + e
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a7
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto k
	}
	g = 0
l:
	if g == 0 {
		h = t
		goto m
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
m:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + W
	v = n & 65535
	w = v << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	a9 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a9
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	Fn9881(m, b+384, b+272, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ba
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Z = Fn10129(m, b+240, 108368, 17)
	a = m.M
	if Z == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(I+-1) {
		goto q
	}
	O = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = float64(0)
	o = base.F64_gt(O, P) | base.F64_lt(O, P)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(o)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ab == 0 {
		goto r
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	Fn9166(m, b+336, b+208, 146256, b+192, 3514560, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(J+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto f
	}
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9907(m, b+304, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	x = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto t
	}
	i = x
u:
	if i == 0 {
		j = x
		goto v
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ag
v:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[50])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ah
	z = p & 65535
	A = z << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	bc = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bc
w:
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn10113(m, ak+2259, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(al)
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9870(m, b+304, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto x
	}
	k = 0
y:
	if k == 0 {
		l = aj
		goto z
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = an
z:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[51])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	B = c + ao
	C = q & 65535
	D = C << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	be = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = be
i:
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = b + 2448
		return
	}
a:
	return
k:
	g = base.I32_trunc_sat_f64_u(a8)
	goto l
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn9162(m, b+304, b+288, 244960, 3514488)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.B2i32(I == 0) != 0 {
		o = 0
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aa = Fn10003(m, b+224)
	a = m.M
	o = aa
	goto e
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn9907(m, b+304, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	if J == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	ad = Fn10003(m, b+176)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto f
t:
	i = base.I32_trunc_sat_f64_u(bb)
	goto u
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn9162(m, b+304, b+128, 306832, 3514632)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(bd)
	goto y
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9162(m, b+304, b+64, 245008, 3514776)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, k, v, Z, aa, ab, w, x, y, z, A, l, ac int32
	var ad, B, C, D, ae, j, n, E, d, F, o, af, ag, ah, G, ai int32
	var aj, ak, al, am, an, ao int32
	var c, i, H, I, ap, aq, ar, as, J, K, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, e, aF, p, L, aG, aH, q, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, N, a4, a5, a6, a7, a8, O int64
	var a9, g, P, r, Q, R, f, h, S, s, T, ba, t, U, bb, V float64
	var bc, u, bd float64
	_ = Z
	W = m.G0
	b = W - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	v = k + l1
e:
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = base.B2i32(i&4294967295 != 4)
	if i&4294967295 != 4 {
		goto j
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn9070(m, b+416, 6, b+272, b+256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = a9
k:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_s(f)
l:
	if i&4294967295 != 4 {
		goto m
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn9070(m, b+2480, 11, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
n:
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l3))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	ba = *(*float64)(unsafe.Add(a, uint32(l3)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn10157(m, b+400, b+192, 435984, 3747264)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	if base.F64_gt(ba, float64(0)) != 0 {
		goto o
	}
	j = l
p:
	t = base.F64_convert_i32_s(j)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	U = *(*float64)(unsafe.Add(a, uint32(v)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = U
	n = int32(*(*uint8)(unsafe.Add(a, uint32(v)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(n)
	if n != 72 {
		goto q
	}
	if -1 < j {
		d = j
		goto r
	}
	if base.F64_gt(t, float64(0)) != 0 {
		goto s
	}
	E = 0
t:
	d = E
r:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(t, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	F = base.I32_trunc_sat_f64_u(U)
	o = k + F
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(af) <= uint32(d) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ag) <= uint32(d) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+ah+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	q = 1
	u = base.F64_reinterpret_i64(e)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = u
c:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9870(m, b+2480, b+64, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 != N {
		goto v
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(bd, float64(0)) != 0 {
		goto e
	}
i:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2496
	return
a:
	return
j:
	if i == 1 {
		w = l3
		goto w
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	Fn9067(m, b+2480, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = b + 2480
w:
	g = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	R = base.F64_convert_i32_u(y & 31)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = R
	f = R
	goto k
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		x = 0
		goto z
	}
	P = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), P)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto A
	}
	Q = r
B:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
z:
	y = x
	goto y
A:
	Q = base.F64_add(r, P)
	goto B
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto C
	}
	z = 2147483647
D:
	if base.F64_ne(f, f) != 0 {
		goto E
	}
	A = z
F:
	l = A
	goto l
C:
	z = -2147483648
	goto D
E:
	A = 0
	goto F
m:
	if i == 1 {
		B = l3
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn9067(m, b+2480, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = b + 2480
G:
	h = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(int32(uint32(D) >> 5))
	goto n
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		C = 0
		goto J
	}
	S = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), S)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto K
	}
	T = s
L:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
J:
	D = C
	goto I
K:
	T = base.F64_add(s, S)
	goto L
o:
	j = l | 32
	goto p
q:
	if n&127 != 67 {
		goto M
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn9060(m, b+2480, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	goto c
s:
	E = -1
	goto t
g:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn9878(m, b+352, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(F)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn9424(m, b+2480, b+80, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	q = aH
	u = bc
	goto h
u:
	if e&4398046511104 == 0 {
		goto N
	}
	G = b + 2480
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	p = aF
	V = bb
O:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		u = V
		goto h
	}
	goto b
N:
	p = int64(uint64(e)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto O
M:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	Fn9878(m, b+2480, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	goto c
v:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	an = Fn10149(m, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 1 {
		goto e
	}
	goto i
	goto i
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, d, h, c, i, T, U, j, V, W int32
	var X, k, Y, Z, aa, l, ab, ac, ad, n, ae, af, ag, o, ah, ai int32
	var p, aj, ak, al, am int32
	var e, q, an, ao, r, s, ap, aq, ar, as, t, at, au, u, v, av int64
	var aw, w, x, ax, ay, y, z, az, aA, A, B, aB, aC, C, D, aD int64
	var aE, E, F, G, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, H, I, aU, aV int64
	var J, K, aW, aX, g, L, aY float64
	N = m.G0
	b = N - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto g
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto e
	}
h:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	Fn10157(m, b+592, b+368, 97528, 2642784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = h + base.I32_trunc_sat_f64_u(aW)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	switch i + -11 {
	case 0:
		goto i
	case 1:
		goto j
	case 2, 3, 4, 5, 6:
		goto a
	case 7:
		goto k
	case 8:
		goto l
	default:
	}
	if i != 23 {
		goto a
	}
	if d != 195 {
		goto m
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = ac
n:
	if n != 65 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	A = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	ae = Fn10130(m, b+320, b+304)
	a = m.M
	if ae == 0 {
		goto a
	}
b:
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(F == 0) == 0 {
		goto o
	}
	g = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	L = float64(0)
	if base.F64_gt(g, L)|base.F64_lt(g, L) != 0 {
		goto q
	}
	p = h + l1
	aY = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	G = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	Fn10157(m, b+560, b+160, 6328, 2642856)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
q:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto r
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn10004(m, l0, b+80, b+64)
	a = m.M
c:
	m.G0 = b + 2656
	return
d:
	return
e:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto s
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if q == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	Q = Fn10003(m, b+384)
	a = m.M
	if Q != 0 {
		goto h
	}
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto t
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
u:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	E = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	ai = Fn10130(m, b+224, b+208)
	a = m.M
	if ai == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto v
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = af
w:
	if o != 67 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	C = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	ah = Fn10130(m, b+352, b+336)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = Z
y:
	if l != 79 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	y = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	ab = Fn10130(m, b+288, b+272)
	a = m.M
	if ab == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto z
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = W
A:
	switch k&65535 + -67 {
	case 0:
		goto B
	default:
		goto a
	case 3:
		goto u
	}
l:
	if d != 195 {
		goto C
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = T
D:
	if j != 70 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	u = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	V = Fn10130(m, b+192, b+176)
	a = m.M
	if V == 0 {
		goto a
	}
	goto b
C:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = U
	goto D
z:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = X
	goto A
B:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	w = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Y = Fn10130(m, b+256, b+240)
	a = m.M
	if Y == 0 {
		goto a
	}
	goto b
x:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aa
	goto y
m:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ad
	goto n
v:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ag
	goto w
o:
	aX = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(F == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aX) == 0))
	goto p
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, d, i, j, n, o, U, V, W, X, e, Y int32
	var f, k, Z, p, q, r, aa, ab, ac, ad, ae, s, g, af, h, l int32
	var ag, t, u, v, ah, ai, aj, ak, al, am, an, ao int32
	var c, w, x, ap, aq, ar, y, z, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, A, aC, aD, aE, aF, B, C, aG, aH, D, aI, aJ, E, F int64
	var aK, aL, G, aM, aN, aO, aP, aQ, aR, H, I, J, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, K int64
	var a5, a6, a7, a8, L, N, O, P, a9, ba float64
	Q = m.G0
	b = Q - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 1)
	a = m.M
	j = d + i
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = a5
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto h
	}
	Fn10056(m, i)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	o = d + n
	a6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a6
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn10157(m, b+528, b+336, 376, 3228360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn8763(m, b+432, b+320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = 4688575691191484416
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9218(m, b+512, b+304, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == A {
		goto i
	}
	e = 0
j:
	if e == 0 {
		f = T
		goto k
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = Y
k:
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(k)>>16) != f {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + Z
	q = k & 65535
	r = q << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	a8 = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a8
l:
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9881(m, b+384, b+192, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(D+-1) {
		goto m
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+384))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto e
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 0 {
		goto n
	}
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(a7)
	goto j
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn9162(m, b+400, b+208, 276936, 3228432)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
e:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	F = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn9906(m, b+368, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(G+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+368))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto f
	}
	goto b
m:
	if D == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	ac = Fn10003(m, b+160)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto e
f:
	s = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto p
	}
	g = s
q:
	if g == 0 {
		h = s
		goto r
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = af
r:
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[53])))
	if int32(uint32(l)>>16) != h {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + ag
	u = l & 65535
	v = u << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	ba = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ba
s:
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn10113(m, ai+1861, i)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aj)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	Fn9870(m, b+464, b+80, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn10157(m, b+448, b+32, 214592, 3228648)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	goto b
o:
	if G == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	ae = Fn10003(m, b+112)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto f
p:
	g = base.I32_trunc_sat_f64_u(a9)
	goto q
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn9162(m, b+400, b+96, 268336, 3228504)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto s
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9166(m, b+560, b+16, 132536, b, 3228720, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2624
	return
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var P, b, Q, R, S, T, c, d, U, f, V, W, g, X, Y, h int32
	var Z, aa, e, ab, i, t, ac, u, v, w, x, ad, ae, j, af, ag int32
	var k, ah, ai, l, aj, ak, al int32
	var y, am, an, z, n, A, ao, ap, aq, ar, B, o, C, as, at, au int64
	var av, D, p, E, aw, ax, ay, az, aA, F, aB, aC, aD, aE, G, q int64
	var H, aF, aG, aH, aI, aJ, aK, I, r, J, aL, aM, aN, aO, aP, aQ int64
	var K, s, L, aR, aS, aT, aU, aV, aW, aX, aY int64
	var N, O, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc float64
	P = m.G0
	b = P - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 889240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + U
	aZ = *(*float64)(unsafe.Add(a, uint32(f)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aZ
	z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	a0 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn9876(m, b+2656, b+448, b+432, b+416, b+400)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	g = c + W
	a1 = *(*float64)(unsafe.Add(a, uint32(g)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	C = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	a2 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn9876(m, b+2656, b+384, b+368, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = c + Y
	a3 = *(*float64)(unsafe.Add(a, uint32(h)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	a4 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn9876(m, b+2656, b+320, b+304, b+288, b+272)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto h
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto i
	}
	e = 0
j:
	if e == 0 {
		i = T
		goto k
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	i = ab
k:
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[60])))
	if int32(uint32(t)>>16) != i {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ac
	v = t & 65535
	w = 3
	x = v << (uint(w) % 32)
	a6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(u+x+t&65528)+8)) = a6
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(w) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + ae
	a7 = *(*float64)(unsafe.Add(a, uint32(j)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a7
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	H = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	a8 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9933(m, b+2656, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + ag
	a9 = *(*float64)(unsafe.Add(a, uint32(k)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	J = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	ba = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn9933(m, b+2656, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c + ai
	bb = *(*float64)(unsafe.Add(a, uint32(l)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bb
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn9933(m, b+2656, b+64, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 2672
	return
g:
	if y == 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	S = Fn10003(m, b+464)
	a = m.M
	if S == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_trunc_sat_f64_u(a5)
	goto j
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn9166(m, b+2656, b+256, 316048, b+240, 6059976, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, c, u, ag, ah, ai, aj, v, w, x, ak int32
	var y, z, A, B, g, al, h, o, am, C, D, E, F, an, G, i int32
	var ao, j, p, ap, H, I, J, aq, ar, as, K, k, at, l, q, au int32
	var L, N, O, av, aw, ax, ay int32
	var d, P, Q, az, aA, R, aB, aC, aD, S, T, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, U, V int64
	var bc, bd, be, bf, W int64
	var bg, bh, e, X, r, Y, f, Z, s, aa, t, bi, bj, bk, bl, bm float64
	ab = m.G0
	b = ab - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto g
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn9303(m, b+368, b+272, b+256, 1230706525)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	u = c + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	Fn10157(m, b+336, b+240, 442360, 6217512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	Fn10157(m, b+320, b+224, 182800, 6217584)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if base.I32_wrap_i64(S) == 4 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if T&4294967295 != 4 {
		goto i
	}
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn9070(m, b+2464, 7, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	n = aI
	t = bh
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = t
	B = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto k
	}
	g = B
l:
	if g == 0 {
		h = B
		goto m
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
m:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != h {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + am
	D = o & 65535
	E = 3
	F = D << (uint(E) % 32)
	*(*float64)(unsafe.Add(a, uint32(C+F+o&65528)+8)) = t
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(E) {
		goto d
	}
	Fn10056(m, g)
	a = m.M
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	G = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU == 7 {
		goto n
	}
	i = G
o:
	if i == 0 {
		j = G
		goto p
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
p:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + ap
	I = p & 65535
	J = I << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aV
	bk = *(*float64)(unsafe.Add(a, uint32(H+J+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bk
q:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn10157(m, b+352, b+96, 133880, 3805080)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn9870(m, b+2464, b+80, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a8 == 7 {
		goto r
	}
	k = K
s:
	if k == 0 {
		l = K
		goto t
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
t:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[63])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + au
	N = q & 65535
	O = N << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a9
	bm = *(*float64)(unsafe.Add(a, uint32(L+O+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bm
u:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9881(m, b+2464, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto v
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
w:
	m.G0 = b + 2480
	return
a:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if S == 1 {
		v = b + 368
		goto x
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn9067(m, b+2464, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = b + 2464
x:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	if T == 1 {
		y = b + 320
		goto A
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn9067(m, b+288, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = b + 288
A:
	f = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
C:
	n = 1
	t = base.F64_convert_i32_s(A | x)
	goto j
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto D
	}
	X = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), X)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	Y = r
F:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
D:
	x = w
	goto z
E:
	Y = base.F64_add(r, X)
	goto F
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		z = 0
		goto G
	}
	Z = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Z)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto H
	}
	aa = s
I:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
G:
	A = z
	goto C
H:
	aa = base.F64_add(s, Z)
	goto I
k:
	g = base.I32_trunc_sat_f64_u(bi)
	goto l
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn9166(m, b+2464, b+144, 444232, b+128, 3804936, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
n:
	i = base.I32_trunc_sat_f64_u(bj)
	goto o
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn9162(m, b+2464, b+112, 443768, 3805008)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	k = base.I32_trunc_sat_f64_u(bl)
	goto s
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn9162(m, b+2464, b+32, 268064, 3805152)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto w
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, w, x, aa, ab, ac, ad, ae, af, ag, y, z, ah, ai, A int32
	var p, q, h, B, aj, ak, C, al, D, am, E, F, G, an, H, ao int32
	var f, k, ap, l, r, aq, I, J, K, ar, L, as, N, g, O, at int32
	var au, av, aw, ax, P, Q, s, R, S, ay, t, az int32
	var i, aA, n, aB, d, aC, aD, aE, aF, aG float64
	var j, c, u, aH, aI, o, aJ, aK, aL, aM, T, e, U, V, W, X int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, v, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, Y, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	_, _, _ = ag, ai, aj
	Z = m.G0
	b = Z - 2528
	m.G0 = b
	w = -1
	i = float64(0)
	j = 0
	x = 0
h:
	if w == 1 {
		d = i
		e = j
		G = x
		goto b
	}
	if 33030144 <= uint32(b+464) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+464)) < 131073 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j
	Fn8678(m, b+464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u == c {
		goto i
	}
	if u != 7 {
		goto d
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto d
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 2528
	return
a:
	ax = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
b:
	if G != 0 {
		goto n
	}
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn9511(m, b+352, b+184, b+168, b+152, b+136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
n:
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ao + -1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto o
	}
	k = H
p:
	if k == 0 {
		l = H
		goto q
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = ap
q:
	if l == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[65])))
	if int32(uint32(r)>>16) != l {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	I = f + aq
	J = r & 65535
	K = J << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	v = aU
	L = I + K + r&65528 + 8
r:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	aD = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn9870(m, l0, b+104, b+88, b+72)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	N = 2
	Fn9120(m, b+384, N)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	g = f + base.I32_trunc_sat_f64_u(aE)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(e)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = d
	aF = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aF
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if O != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	at = Fn10115(m, 244136)
	a = m.M
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9394(m, b+272, b+56, 2201712, b+40)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
t:
	if a5 != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn10157(m, b+448, b+232, 137896, 2959872)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+456))
	n = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_wrap_i64(u) != 9 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn8798(m, b+432, b+200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
w:
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 0
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	aB = *(*float64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	if y < ah {
		D = z
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = o
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	if A <= p {
		B = p
		goto x
	}
	q = p
y:
	if q != 0 {
		goto z
	}
	h = 8
A:
	if h < A {
		q = h
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = h
	B = h
x:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	C = Fn8674(m, ak, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[68])) = C
	if C != 0 {
		goto B
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = o
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn10157(m, b+432, b+216, 46304, 2959944)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
f:
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	E = am + D*164 + -164
	F = b + 252
	if F == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = n
	e = o
	G = 0
	goto b
B:
	al = *(*int32)(unsafe.Add(a, _consts[64]))
	D = al
	goto f
z:
	h = q << 1
	goto A
C:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = base.I32_trunc_sat_f64_u(aC)
	goto p
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn9162(m, b+304, b+120, 244096, 2960016)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	v = aX
	L = b + 304
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(O)
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	Fn9166(m, b+256, b+24, 244120, b+8, 2960088, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto k
l:
	P = int32(be)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 252
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if S == 0 {
		goto g
	}
	if R == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if ay == R {
		goto D
	}
	t = 0
E:
	if t != 0 {
		aG = *(*float64)(unsafe.Add(a, uint32(b)+2520))
		bf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
		w = t
		i = aG
		j = bf
		x = Q
		goto h
	}
	Fn66(m, s, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	t = S
	goto E
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, c, J, f, d, K, j, k, L, N, O, o, g int32
	var p, P, Q, R, S, T, q, h, r, U, V, W, s, i, t, X int32
	var Y, Z, l, n, u, aa, ab, ac, ad int32
	var e, v, w, x, y, z, A, ae, af, B, ag, ah, ai, aj, ak, al int64
	var C, am, an, ao, ap, aq, ar, D, as, at, au, av, aw, E, ax, ay int64
	var az, aA, aB, aC, aD, F int64
	var aE, aF, aG, aH, aI, aJ, aK float64
	G = m.G0
	b = G - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	c = Fn10114(m, 0, 7)
	a = m.M
	v = 4692039702574792704
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn8806(m, b+336, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + f
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aE
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	y = 4692040114891653120
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn8806(m, b+336, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = aF
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4692040527208513536
	Fn10056(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 4692041076964327424
	Fn10056(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4692041626720141312
	Fn10056(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4692042176475955200
	Fn10056(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692042726231769088
	Fn10056(m, c)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	L = Fn10113(m, k+4067, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(L)
	N = Fn10113(m, k+4068, c)
	a = m.M
	O = Fn10113(m, k+4070, c)
	a = m.M
	o = 4
	Fn9120(m, b+400, o)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = f + base.I32_trunc_sat_f64_u(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 101056963
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688501749034516480
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(O)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	if p != 0 {
		goto e
	}
	P = Fn10115(m, 483952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(P)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9394(m, b+336, b+192, 2295456, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn7970(m, b+336, c, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+336))
	S = Fn10113(m, k+4075, c)
	a = m.M
	T = Fn10113(m, k+4076, c)
	a = m.M
	q = 4
	Fn9120(m, b+384, q)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+384))
	h = f + base.I32_trunc_sat_f64_u(aI)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 101056963
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4692058669150371840
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = base.F64_convert_i32_u(T)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	if r != 0 {
		goto g
	}
	U = Fn10115(m, 484040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(U)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn9394(m, b+336, b+144, 2295528, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn7970(m, b+336, c, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	s = 2
	Fn9120(m, b+368, s)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = f + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aJ
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aH
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if t != 0 {
		goto i
	}
	X = Fn10115(m, 484088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9394(m, b+336, b+96, 2295600, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	l = Fn10049(m, Z, 72)
	a = m.M
	n = f + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn10109(m, l, u, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn9309(m, b+352, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ab != 0 {
		goto k
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto j
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9166(m, b+336, b+16, 96504, b, 4337016, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2496
	return
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var t, a, u, v, w, k, h, d, x, y, l, z, A, B, C, D int32
	var n, E, F, G, o, H, I, J, K, L, N, O, P, Q, R, S int32
	var T int32
	var c, U, V, W, i, p, X, Y, Z, e, aa, ab, ac, ad, ae, af int64
	var j, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at int64
	var au, av, q, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1 int64
	var a2, a3, a4, r, s float64
	_ = C
	t = m.G0
	a = t - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+688)) < 131073 {
		goto c
	}
	Fn8678(m, a+688)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	w = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if w != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l4))) = 0
h:
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = V
	k = 4
	Fn9120(m, a+640, k)
	b = m.M
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+640))
	d = h + base.I32_trunc_sat_f64_u(a2)
	x = 2
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(x)
	y = 514
	*(*uint16)(unsafe.Add(b, uint32(d)+17)) = uint16(y)
	W = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(W)
	i = 0
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = i
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+656))
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = a3
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[72])))
	if l != 0 {
		goto i
	}
	z = Fn10115(m, 462792)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(z)
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = p
	X = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Z
	Fn9394(m, a+624, a+448, 2277744, a+432)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	B = *(*int32)(unsafe.Add(b, _consts[3]))
	C = Fn10113(m, B+3648, l1)
	b = m.M
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = af
	Fn8244(m, a+672, a+416, l1, a+400, a+384, a+368, a+352)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if j == 0 {
		goto d
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+672))
	n = base.I32_trunc_sat_f64_u(a4)
	if j != 7 {
		goto k
	}
	if n == 0 {
		goto d
	}
k:
	E = 0
	F = *(*int32)(unsafe.Add(b, _consts[3]))
	G = Fn10113(m, F+3650, E)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(G)
	o = base.I32_wrap_i64(j)
	if o == 81 {
		goto l
	}
	if o != 72 {
		goto m
	}
	H = *(*int32)(unsafe.Add(b, uint32(h+n)+12))
	if H == 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ah
	Fn10157(m, a+592, a+192, 97256, 4163064)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = an
	Fn9870(m, a+608, a+176, a+160, a+144)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
o:
	as = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = at
e:
	T = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aZ
	Fn10004(m, l0, a+16, a)
	b = m.M
q:
	m.G0 = a + 2736
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(l)
	goto j
f:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aV
	goto e
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	Fn9106(m, a+608, a+240, a+224, a+208)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aH
	Fn10157(m, a+576, a+80, 97256, 6235584)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aN
	Fn9870(m, a+464, a+64, a+48, a+32)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aP
	goto e
l:
	au = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = av
	Fn8778(m, a+496, a+336)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(q+-1) {
		goto r
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+496))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
	goto b
n:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f
	ao = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn8733(m, a+608, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
g:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = az
	Fn10157(m, a+592, a+304, 97256, 4163136)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aF
	Fn9870(m, a+608, a+288, a+272, a+256)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
r:
	if q == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ax
	L = Fn10003(m, a+320)
	b = m.M
	if L == 0 {
		goto b
	}
	goto g
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a1
	goto q
}
func Fn8770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, aV, b, R, l, p, S, aW, T, U, aX, z, V, W, X, Y int32
	var Z, aY, i, n, aZ, a0, a1, A, a2, aa, B, q, a3, a4, ab, a5 int32
	var a6, a7, a8, ac, ad, C, r, a9, ba, bb, ae, bc, j, o, bd, be int32
	var bf, D, bg, af, E, s, bh, bi, ag, bj, bk, bl, bm, t, ah, c int32
	var F, bn, ai, aj, d, G, bo, ak, al, am, an, ao, ap, H, aq, ar int32
	var as, I, at, au, av, J, aw, ax, ay, K, az, aA, aB, L, aC, aD int32
	var aE, N, aF, aG, aH, bp int32
	var bq, O, u, k, br, e, bs, f, bt, g, bu, h, aI, P, aJ, Q float64
	var aK, bv, bw, bx, aL, aM, by, bz, bA, bB, aN, bC, bD, bE, bF, aO int64
	var bG, bH, aP, bI, bJ, bK, v, aQ, bL, w, aR, bM, x, aS, bN, y int64
	var aT, bO int64
	_, _, _, _, _, _ = a0, a5, a8, be, bj, bm
	aU = 0
	aV = m.G0
	b = aV - 336
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bq))))
	if l < 1 {
		W = aU
		goto m
	}
	p = 0
	O = float64(0)
	S = l
n:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = O
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn8877(m, b+272, b+208, b+192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	by = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	T = p + 1
	if T < p {
		goto o
	}
	U = T
p:
	aX = Fn10148(m, b+176, b+160)
	a = m.M
	if aX == 1 {
		goto q
	}
	z = p
r:
	V = S + -1
	if V != 0 {
		p = z
		O = base.F64_add(O, float64(1))
		S = V
		goto n
	}
	W = z * 5
m:
	X = l + W
	Y = X + 6
	if uint32(Y) < 8193 {
		goto s
	}
	Z = 195
	aY = m.G0
	i = aY - 32
	m.G0 = i
	n = Y
c:
	aZ = *(*int32)(unsafe.Add(a, _consts[73]))
	if aZ != 0 {
		goto t
	}
	Fn10023(m)
	a = m.M
	goto c
a:
	return
o:
	U = 2147483647
	goto p
q:
	z = U
	goto r
b:
	ah = 0
	c = R + t
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if l < 1 {
		goto u
	}
	F = ah
	u = float64(0)
v:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(F)
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn8877(m, b+320, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_s(k)
w:
	if d < 256 {
		goto x
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = 30044
	*(*uint16)(unsafe.Add(a, uint32(c+G)+4)) = uint16(bo)
	ak = -2
	if ak < G {
		goto z
	}
	al = ak
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 2
	am = int32(uint32(d) >> 12)
	if 40959 < uint32(d) {
		goto B
	}
	e = base.F64_convert_i32_u(am | 48)
C:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ap = base.I32_trunc_sat_f64_s(e)
D:
	H = int32(uint32(d)>>8) & 15
	if 9 < uint32(H) {
		goto E
	}
	f = base.F64_convert_i32_u(H | 48)
F:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	as = base.I32_trunc_sat_f64_s(f)
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	at = c + I
	*(*uint8)(unsafe.Add(a, uint32(at)+5)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(at)+4)) = uint8(ap)
	au = -2
	if au < I {
		goto H
	}
	av = au
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 2
	J = int32(uint32(d)>>4) & 15
	if 9 < uint32(J) {
		goto J
	}
	g = base.F64_convert_i32_u(J | 48)
K:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	ay = base.I32_trunc_sat_f64_s(g)
L:
	K = d & 15
	if 9 < uint32(K) {
		goto M
	}
	h = base.F64_convert_i32_u(K | 48)
N:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_s(h)
O:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = c + L
	*(*uint8)(unsafe.Add(a, uint32(aC)+5)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(ay)
	aD = -2
	if aD < L {
		goto P
	}
	aE = aD
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 2
	Q = float64(0)
i:
	aH = F + 1
	if l != aH {
		F = aH
		u = Q
		goto v
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	m.G0 = b + 336
	return
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+13)>>3))+uint32(_consts[74]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[75]))))
	C = ac * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	if uint32(a9) <= uint32(r) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76]))) = r + ad
	ba = *(*int32)(unsafe.Add(a, _consts[78]))
	bb = 195
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(bb)
	t = r
	goto b
S:
	t = ab
	goto b
T:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = a6
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	bD = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bD) >> 20)
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	a8 = Fn9991(m, a7, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = i + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))) = q + aa
	a4 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(q)>>4)))) = uint8(Z)
	ab = q
	goto j
t:
	a0 = 0
	bA = *(*int64)(unsafe.Add(a, _consts[82]))
	bB = *(*int64)(unsafe.Add(a, _consts[83]))
	aN = bA + bB
	bC = Fn10050(m)
	a = m.M
	if aN < bC {
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn10051(m, aN)
	a = m.M
V:
	if !(uint32(n) < 8193) {
		a1 = Fn10052(m, n, Z)
		a = m.M
		ab = a1
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[74]))))
	a2 = Fn10048(m, A)
	a = m.M
	if a2 == 0 {
		goto T
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[75]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	if uint32(a3) <= uint32(q) {
		n = aa
		goto c
	}
	goto U
R:
	ae = 195
	bc = m.G0
	j = bc - 32
	m.G0 = j
	o = ad
k:
	bd = *(*int32)(unsafe.Add(a, _consts[73]))
	if bd != 0 {
		goto W
	}
	Fn10023(m)
	a = m.M
	goto k
X:
	t = ag
	goto b
Y:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	bH = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bH) >> 20)
	bl = *(*int32)(unsafe.Add(a, _consts[81]))
	bm = Fn9991(m, bl, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = j + 32
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76]))) = s + af
	bi = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(s)>>4)))) = uint8(ae)
	ag = s
	goto l
W:
	be = 0
	bE = *(*int64)(unsafe.Add(a, _consts[82]))
	bF = *(*int64)(unsafe.Add(a, _consts[83]))
	aO = bE + bF
	bG = Fn10050(m)
	a = m.M
	if aO < bG {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn10051(m, aO)
	a = m.M
aa:
	if !(uint32(o) < 8193) {
		bf = Fn10052(m, o, ae)
		a = m.M
		ag = bf
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[74]))))
	bg = Fn10048(m, D)
	a = m.M
	if bg == 0 {
		goto Y
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[75]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	if uint32(bh) <= uint32(s) {
		o = af
		goto k
	}
	goto Z
y:
	Fn10017(m, 44, 53640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ab
	}
	ai = 2147483647
ac:
	if base.F64_ne(k, k) != 0 {
		goto ad
	}
	aj = ai
ae:
	d = aj
	goto w
ab:
	ai = -2147483648
	goto ac
ad:
	aj = 0
	goto ae
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(c+N)+4)) = uint8(d)
	aF = -1
	if aF < N {
		goto af
	}
	aG = aF
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	if d == 92 {
		goto ah
	}
	if d == 92 {
		goto ai
	}
	aI = float64(0)
aj:
	Q = aI
	goto i
z:
	al = G
	goto A
B:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(am)
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aQ = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	bL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	Fn10147(m, b+288, b+112, b+96)
	a = m.M
	br = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = br
	goto C
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ak
	}
	an = 2147483647
al:
	if base.F64_ne(e, e) != 0 {
		goto am
	}
	ao = an
an:
	ap = ao
	goto D
ak:
	an = -2147483648
	goto al
am:
	ao = 0
	goto an
E:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(H)
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	aR = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	bM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn10147(m, b+288, b+80, b+64)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = bs
	goto F
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ao
	}
	aq = 2147483647
ap:
	if base.F64_ne(f, f) != 0 {
		goto aq
	}
	ar = aq
ar:
	as = ar
	goto G
ao:
	aq = -2147483648
	goto ap
aq:
	ar = 0
	goto ar
H:
	av = I
	goto I
J:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(J)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	aS = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	bN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	Fn10147(m, b+288, b+48, b+32)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+288))
	g = bt
	goto K
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto as
	}
	aw = 2147483647
at:
	if base.F64_ne(g, g) != 0 {
		goto au
	}
	ax = aw
av:
	ay = ax
	goto L
as:
	aw = -2147483648
	goto at
au:
	ax = 0
	goto av
M:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(K)
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	aT = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	bO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	Fn10147(m, b+288, b+16, b)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = bu
	goto N
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aw
	}
	az = 2147483647
ax:
	if base.F64_ne(h, h) != 0 {
		goto ay
	}
	aA = az
az:
	aB = aA
	goto O
aw:
	az = -2147483648
	goto ax
ay:
	aA = 0
	goto az
P:
	aE = L
	goto Q
af:
	aG = N
	goto ag
ah:
	P = float64(0)
	if base.F64_gt(u, P)|base.F64_lt(u, P) != 0 {
		goto aA
	}
	aJ = float64(1)
aB:
	Q = aJ
	goto i
ai:
	aI = float64(1)
	goto aj
aA:
	aJ = P
	goto aB
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, B, aq, ar, C, s, c, g, D, as, at, au, E, av, aw int64
	var F, G, ax, ay, az, aA, aB, aC, aD, q, aE, aF, H, I, J, K int64
	var aG, u, h, L, aH, aI, aJ, N, aK, aL, aM, aN, i, v, O int64
	var aO, b, P, Q, aP, aQ, aR, R, w, j, S, aS, n, T, f, x int32
	var aT, U, o, aU, aV, aW, V, aX, W, aY, X, aZ, Y, a0, a1, Z int32
	var aa, ab, ac, ad, a2, ae, af, ag, a3, ah, a4, ai, p, a5, a6, a7 int32
	var aj, a8, ak, y, a9 int32
	var ba, bb, bc, al, am, k, d, an, z, A, t, l, ao, ap float64
	_, _, _ = aT, a0, a1
	e = 0
	aO = m.G0
	b = aO - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	P = Fn10151(m, b+224, b+208)
	a = m.M
	if P != 2 {
		R = P
		goto q
	}
	if B == 2 {
		goto g
	}
	if B&4294967167 != 67 {
		goto g
	}
	Q = base.I32_trunc_sat_f64_u(ba)
	if Q == 0 {
		v = r
		goto h
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+Q)))
	R = base.B2i32(aR == aP)
q:
	if R != 0 {
		v = r
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bb)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(w)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	S = j + w
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if aS != 0 {
		goto r
	}
	v = 1
h:
	O = v
	ap = float64(0)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 368
	return
r:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + w
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = base.I32_trunc_sat_f64_u(bc)
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = float64(0)
	f = 0
	c = 1
	k = am
	x = S
	d = am
t:
	aT = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	U = 0
w:
	o = U
u:
	if 2147483646 < uint32(o) {
		goto i
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aU) <= uint32(o) {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aV) <= uint32(o) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aW+o<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
y:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	W = Fn10151(m, b+160, b+144)
	a = m.M
	if W != 2 {
		X = W
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(C) != 2)&base.B2i32(C&4294967167 == 67) == 0 {
		goto j
	}
	if T == 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+T)))
	X = base.B2i32(aY == 0)
z:
	if X == 0 {
		goto j
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Y = Fn10151(m, b+96, b+80)
	a = m.M
	if Y != 2 {
		ae = Y
		goto k
	}
	a0 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	z = al
D:
	a1 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	A = an
F:
	if s&4294967295 == 2 {
		goto G
	}
	H = s
H:
	Z = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	I = q
J:
	aa = base.I32_wrap_i64(I)
	if aa&-129 != 67 {
		goto l
	}
	if Z != 1 {
		goto l
	}
	if base.F64_ne(z, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ab = base.I32_trunc_sat_f64_u(A)
	if ab != 0 {
		ad = ab
		goto m
	}
n:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	af = Fn10151(m, b+64, b+48)
	a = m.M
	if af != 2 {
		ah = af
		goto K
	}
	if c&4294967167 != 67 {
		u = c
		t = d
		goto o
	}
	ag = base.I32_trunc_sat_f64_u(d)
	if ag == 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	ah = base.B2i32(a3 == 0)
K:
	if ah == 0 {
		u = c
		t = d
		goto o
	}
L:
	a4 = Fn10106(m, 0, 4)
	a = m.M
	u = 72
	t = base.F64_convert_i32_u(a4)
o:
	if -1 < f {
		p = f
		goto M
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto N
	}
	ai = 0
O:
	p = ai
M:
	if 2147483646 < uint32(p) {
		goto p
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a5) <= uint32(p) {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a6) <= uint32(p) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+a7+p<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
Q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn10120(m, b+352, base.I32_trunc_sat_f64_u(t), b)
	a = m.M
	i = u
	l = t
a:
	ak = f + 1
	if ak < f {
		goto R
	}
	y = ak
S:
	ao = base.F64_convert_i32_s(y)
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(ao, base.F64_convert_i32_u(a9)) != 0 {
		f = y
		c = i
		k = ao
		x = n
		d = l
		goto t
	}
	O = i
	ap = l
	goto s
v:
	U = -1
	goto w
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	goto c
i:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	Fn9290(m, b+304, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto f
	}
	goto y
x:
	if g&4398046511104 != 0 {
		V = b + 352
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
f:
	return
j:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn8929(m, b+256, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	goto B
k:
	if ae == 0 {
		i = c
		l = d
		goto a
	}
	goto n
C:
	z = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(al))
	goto D
E:
	A = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	goto F
G:
	H = 1
	goto H
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	ae = base.B2i32(a2 == 0)
	goto k
l:
	if aa != 1 {
		i = c
		l = d
		goto a
	}
	if Z&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(A, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ac = base.I32_trunc_sat_f64_u(z)
	if ac == 0 {
		goto n
	}
	ad = ac
	goto m
I:
	I = 1
	goto J
N:
	ai = -1
	goto O
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn9290(m, b+288, b+32, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	goto Q
P:
	if h&4398046511104 != 0 {
		aj = b + 352
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
R:
	y = 2147483647
	goto S
}
func Fn9355(m *base.Module) int32 {
	b := m.M
	var V, a, j, W, X, Y, c, i, k, l, n, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, o int32
	var p, q, r, s, t, ao, u, v, d, e, ap, aq, w, x, f, g int64
	var ar, as, y, z, A, B, at, au, C, D, E, F, av, aw, G, H int64
	var ax, ay, az, aA, I, J, K, L, aB, aC, N, O, P, Q, aD, aE int64
	var R, h, S, aF, aG, T, U, aH, aI, aJ, aK int64
	_ = ak
	V = m.G0
	a = V - 880
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[84]))
	if j != 0 {
		o = j
		goto b
	}
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	c = Fn10049(m, Y, 7)
	b = m.M
	i = X + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = W
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto c
	}
	n = l
d:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[84])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(c)
	p = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	q = 4680833205186592768
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = t
	ao = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	Fn9338(m, a+816, a+496, a+480, a+464, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 4679380200570486784
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v
	d = 4680832655430778880
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	ap = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aq
	Fn9341(m, a+816, a+448, a+432, a+416, a+400, 3)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 4679381300082114560
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = x
	f = 4680832655430778880
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	ar = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = as
	Fn9341(m, a+816, a+384, a+368, a+352, a+336, 3)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 4672917820978233344
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = z
	A = 4680830456407523328
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = B
	at = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = au
	Fn9338(m, a+816, a+320, a+304, a+288, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 4679382399593742336
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	E = 4680832105674964992
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = F
	av = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aw
	Fn9338(m, a+816, a+272, a+256, a+240, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 4680829906651709440
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = H
	ax = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ay
	ae = 0
	az = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	aA = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	Fn9338(m, a+816, a+224, a+208, a+192, ae)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = 4679382949349556224
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = J
	K = 4680831555919151104
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	aB = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aC
	Fn9338(m, a+816, a+176, a+160, a+144, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = O
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	aD = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aE
	Fn9338(m, a+816, a+128, a+112, a+96, 2)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = R
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	aF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aG
	Fn9338(m, a+816, a+80, a+64, a+48, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4635329916471083008
	aj = *(*int32)(unsafe.Add(b, _consts[88]))
	if aj != 0 {
		goto e
	}
	ak = Fn9354(m)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = T
	U = 4680769433512181760
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = U
	aH = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9338(m, a+816, a+32, a+16, a, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[84]))
	o = an
b:
	m.G0 = a + 880
	return o
c:
	n = k
	goto d
a:
	return 0
}
